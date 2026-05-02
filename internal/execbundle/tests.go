package execbundle

import (
	"encoding/json"
	"errors"

	"github.com/antiqqt/reponavigator/internal/models"
	"github.com/antiqqt/reponavigator/internal/tools"
)

var ErrMalformedReport = errors.New("sandbox payload missing fields")

// RunGoTests executes go test ./... under repoRoot respecting sandbox mode knobs.
func RunGoTests(repoRoot string, mode string, dockerImage string) (*models.SandboxReport, error) {
	var sandboxMode tools.SandboxMode
	switch mode {
	case string(tools.NoopExec):
		sandboxMode = tools.NoopExec
	case string(tools.Docker):
		sandboxMode = tools.Docker
	default:
		sandboxMode = tools.Subprocess
	}
	rt := tools.NewRunTests(repoRoot, sandboxMode, dockerImage)
	out, err := rt.Execute("{}")
	if err != nil {
		return nil, err
	}
	var rep models.SandboxReport
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		return nil, errors.Join(err, ErrMalformedReport)
	}
	return &rep, nil
}
