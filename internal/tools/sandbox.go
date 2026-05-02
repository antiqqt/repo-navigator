package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/antiqqt/reponavigator/internal/models"
)

type SandboxMode string

const (
	Subprocess SandboxMode = "subprocess"
	NoopExec   SandboxMode = "noop"
)

// RunTests runs go test ./... (+ optional flags) isolated to repo dir.
type RunTests struct {
	RepoRoot  string
	Mode      SandboxMode
	CmdExtras []string
}

func NewRunTests(repoRoot string, mode SandboxMode) *RunTests {
	return &RunTests{RepoRoot: repoRoot, Mode: mode}
}

func (r *RunTests) Name() string { return "run_tests" }
func (r *RunTests) Description() string {
	return "Runs `go test ./...` inside the repo; optional JSON {\"args\":[\"-short\"]}"
}

type runTestsInput struct {
	Args []string `json:"args"`
}

func (r *RunTests) Execute(input string) (string, error) {
	in := runTestsInput{}
	_ = json.Unmarshal([]byte(strings.TrimSpace(input)), &in)

	if r.Mode == NoopExec {
		rpt := models.SandboxReport{
			Command:   "(noop) skipped go test — sandbox.mode",
			Succeeded: true,
		}
		b, _ := json.Marshal(rpt)
		return string(b), nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	args := []string{"test", "./..."}
	args = append(args, r.CmdExtras...)
	args = append(args, in.Args...)
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = r.RepoRoot
	outb, err := cmd.CombinedOutput()
	exitCode := 0
	if err != nil {
		if xe, ok := err.(*exec.ExitError); ok {
			exitCode = xe.ExitCode()
		}
		rpt := models.SandboxReport{
			Command:   fmt.Sprintf("go %v", strings.Join(args, " ")),
			Stdout:    string(outb),
			Stderr:    err.Error(),
			ExitCode:  exitCode,
			Succeeded: exitCode == 0,
			Duration:  "bounded by context",
		}
		bb, je := json.Marshal(rpt)
		if je != nil {
			return "", je
		}
		return string(bb), nil
	}

	rpt := models.SandboxReport{
		Command:   fmt.Sprintf("go %v", strings.Join(args, " ")),
		Stdout:    string(outb),
		ExitCode:  exitCode,
		Succeeded: true,
		Duration:  "bounded by context",
	}
	bb, err := json.Marshal(rpt)
	return string(bb), err
}
