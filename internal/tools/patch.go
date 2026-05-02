package tools

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/antiqqt/reponavigator/internal/models"
)

// ApplyPatch validates and stages a unified diff on disk — does not mutate working tree blindly.
type ApplyPatch struct {
	StagingDir string
}

func NewApplyPatch(stagingDir string) *ApplyPatch {
	return &ApplyPatch{StagingDir: stagingDir}
}

func (a *ApplyPatch) Name() string { return "apply_patch" }
func (a *ApplyPatch) Description() string {
	return "Writes unified diff proposal to staging file for later human-reviewed apply; input JSON {\"patch\":\"diff --git ...\"}"
}

type patchInput struct {
	Patch string `json:"patch"`
}

func (a *ApplyPatch) Execute(input string) (string, error) {
	var in patchInput
	if err := json.Unmarshal([]byte(strings.TrimSpace(input)), &in); err != nil {
		return "", fmt.Errorf("decode apply_patch JSON: %w", err)
	}
	if strings.TrimSpace(in.Patch) == "" {
		return "", fmt.Errorf("empty patch")
	}
	if err := os.MkdirAll(a.StagingDir, 0o755); err != nil {
		return "", err
	}
	f := filepath.Join(a.StagingDir, "proposed.patch")
	if err := os.WriteFile(f, []byte(in.Patch), 0o644); err != nil {
		return "", err
	}
	r := models.SandboxReport{
		Command: fmt.Sprintf("(record) proposed patch staged at %s", f),
		Stdout:  f,
	}
	b, err := json.Marshal(r)
	return string(b), err
}
