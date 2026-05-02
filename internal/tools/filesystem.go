package tools

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ReadFile implements read_file.
type ReadFile struct {
	repoRoot string
}

func NewReadFile(repoRoot string) *ReadFile {
	return &ReadFile{repoRoot: repoRoot}
}

func (r *ReadFile) Name() string { return "read_file" }
func (r *ReadFile) Description() string {
	return "Read UTF-8 file contents beneath the repository root; input JSON: {\"path\":\"relative/or/absolute/path\"}"
}

type readPathInput struct {
	Path string `json:"path"`
}

func (r *ReadFile) Execute(input string) (string, error) {
	var in readPathInput
	if err := json.Unmarshal([]byte(strings.TrimSpace(input)), &in); err != nil {
		return "", fmt.Errorf("decode read_file input (JSON): %w", err)
	}
	repoAbs, err := filepath.Abs(filepath.Clean(r.repoRoot))
	if err != nil {
		return "", err
	}
	candidate := filepath.Clean(filepath.Join(repoAbs, filepath.Clean(strings.TrimPrefix(in.Path, "/"))))
	if filepath.IsAbs(in.Path) {
		candidate = filepath.Clean(in.Path)
	}
	absFile, err := filepath.Abs(candidate)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(repoAbs, absFile)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("path escapes repo root")
	}
	b, err := os.ReadFile(absFile)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// ListFiles implements list_files.
type ListFiles struct {
	repoRoot string
	MaxFiles int // safety cap for scaffolding
}

func NewListFiles(repoRoot string, maxFiles int) *ListFiles {
	if maxFiles <= 0 {
		maxFiles = 500
	}
	return &ListFiles{repoRoot: repoRoot, MaxFiles: maxFiles}
}

func (l *ListFiles) Name() string { return "list_files" }
func (l *ListFiles) Description() string {
	return "Recursive file listing capped for safety; input JSON {\"subpath\":\"\",\"limit\":500}"
}

type listInput struct {
	Subpath string `json:"subpath"`
	Limit   int    `json:"limit"`
}

func (l *ListFiles) Execute(input string) (string, error) {
	in := listInput{}
	_ = json.Unmarshal([]byte(strings.TrimSpace(input)), &in)
	limit := in.Limit
	if limit <= 0 {
		limit = l.MaxFiles
	}
	repoAbs, err := filepath.Abs(filepath.Clean(l.repoRoot))
	if err != nil {
		return "", err
	}
	base := filepath.Clean(filepath.Join(repoAbs, filepath.Clean(in.Subpath)))
	baseAbs, err := filepath.Abs(base)
	if err != nil {
		return "", err
	}
	relRoot, err := filepath.Rel(repoAbs, baseAbs)
	if err != nil || strings.HasPrefix(relRoot, "..") {
		return "", fmt.Errorf("list_files subpath escapes repo root")
	}

	var paths []string
	err = filepath.WalkDir(baseAbs, func(path string, d os.DirEntry, err error) error {
		if err != nil || len(paths) >= limit {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		rel, rerr := filepath.Rel(repoAbs, path)
		if rerr == nil && !strings.HasPrefix(rel, "..") {
			paths = append(paths, rel)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	b, err := json.Marshal(paths)
	return string(b), err
}
