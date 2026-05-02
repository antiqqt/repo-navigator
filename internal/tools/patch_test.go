package tools

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/antiqqt/reponavigator/internal/models"
)

func TestApplyPatch_writesProposed(t *testing.T) {
	staging := filepath.Join(t.TempDir(), "stage")
	ap := NewApplyPatch(staging)
	patch := "diff --git a/x b/x\n"
	out, err := ap.Execute("{\"patch\":" + mustJSON(patch) + "}")
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(staging, "proposed.patch"))
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != patch {
		t.Fatalf("got %q", b)
	}
	var rep models.SandboxReport
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatal(err)
	}
	if rep.Stdout != filepath.Join(staging, "proposed.patch") {
		t.Fatalf("stdout path: %q", rep.Stdout)
	}
}

func mustJSON(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func TestApplyPatch_emptyRejected(t *testing.T) {
	ap := NewApplyPatch(t.TempDir())
	_, err := ap.Execute(`{"patch":"  "}`)
	if err == nil {
		t.Fatal("want empty patch error")
	}
}

func TestApplyPatch_invalidJSON(t *testing.T) {
	ap := NewApplyPatch(t.TempDir())
	if _, err := ap.Execute(`{`); err == nil {
		t.Fatal("want JSON error")
	}
}
