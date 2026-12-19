package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/gokunguru/changetwin/internal/cardsvg"
	"github.com/gokunguru/changetwin/internal/pipeline"
)

// runRender is the offline presentation command: it loads a saved Result JSON
// (as written by `check-diff --json` or `run-case --json`) and renders the HTML
// review card, the Markdown PR comment, and/or the SVG preview card. It never
// calls Fireworks Nexus or Netdryrun.
func runRender(args []string) int {
	fs := flag.NewFlagSet("render", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	resultPath := fs.String("result", "", "Path to a saved Result JSON file")
	htmlOut := fs.String("html", "", "Optional path for the self-contained HTML review card")
	prOut := fs.String("pr-comment", "", "Optional path for the Markdown PR comment")
	svgOut := fs.String("svg", "", "Optional path for the static SVG preview card")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "error: unexpected arguments: %s\n", strings.Join(fs.Args(), " "))
		return 2
	}
	if strings.TrimSpace(*resultPath) == "" {
		fmt.Fprintln(os.Stderr, "error: --result is required")
		return 2
	}

	data, err := os.ReadFile(*resultPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: read result %s: %v\n", *resultPath, err)
		return 1
	}
	var res pipeline.Result
	if err := json.Unmarshal(data, &res); err != nil {
		fmt.Fprintf(os.Stderr, "error: decode result %s: %v\n", *resultPath, err)
		return 1
	}

	wrote := false
	if strings.TrimSpace(*htmlOut) != "" {
		html, err := pipeline.FormatReportHTML(res)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: render HTML: %v\n", err)
			return 1
		}
		if err := writeFileEnsuringDir(*htmlOut, html); err != nil {
			fmt.Fprintf(os.Stderr, "error: write HTML %s: %v\n", *htmlOut, err)
			return 1
		}
		wrote = true
	}
	if strings.TrimSpace(*prOut) != "" {
		if err := writeFileEnsuringDir(*prOut, pipeline.FormatPRComment(res)); err != nil {
			fmt.Fprintf(os.Stderr, "error: write PR comment %s: %v\n", *prOut, err)
			return 1
		}
		wrote = true
	}
	if strings.TrimSpace(*svgOut) != "" {
		if err := writeFileEnsuringDir(*svgOut, cardsvg.Render(res)); err != nil {
			fmt.Fprintf(os.Stderr, "error: write SVG %s: %v\n", *svgOut, err)
			return 1
		}
		wrote = true
	}
	if !wrote {
		fmt.Print(pipeline.FormatPRComment(res))
	}
	return 0
}
