package orchestrator

import (
	"log/slog"
)

// Phase names stable machine labels for deterministic logging.
type Phase string

const (
	PhaseAnalyzing Phase = "analyze"
	PhasePlanning  Phase = "planning"
	PhaseCoding    Phase = "coding"
	PhaseSandbox   Phase = "sandbox_execute"
	PhaseReviewing Phase = "reviewing"
	PhaseRepairing Phase = "repair_cycle"
	PhaseHumanGate Phase = "human_gate"
	PhaseApply     Phase = "apply_optional"
)

// LogTransition emits a terse state transition breadcrumb via slog attrs.
func LogTransition(log *slog.Logger, repo string, phase Phase, extras ...any) {
	args := append([]any{"phase", phase, "repo", repo}, extras...)
	log.Info("state_transition", args...)
}
