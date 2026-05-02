package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

const (
	envPrefix = "REPONAVIGATOR"
)

// Loader binds Viper to env + optional config file.
type Loader struct {
	v *viper.Viper
}

func NewLoader() *Loader {
	v := viper.New()
	v.SetEnvPrefix(envPrefix)
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// sensible defaults — override via REPONAVIGATOR_* or config YAML
	v.SetDefault("model", "openai/gpt-4o-mini")
	v.SetDefault("max_iterations", 5)
	v.SetDefault("max_re_act_steps_per_round", 12)
	v.SetDefault("sandbox.mode", "subprocess") // subprocess | noop | docker
	v.SetDefault("sandbox.docker.image", "golang:bookworm")
	v.SetDefault("hitl.listen", "") // ":8099" enables optional HTTP hints
	v.SetDefault("hitl.auto_approve", false)
	v.SetDefault("logging.verbose", false)

	return &Loader{v: v}
}

func (l *Loader) Viper() *viper.Viper { return l.v }

// Load reads ~/.reponavigator.yaml optionally and applies flags-derived overrides separately.
func (l *Loader) Load() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	l.v.SetConfigName(".reponavigator")
	l.v.SetConfigType("yaml")
	l.v.AddConfigPath(home)
	l.v.AddConfigPath(".")
	_ = l.v.ReadInConfig()
	return nil
}

// Resolved bundles commonly used knobs after Load + flag binding.
type Resolved struct {
	Model                 string
	MaxIterations         int
	MaxReActStepsPerRound int
	SandboxMode           string
	SandboxDockerImage    string // used when SandboxMode == "docker"
	HITListenAddr         string
	VerboseLogging        bool
	AutoApprove           bool // set from CLI flags, not yaml by default
}

func (r *Loader) Resolved() Resolved {
	v := r.v
	return Resolved{
		Model:                 v.GetString("model"),
		MaxIterations:         v.GetInt("max_iterations"),
		MaxReActStepsPerRound: v.GetInt("max_re_act_steps_per_round"),
		SandboxMode:           v.GetString("sandbox.mode"),
		SandboxDockerImage:    v.GetString("sandbox.docker.image"),
		HITListenAddr:         v.GetString("hitl.listen"),
		VerboseLogging:        v.GetBool("logging.verbose"),
		AutoApprove:           v.GetBool("hitl.auto_approve"),
	}
}

func AbsRepoPath(p string) (string, error) {
	p = filepath.Clean(strings.TrimSpace(p))
	if p == "" || p == "." {
		var err error
		p, err = os.Getwd()
		if err != nil {
			return "", fmt.Errorf("getwd: %w", err)
		}
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	st, err := os.Stat(abs)
	if err != nil {
		return "", err
	}
	if !st.IsDir() {
		return "", errors.New("repository path must be a directory")
	}
	return abs, nil
}
