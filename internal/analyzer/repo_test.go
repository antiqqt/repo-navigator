package analyzer

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestSummarize_minimalRepo(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "pkg"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/demo\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	got := Summarize(root)
	if got.RootPath != root {
		t.Fatalf("root: %s", got.RootPath)
	}
	if got.GoModule != "example.com/demo" {
		t.Fatalf("module: %q", got.GoModule)
	}
	if got.IsGit {
		t.Fatal("unexpected git")
	}

	slices.Sort(got.TopDirs)
	if slices.Compare(got.TopDirs, []string{"pkg"}) != 0 {
		t.Fatalf("top dirs: %v", got.TopDirs)
	}
	found := false
	for _, h := range got.Hints {
		if strings.Contains(h, "heuristic-only") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("hints: %v", got.Hints)
	}
}

func TestSummarize_gitRepo(t *testing.T) {
	root := t.TempDir()
	gitDir := filepath.Join(root, ".git")
	if err := os.MkdirAll(gitDir, 0o755); err != nil {
		t.Fatal(err)
	}
	got := Summarize(root)
	if !got.IsGit {
		t.Fatal("want IsGit")
	}
}

func TestSummarize_missingRoot(t *testing.T) {
	missingRoot := filepath.Join(t.TempDir(), "missing_analyzer_xyz_12345")
	sum := Summarize(missingRoot)
	if sum.RootPath != missingRoot {
		t.Fatal()
	}
	found := false
	for _, h := range sum.Hints {
		if strings.Contains(h, "unable to read root") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected read error hint in %v", sum.Hints)
	}
}
