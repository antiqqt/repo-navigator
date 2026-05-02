package tools

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/antiqqt/reponavigator/internal/models"
)

func TestRunTests_noopSkipsExec(t *testing.T) {
	rt := NewRunTests(t.TempDir(), NoopExec)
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
