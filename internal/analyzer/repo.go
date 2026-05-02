package analyzer

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/antiqqt/reponavigator/internal/models"
)

// Summarize collects a deterministic, minimal overview of repoPath.
func Summarize(repoPath string) models.RepoSummary {
	sum := models.RepoSummary{
		RootPath: repoPath,
	}

	gitDir := filepath.Join(repoPath, ".git")

	if st, err := os.Stat(gitDir); err == nil && st.IsDir() {
		sum.IsGit = true
		sum.Branch = strings.TrimSpace(gitOutput(repoPath, "rev-parse", "--abbrev-ref", "HEAD"))
		remRaw := gitOutput(repoPath, "remote", "-v")

		for _, line := range strings.Split(remRaw, "\n") {
			line = strings.TrimSpace(line)
			if strings.HasSuffix(line, "(fetch)") {
				fields := strings.Fields(line)
				if len(fields) > 1 {
					sum.Remotes = append(sum.Remotes, fields[1])
				}
			}
		}
	}

	entries, err := os.ReadDir(repoPath)
	if err != nil {
		sum.Hints = append(sum.Hints, "unable to read root: "+err.Error())
		return sum
	}
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			sum.TopDirs = append(sum.TopDirs, e.Name())
		}
	}

	if b, err := os.ReadFile(filepath.Join(repoPath, "go.mod")); err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "module ") {
				sum.GoModule = strings.TrimSpace(strings.TrimPrefix(line, "module "))
				break
			}
		}
	}

	sum.Hints = append(sum.Hints, "analyzer is heuristic-only; augment with coder tools.")
	return sum
}

func gitOutput(dir string, args ...string) string {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return string(out)
}
