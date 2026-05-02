package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAbsRepoPath_explicitDir(t *testing.T) {
	root := t.TempDir()
	got, err := AbsRepoPath(root)
	if err != nil {
		t.Fatal(err)
	}
	want, err := filepath.Abs(root)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("%q vs %q", got, want)
	}
}

func TestAbsRepoPath_nonDirectory(t *testing.T) {
	f := filepath.Join(t.TempDir(), "file.txt")
	if err := os.WriteFile(f, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := AbsRepoPath(f); err == nil {
		t.Fatal("expected error for non-directory")
	}
}

func TestAbsRepoPath_missing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nope")
	if _, err := AbsRepoPath(path); err == nil {
		t.Fatal("expected missing path error")
	}
}

func TestLoaderResolved_defaults(t *testing.T) {
	l := NewLoader()
	r := l.Resolved()
	if r.Model != "openai/gpt-4o-mini" {
		t.Fatalf("model: %s", r.Model)
	}
	if r.MaxIterations != 5 || r.MaxReActStepsPerRound != 12 {
		t.Fatalf("iterations %+v", r)
	}
	if r.SandboxMode != "subprocess" {
		t.Fatalf("sandbox: %s", r.SandboxMode)
	}
	if r.SandboxDockerImage != "golang:bookworm" {
		t.Fatalf("sandbox.docker.image: %s", r.SandboxDockerImage)
	}
	if r.AutoApprove || r.VerboseLogging {
		t.Fatal("defaults should be false")
	}
}
