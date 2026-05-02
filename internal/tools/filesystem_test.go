package tools

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestReadFile_invalidJSON(t *testing.T) {
	rf := NewReadFile(t.TempDir())
	if _, err := rf.Execute(`not-json`); err == nil {
		t.Fatal("want decode error")
	}
}

func TestReadFile_relativePath_ok(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "a", "b.txt")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	rf := NewReadFile(root)
	out, err := rf.Execute(`{"path":"a/b.txt"}`)
	if err != nil {
		t.Fatal(err)
	}
	if out != "hello" {
		t.Fatalf("got %q", out)
	}
}

func TestReadFile_parentEscapeRejected(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "repo")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	evil := filepath.Join(parent, "evil.txt")
	if err := os.WriteFile(evil, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	rf := NewReadFile(root)
	_, err := rf.Execute(`{"path":"../evil.txt"}`)
	if err == nil {
		t.Fatal("path outside repo should fail")
	}
}

func TestReadFile_absoluteOutsideRepo(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "abs_out.txt")
	if err := os.WriteFile(outside, []byte("z"), 0o600); err != nil {
		t.Fatal(err)
	}
	rf := NewReadFile(root)
	_, err := rf.Execute(`{"path":"` + outside + `"}`)
	if err == nil {
		t.Fatal("absolute path outside repo should fail")
	}
}

func TestListFiles_respectsLimit(t *testing.T) {
	root := t.TempDir()
	for _, n := range []string{"a.go", "b.go"} {
		if err := os.WriteFile(filepath.Join(root, n), []byte("//x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte(""), 0o600); err != nil {
		t.Fatal(err)
	}
	list := NewListFiles(root, 10)
	raw, err := list.Execute(`{"subpath":"","limit":2}`)
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	if err := json.Unmarshal([]byte(raw), &paths); err != nil {
		t.Fatal(err)
	}
	if len(paths) != 2 {
		t.Fatalf("want exactly 2 entries with limit=2; got %d: %v", len(paths), paths)
	}
}

func TestListFiles_subpathEscape(t *testing.T) {
	root := t.TempDir()
	list := NewListFiles(root, 10)
	_, err := list.Execute(`{"subpath":"../../etc"}`)
	if err == nil {
		t.Fatal("expected escape error")
	}
}

func TestNewListFiles_zeroMaxUsesDefaultCap(t *testing.T) {
	l := NewListFiles(t.TempDir(), 0)
	if l.MaxFiles != 500 {
		t.Fatalf("%d", l.MaxFiles)
	}
}
