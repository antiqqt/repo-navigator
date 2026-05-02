package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/antiqqt/reponavigator/internal/models"
)

type SandboxMode string

const (
	Subprocess SandboxMode = "subprocess"
	NoopExec   SandboxMode = "noop"
	Docker     SandboxMode = "docker"
)

const DefaultSandboxDockerImage = "golang:bookworm"

// RunTests runs go test ./... (+ optional flags) isolated to repo dir.
type RunTests struct {
	RepoRoot    string
	Mode        SandboxMode
	DockerImage string // used when Mode == Docker; empty → DefaultSandboxDockerImage
	CmdExtras   []string
}

func NewRunTests(repoRoot string, mode SandboxMode, dockerImage string) *RunTests {
	return &RunTests{RepoRoot: repoRoot, Mode: mode, DockerImage: strings.TrimSpace(dockerImage)}
}

func (r *RunTests) Name() string { return "run_tests" }
func (r *RunTests) Description() string {
	return "Runs `go test ./...` inside the repo; optional JSON {\"args\":[\"-short\"]}"
}

type runTestsInput struct {
	Args []string `json:"args"`
}

func (r *RunTests) sandboxDockerImage() string {
	if strings.TrimSpace(r.DockerImage) != "" {
		return strings.TrimSpace(r.DockerImage)
	}
	return DefaultSandboxDockerImage
}

// dockerSandboxArgv is argv after `docker` for `docker run` with repo mounted at /workspace.
func dockerSandboxArgv(repoAbs, image string, goArgs []string) []string {
	args := []string{"run", "--rm"}
	if runtime.GOOS != "windows" {
		uid, gid := os.Getuid(), os.Getgid()
		if uid >= 0 && gid >= 0 {
			args = append(args, "--user", fmt.Sprintf("%d:%d", uid, gid))
		}
	}
	args = append(args,
		"-v", repoAbs+":/workspace",
		"-w", "/workspace",
		image,
	)
	args = append(args, "go")
	args = append(args, goArgs...)
	return args
}

func dockerSandboxCommand(ctx context.Context, repoAbs, image string, goArgs []string) *exec.Cmd {
	return exec.CommandContext(ctx, "docker", dockerSandboxArgv(repoAbs, image, goArgs)...)
}

func formatDockerSandboxCommand(repoAbs, image string, goArgs []string) string {
	return "docker " + strings.Join(dockerSandboxArgv(repoAbs, image, goArgs), " ")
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

	goArgs := []string{"test", "./..."}
	goArgs = append(goArgs, r.CmdExtras...)
	goArgs = append(goArgs, in.Args...)

	var (
		cmd         *exec.Cmd
		displayCmd  string
		repoAbs     = r.RepoRoot
		combinedErr string
	)

	switch r.Mode {
	case Docker:
		img := r.sandboxDockerImage()
		cmd = dockerSandboxCommand(ctx, repoAbs, img, goArgs)
		displayCmd = formatDockerSandboxCommand(repoAbs, img, goArgs)
	default:
		cmd = exec.CommandContext(ctx, "go", goArgs...)
		cmd.Dir = r.RepoRoot
		displayCmd = fmt.Sprintf("go %v", strings.Join(goArgs, " "))
	}

	outb, err := cmd.CombinedOutput()
	exitCode := 0
	if err != nil {
		combinedErr = err.Error()
		if xe, ok := err.(*exec.ExitError); ok {
			exitCode = xe.ExitCode()
		}
		rpt := models.SandboxReport{
			Command:   displayCmd,
			Stdout:    string(outb),
			Stderr:    combinedErr,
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
		Command:   displayCmd,
		Stdout:    string(outb),
		ExitCode:  exitCode,
		Succeeded: true,
		Duration:  "bounded by context",
	}
	bb, err := json.Marshal(rpt)
	return string(bb), err
}
