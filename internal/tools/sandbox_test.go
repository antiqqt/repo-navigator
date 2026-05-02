package tools

import (
	"encoding/json"
	"runtime"
	"strings"
	"testing"

	"github.com/antiqqt/reponavigator/internal/models"
)

func TestRunTests_noopSkipsExec(t *testing.T) {
	rt := NewRunTests(t.TempDir(), NoopExec, "")
	out, err := rt.Execute("{}")
	if err != nil {
		t.Fatal(err)
	}
	var rep models.SandboxReport
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatal(err)
	}
	if !rep.Succeeded {
		t.Fatal(rep)
	}
	if !strings.Contains(rep.Command, "noop") {
		t.Fatalf("command: %q", rep.Command)
	}
}

func TestDockerSandboxArgv_containsMountAndGoTest(t *testing.T) {
	repo := "/tmp/proj"
	img := "golang:custom"
	got := dockerSandboxArgv(repo, img, []string{"test", "./...", "-short"})
	if got[0] != "run" || got[1] != "--rm" {
		t.Fatalf("want run --rm first, got %#v", got[:4])
	}
	mountOk, workOk, imgOk := false, false, false
	for i := range got {
		if got[i] == "-v" && i+1 < len(got) && got[i+1] == repo+":/workspace" {
			mountOk = true
		}
		if got[i] == "-w" && i+1 < len(got) && got[i+1] == "/workspace" {
			workOk = true
		}
		if got[i] == img {
			imgOk = true
		}
	}
	if !mountOk || !workOk || !imgOk {
		t.Fatalf("mount/work/image flags missing: %#v", got)
	}
	goTestOk := false
	for i := 0; i < len(got)-3; i++ {
		if got[i] == "go" && got[i+1] == "test" && got[i+2] == "./..." && got[i+3] == "-short" {
			goTestOk = true
			break
		}
	}
	if !goTestOk {
		t.Fatalf("expected go test ./... -short in argv: %#v", got)
	}
	if runtime.GOOS != "windows" {
		userOk := false
		for i := range got {
			if got[i] == "--user" && i+1 < len(got) {
				userOk = true
				break
			}
		}
		if !userOk {
			t.Fatal("expected --user on non-windows")
		}
	}
}
