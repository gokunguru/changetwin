package netdryrun

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strings"

	"github.com/gokunguru/changetwin/internal/schema"
)

// Executor runs a CLI command and returns combined output and process exit code.
type Executor interface {
	Run(ctx context.Context, name string, args ...string) (output string, exitCode int, err error)
}

// OSExecutor executes the real netdryrun binary on the host.
type OSExecutor struct{}

// Run executes the named command, mapping ExitError codes without treating
// Netdryrun's non-zero test verdicts (1=fail, 2=not tested, 3=inconclusive) as OS errors.
func (OSExecutor) Run(ctx context.Context, name string, args ...string) (string, int, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf

	err := cmd.Run()
	if err == nil {
		return buf.String(), 0, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return buf.String(), exitErr.ExitCode(), nil
	}
	return buf.String(), -1, fmt.Errorf("run %s %v: %w", name, args, err)
}

// CheckOutcome captures a single parsed [PASS] / [FAIL] / [INCONCLUSIVE] check line.
type CheckOutcome struct {
	Status   string `json:"status"`
	Scenario string `json:"scenario,omitempty"`
	Check    string `json:"check"`
	Reason   string `json:"reason"`
	RawLine  string `json:"raw_line"`
}

// RunResult summarizes a Netdryrun run/check execution and exposes localized failures.
type RunResult struct {
	Verdict   schema.Verdict `json:"verdict"`
	ExitCode  int            `json:"exit_code"`
	Passed    int            `json:"passed"`
	Failed    int            `json:"failed"`
	Outcomes  []CheckOutcome `json:"outcomes"`
	Failures  []CheckOutcome `json:"failures"`
	RawOutput string         `json:"raw_output"`
}

var checkLineRe = regexp.MustCompile(`^\s*\[(PASS|FAIL|INCONCLUSIVE|NOT_TESTED)\]\s+(?:\[([^\]]+)\]\s+)?(.+?)(?:\s+--\s+(.+?))?(?:\s+\([0-9.]+s\))?\s*$`)

// ParseOutput parses Netdryrun CLI stdout into structured verdicts and localized failures.
func ParseOutput(output string, exitCode int) RunResult {
	res := RunResult{
		ExitCode:  exitCode,
		Verdict:   exitToVerdict(exitCode),
		RawOutput: output,
	}

	for _, line := range strings.Split(output, "\n") {
		m := checkLineRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		outcome := CheckOutcome{
			Status:   m[1],
			Scenario: strings.TrimSpace(m[2]),
			Check:    strings.TrimSpace(m[3]),
			Reason:   strings.TrimSpace(m[4]),
			RawLine:  strings.TrimSpace(line),
		}
		// Netdryrun 0.4.3 prints a check it could not prove as "[FAIL] ... -- inconclusive: ..."
		// and exits 3. It is not a failure of the network under test.
		if outcome.Status == "FAIL" && strings.HasPrefix(strings.ToLower(outcome.Reason), "inconclusive:") {
			outcome.Status = "INCONCLUSIVE"
		}
		res.Outcomes = append(res.Outcomes, outcome)
		switch outcome.Status {
		case "PASS":
			res.Passed++
		case "FAIL":
			res.Failed++
			res.Failures = append(res.Failures, outcome)
		}
	}
	return res
}

func exitToVerdict(exitCode int) schema.Verdict {
	switch exitCode {
	case 0:
		return schema.VerdictPass
	case 1:
		return schema.VerdictFail
	case 2:
		return schema.VerdictNotTested
	case 3:
		return schema.VerdictInconclusive
	default:
		return schema.VerdictNotTested
	}
}

// Runner invokes `netdryrun` subcommands (`validate`, `run`, `check`).
type Runner struct {
	Binary string
	Exec   Executor
}

// NewRunner creates a Runner defaulting to the `netdryrun` binary in PATH.
func NewRunner(exec Executor) *Runner {
	if exec == nil {
		exec = OSExecutor{}
	}
	return &Runner{
		Binary: "netdryrun",
		Exec:   exec,
	}
}

// Validate runs `netdryrun validate <target>` without deploying containerlab.
func (r *Runner) Validate(ctx context.Context, target string) error {
	out, code, err := r.Exec.Run(ctx, r.Binary, "validate", target)
	if err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("netdryrun validate failed (exit %d): %s", code, strings.TrimSpace(out))
	}
	return nil
}

// Run deploys and evaluates `<target>` via `netdryrun run <target>`.
func (r *Runner) Run(ctx context.Context, target string) (RunResult, error) {
	return r.invoke(ctx, "run", target)
}

// Check evaluates an already-deployed lab via `netdryrun check <target>`.
func (r *Runner) Check(ctx context.Context, target string) (RunResult, error) {
	return r.invoke(ctx, "check", target)
}

func (r *Runner) invoke(ctx context.Context, subcmd, target string) (RunResult, error) {
	out, code, err := r.Exec.Run(ctx, r.Binary, subcmd, target)
	if err != nil {
		return RunResult{Verdict: schema.VerdictNotTested, ExitCode: code, RawOutput: out}, err
	}
	return ParseOutput(out, code), nil
}
