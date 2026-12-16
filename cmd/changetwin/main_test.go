package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gokunguru/changetwin/internal/pipeline"
)

func TestCLIRequiredArguments(t *testing.T) {
	for _, command := range []string{"run-case", "benchmark"} {
		t.Run(command, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=TestCLIHelperProcess", "--", command)
			cmd.Env = append(os.Environ(), "CHANGETWIN_CLI_HELPER=1")
			output, err := cmd.CombinedOutput()
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != 2 {
				t.Fatalf("expected exit 2, output=%s err=%v", output, err)
			}
			if !strings.Contains(string(output), "required") {
				t.Fatalf("expected required-argument error, got %s", output)
			}
		})
	}
}

func TestCLIHelperProcess(t *testing.T) {
	if os.Getenv("CHANGETWIN_CLI_HELPER") != "1" {
		return
	}
	sep := 0
	for i, arg := range os.Args {
		if arg == "--" {
			sep = i + 1
			break
		}
	}
	os.Args = append([]string{"changetwin"}, os.Args[sep:]...)
	main()
}

func TestWriteHTMLReport(t *testing.T) {
	path := filepath.Join(t.TempDir(), "review.html")
	res := pipeline.Result{CaseID: "case-1", Ticket: "<script>alert(1)</script>", Outcome: pipeline.OutcomeReadyForApproval, Safe: true}
	if err := writeHTMLReport(path, res); err != nil {
		t.Fatalf("writeHTMLReport failed: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "&lt;script&gt;alert(1)&lt;/script&gt;") || strings.Contains(string(data), "<script>alert(1)</script>") {
		t.Fatalf("HTML was not safely escaped: %s", data)
	}
}

func TestDefaultCorpusTopo(t *testing.T) {
	for _, want := range []string{"ce1:eth1", "pe1:eth1", "pe1:eth2", "pe1:eth3", "pe2:eth2", "peer1:eth1", "AS65000", "AS65100", "AS65200", "AS65300"} {
		if !strings.Contains(defaultCorpusTopo, want) {
			t.Errorf("default topology missing %q", want)
		}
	}
}

func TestLoadSingleCase(t *testing.T) {
	if _, err := loadSingleCase([]byte(`[{"id":"01-one"}]`), ""); err == nil || !strings.Contains(err.Error(), "--case-id") {
		t.Fatalf("expected --case-id error, got %v", err)
	}
	c, err := loadSingleCase([]byte(`[{"id":"01-one","ticket":"first"},{"id":"02-two","ticket":"second"}]`), "02")
	if err != nil || c.ID != "02-two" || c.Ticket != "second" {
		t.Fatalf("unexpected case=%+v err=%v", c, err)
	}
}
