package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/gokunguru/changetwin/internal/benchmark"
	"github.com/gokunguru/changetwin/internal/corpus"
	"github.com/gokunguru/changetwin/internal/lint"
	"github.com/gokunguru/changetwin/internal/netdryrun"
	"github.com/gokunguru/changetwin/internal/nexus"
	"github.com/gokunguru/changetwin/internal/pipeline"
	"github.com/gokunguru/changetwin/internal/planner"
	"github.com/gokunguru/changetwin/internal/policy"
	"github.com/gokunguru/changetwin/internal/schema"
)

const exitRateLimit = 10

const defaultCorpusTopo = "ce1:eth1 (AS65100, 10.0.1.2) -- pe1:eth1 (AS65000, 10.0.1.1); pe1:eth2 (10.0.2.1) -- up1:eth1 (AS65200, 10.0.2.2); pe1:eth3 (10.0.3.1) ==iBGP== pe2:eth1 (AS65000, 10.0.3.2); pe2:eth2 (10.0.4.1) -- peer1:eth1 (AS65300, 10.0.4.2). Existing routes: ce1 is authorized for 10.100.0.0/16 and currently originates 10.100.0.0/24; up1 originates 203.0.113.0/24 and a default route; peer1 originates 198.51.100.0/24; AS65000 originates aggregate 192.0.2.0/24. Infrastructure: links 10.0.1.0/30, 10.0.2.0/30, 10.0.3.0/30, 10.0.4.0/30; loopbacks pe1 10.255.0.1/32, pe2 10.255.0.2/32. Policy: routes from the customer are tagged 65000:100, from the upstream 65000:200, from the peer 65000:300; only 65000:100-tagged routes and our aggregate are exported to the upstream and the peer; the customer receives everything. Use eth1/eth2/eth3 for link_down; never eth0."

func main() {
	if len(os.Args) < 2 {
		printUsage()
		return
	}

	switch os.Args[1] {
	case "check-env":
		runCheckEnv()
	case "ping-nexus":
		runPingNexus()
	case "run-case":
		runCase(os.Args[2:])
	case "benchmark":
		runBenchmark(os.Args[2:])
	case "sample-yaml":
		runSampleYAML(os.Args[2:])
	case "check-diff":
		if code := runCheckDiff(os.Args[2:]); code != 0 {
			os.Exit(code)
		}
	case "render":
		if code := runRender(os.Args[2:]); code != 0 {
			os.Exit(code)
		}
	default:
		printUsage()
		os.Exit(2)
	}
}

func printUsage() {
	fmt.Println("ChangeTwin — Intent-to-check validator for pre-production network changes")
	fmt.Println("Usage:")
	fmt.Println("  changetwin check-env     Verify Fireworks Nexus config and Netdryrun CLI availability")
	fmt.Println("  changetwin ping-nexus    Send a one-word health prompt through Fireworks Nexus")
	fmt.Println("  changetwin run-case      Run end-to-end validation for a JSON change case")
	fmt.Println("  changetwin benchmark     Run ChangeTwin across a frozen corpus JSON and emit scorecard")
	fmt.Println("  changetwin sample-yaml   Print a sample Netdryrun v0.4.3 YAML for pre-flight CLI verification")
	fmt.Println("  changetwin check-diff    PR gate: validate config changes between two lab directories (exit 0 approved, 1 blocked, 2 inconclusive, 3 error)")
	fmt.Println("  changetwin render        Offline: render HTML/PR-comment/SVG review artifacts from a saved Result JSON")
}

func runCheckEnv() {
	cfg, err := nexus.ConfigFromEnv()
	if err != nil {
		fmt.Printf("[FAIL] Nexus env: %v\n", err)
	} else {
		fmt.Printf("[OK]   Nexus env: base=%s model=%s\n", cfg.BaseURL, cfg.Model)
	}

	if path, err := exec.LookPath("netdryrun"); err != nil {
		fmt.Println("[WARN] netdryrun CLI not found in PATH (expected inside Linux/VPS environment)")
	} else {
		fmt.Printf("[OK]   netdryrun CLI: %s\n", path)
	}
}

func runPingNexus() {
	cfg, err := nexus.ConfigFromEnv()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	client := nexus.NewClient(cfg)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	out, usage, err := client.CompleteWithUsage(ctx, "Reply strictly with one word.", "Say pong.")
	if err != nil {
		fmt.Fprintf(os.Stderr, "nexus ping failed: %v\n", err)
		if nexus.IsRateLimit(err) {
			os.Exit(exitRateLimit)
		}
		os.Exit(1)
	}
	resolved := usage.ResolvedModel
	if resolved == "" {
		resolved = "not reported"
	}
	fmt.Printf("Nexus reply (requested=%s resolved=%s): %s\n", cfg.Model, resolved, out)
	fmt.Printf("Nexus usage: prompt=%d completion=%d cached=%d total=%d tokens\n",
		usage.PromptTokens, usage.CompletionTokens, usage.CachedTokens, usage.TotalTokens)
}

func runCase(args []string) {
	fs := flag.NewFlagSet("run-case", flag.ExitOnError)
	baseDir := fs.String("base", "", "Path to Netdryrun base lab directory (e.g. ~/workspace/Netdryrun/corpus/base)")
	casePath := fs.String("case", "", "Path to ChangeTwin case JSON file (single object or array with --case-id)")
	caseID := fs.String("case-id", "", "Case ID prefix when --case points to a corpus JSON array (e.g. 30)")
	workDir := fs.String("work", "/tmp/changetwin-work", "Scratch directory for baseline/candidate labs")
	topo := fs.String("topo", defaultCorpusTopo, "Compact topology summary string")
	rawMode := fs.Bool("raw", false, "Disable baseline test-the-tests filter (ablation mode)")
	maxFix := fs.Int("max-fix", 2, "Maximum bounded config-fix attempts (0-2)")
	planFile := fs.String("plan", "", "Optional static plan JSON file (runs offline without Nexus API)")
	htmlOut := fs.String("html", "", "Optional path for a self-contained HTML human-review card")
	jsonOut := fs.Bool("json", false, "Emit full JSON result instead of Markdown report")
	policyPath := fs.String("policy", "", "Optional standing-policy JSON (neighbor roles) compiled into protection checks for every change")
	ensemble := fs.String("ensemble", "", "Comma-separated Nexus models queried in parallel and merged (e.g. auto,glm-latest,kimi-latest); first is primary")
	_ = fs.Parse(args)

	if strings.TrimSpace(*baseDir) == "" || strings.TrimSpace(*casePath) == "" {
		fmt.Fprintln(os.Stderr, "error: --base and --case are required")
		os.Exit(2)
	}

	rawCase, err := os.ReadFile(*casePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read case %s: %v\n", *casePath, err)
		os.Exit(1)
	}
	c, err := loadSingleCase(rawCase, *caseID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "decode case %s: %v\n", *casePath, err)
		os.Exit(1)
	}

	pl, err := buildPlanner(*planFile, *ensemble)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	standing, origins, err := loadStanding(*policyPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}

	orch := pipeline.New(
		pl,
		netdryrun.NewRunner(netdryrun.OSExecutor{}),
		pipeline.Config{
			StrictTestTheTests: !*rawMode,
			BatchBaseline:      true,
			MaxFixAttempts:     *maxFix,
			Standing:           standing,
			Origins:            origins,
		},
	)

	res, err := orch.Run(context.Background(), pipeline.Request{
		BaseDir:         *baseDir,
		WorkDir:         *workDir,
		Case:            c,
		TopologySummary: *topo,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "pipeline failed: %v\n", err)
		if nexus.IsRateLimit(err) {
			os.Exit(exitRateLimit)
		}
		os.Exit(1)
	}

	if strings.TrimSpace(*htmlOut) != "" {
		if err := writeHTMLReport(*htmlOut, res); err != nil {
			fmt.Fprintf(os.Stderr, "write HTML report: %v\n", err)
			os.Exit(1)
		}
	}

	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(res)
		return
	}
	fmt.Print(pipeline.FormatReportMarkdown(res))
}

func writeHTMLReport(path string, res pipeline.Result) error {
	html, err := pipeline.FormatReportHTML(res)
	if err != nil {
		return err
	}
	return writeFileEnsuringDir(path, html)
}

func runBenchmark(args []string) {
	fs := flag.NewFlagSet("benchmark", flag.ExitOnError)
	baseDir := fs.String("base", "", "Path to Netdryrun base lab directory")
	casesPath := fs.String("cases", "", "Path to frozen cases JSON file")
	outPath := fs.String("out", "/tmp/changetwin-bench.jsonl", "Resumable JSONL output path")
	workRoot := fs.String("work", "/tmp/changetwin-bench-work", "Scratch work root directory")
	topo := fs.String("topo", defaultCorpusTopo, "Compact topology summary string")
	only := fs.String("only", "", "Comma-separated case ID prefixes to run (e.g. 06,18,21,23,30)")
	rawMode := fs.Bool("raw", false, "Disable baseline test-the-tests filter (ablation mode)")
	maxFix := fs.Int("max-fix", 0, "Maximum bounded config-fix attempts (0-2)")
	plansDir := fs.String("plans-dir", "", "Optional directory of offline plan JSON files (zero-LLM lab validation)")
	resume := fs.Bool("resume", false, "Skip case IDs already recorded in --out")
	policyPath := fs.String("policy", "", "Optional standing-policy JSON (neighbor roles) compiled into protection checks for every change")
	ensemble := fs.String("ensemble", "", "Comma-separated Nexus models queried in parallel and merged (e.g. auto,glm-latest,kimi-latest); first is primary")
	prefetch := fs.Int("prefetch", 0, "Plan up to N upcoming cases on Nexus in parallel while the lab runs the current case (0 = off)")
	_ = fs.Parse(args)

	if strings.TrimSpace(*baseDir) == "" || strings.TrimSpace(*casesPath) == "" {
		fmt.Fprintln(os.Stderr, "error: --base and --cases are required")
		os.Exit(2)
	}

	cases, err := benchmark.LoadCases(*casesPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	var onlyMap map[string]bool
	if strings.TrimSpace(*only) != "" {
		onlyMap = make(map[string]bool)
		prefixes := strings.Split(*only, ",")
		for _, c := range cases {
			for _, p := range prefixes {
				p = strings.TrimSpace(p)
				if p != "" && (c.ID == p || strings.HasPrefix(c.ID, p)) {
					onlyMap[c.ID] = true
				}
			}
		}
	}

	pl, err := buildPlanner(*plansDir, *ensemble)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	standing, origins, err := loadStanding(*policyPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	var pre *pipeline.PrefetchPlanner
	if *prefetch > 0 {
		pre = pipeline.NewPrefetchPlanner(pl)
		pl = pre
	}

	orch := pipeline.New(
		pl,
		netdryrun.NewRunner(netdryrun.OSExecutor{}),
		pipeline.Config{
			StrictTestTheTests: !*rawMode,
			BatchBaseline:      true,
			MaxFixAttempts:     *maxFix,
			Standing:           standing,
			Origins:            origins,
		},
	)
	var prefetchFn func(pipeline.Request)
	if pre != nil {
		prefetchFn = func(req pipeline.Request) { pre.Prefetch(context.Background(), orch.PlanInputFor(req)) }
	}

	records, summary, err := benchmark.Run(context.Background(), orch, cases, benchmark.Options{
		BaseDir:         *baseDir,
		WorkRoot:        *workRoot,
		TopologySummary: *topo,
		OnlyIDs:         onlyMap,
		Resume:          *resume,
		OutJSONL:        *outPath,
		Progress:        os.Stderr,
		Prefetch:        prefetchFn,
		PrefetchDepth:   *prefetch,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "benchmark failed: %v\n", err)
		if nexus.IsRateLimit(err) {
			os.Exit(exitRateLimit)
		}
		os.Exit(1)
	}

	modeTitle := "ChangeTwin (test-the-tests)"
	if *rawMode {
		modeTitle = "ChangeTwin (raw ablation)"
	}
	fmt.Print(benchmark.FormatScorecardMarkdown(modeTitle, summary, records))
}

func buildPlanner(planPath, ensemble string) (pipeline.PlannerClient, error) {
	if strings.TrimSpace(planPath) != "" {
		return planner.NewStaticPlanner(planPath, "topology.clab.yml", 180), nil
	}
	cfg, err := nexus.ConfigFromEnv()
	if err != nil {
		return nil, fmt.Errorf("nexus config error: %w", err)
	}
	client := nexus.NewClient(cfg)
	var models []string
	for _, m := range strings.Split(ensemble, ",") {
		if m = strings.TrimSpace(m); m != "" {
			models = append(models, m)
		}
	}
	if len(models) <= 1 {
		if len(models) == 1 {
			client = client.WithModel(models[0])
		}
		return planner.New(client), nil
	}
	members := make([]planner.EnsembleMember, len(models))
	for i, m := range models {
		members[i] = planner.EnsembleMember{Label: m, Planner: planner.New(client.WithModel(m))}
	}
	return planner.NewEnsemble(members...), nil
}

func loadStanding(path string) ([]planner.PlannedCheck, []lint.Origin, error) {
	if strings.TrimSpace(path) == "" {
		return nil, nil, nil
	}
	topo, err := policy.Load(path)
	if err != nil {
		return nil, nil, err
	}
	return policy.Compile(topo), topo.Origins(), nil
}

func loadSingleCase(raw []byte, caseID string) (corpus.Case, error) {
	trimmed := strings.TrimSpace(string(raw))
	if strings.HasPrefix(trimmed, "[") {
		var list []corpus.Case
		if err := json.Unmarshal(raw, &list); err != nil {
			return corpus.Case{}, err
		}
		if strings.TrimSpace(caseID) == "" {
			return corpus.Case{}, fmt.Errorf("--case-id is required when --case is a JSON array")
		}
		for _, item := range list {
			if item.ID == caseID || strings.HasPrefix(item.ID, caseID) {
				return item, nil
			}
		}
		return corpus.Case{}, fmt.Errorf("case %q not found in array", caseID)
	}
	var c corpus.Case
	if err := json.Unmarshal(raw, &c); err != nil {
		return corpus.Case{}, err
	}
	return c, nil
}

func runSampleYAML(args []string) {
	fs := flag.NewFlagSet("sample-yaml", flag.ExitOnError)
	preset := fs.String("preset", "30", "Sample preset: 06 or 30")
	_ = fs.Parse(args)

	var items []planner.PlannedCheck
	switch *preset {
	case "06":
		pTrue := true
		items = []planner.PlannedCheck{{
			ID:   "customer-adds-10-100-1",
			Kind: schema.KindDesiredEffect,
			Check: &schema.CheckSpec{
				Type:     "route",
				Name:     "up1 learns 10.100.1.0/24 via bgp",
				Node:     "up1",
				Prefix:   "10.100.1.0/24",
				Protocol: "bgp",
				Present:  &pTrue,
			},
		}}
	case "30":
		pFalse := false
		items = []planner.PlannedCheck{
			{
				ID:   "peer-session-up",
				Kind: schema.KindProtection,
				Check: &schema.CheckSpec{
					Type:     "bgp_session",
					Name:     "pe2 BGP session to peer1 is established",
					Node:     "pe2",
					Neighbor: "10.0.4.2",
				},
			},
			{
				ID:   "peer-import-filter-guard",
				Kind: schema.KindProtection,
				Scenario: &schema.ScenarioSpec{
					Name: "peer1 unauthorized bogon injection",
					InjectRoutes: &schema.InjectRoutesSpec{
						Node:     "peer1",
						Prefixes: []string{"10.100.0.0/25", "8.8.8.0/24"},
						ASPath:   []int{65400},
					},
					Checks: []schema.CheckSpec{{
						Type:     "route",
						Name:     "pe2 rejects 8.8.8.0/24 from peer1",
						Node:     "pe2",
						Prefix:   "8.8.8.0/24",
						Protocol: "bgp",
						Present:  &pFalse,
					}},
				},
			},
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown preset %q (use 06 or 30)\n", *preset)
		os.Exit(2)
	}

	spec, err := planner.AssembleSpec("topology.clab.yml", 180, items)
	if err != nil {
		fmt.Fprintf(os.Stderr, "assemble sample spec: %v\n", err)
		os.Exit(1)
	}
	yml, err := netdryrun.RenderYAML(spec)
	if err != nil {
		fmt.Fprintf(os.Stderr, "render sample yaml: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(yml)
}
