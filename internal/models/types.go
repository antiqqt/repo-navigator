// Package models holds shared structs for RepoNavigator pipelines.
package models

import "time"

// RepoSummary is a compact view of the local repository for planners.
type RepoSummary struct {
	RootPath string   `json:"root_path"`
	IsGit    bool     `json:"is_git"`
	Branch   string   `json:"branch,omitempty"`
	Remotes  []string `json:"remotes,omitempty"`
	TopDirs  []string `json:"top_directories,omitempty"`
	GoModule string   `json:"go_module,omitempty"`
	Hints    []string `json:"hints,omitempty"`
}

// PlanTask describes what to do — not implementation details (planner output).
type PlanTask struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Rationale   string `json:"rationale,omitempty"`
}

// PlanDocument is planner structured output.
type PlanDocument struct {
	Tasks []PlanTask `json:"tasks"`
	Notes string     `json:"notes,omitempty"`
}

// CoderSessionInput is fed into the coder Genkit flow / agent.
type CoderSessionInput struct {
	RepoSummary   RepoSummary `json:"repo_summary"`
	Task          PlanTask    `json:"task"`
	Feedback      []string    `json:"feedback,omitempty"` // reviewer / tooling
	LastDiff      string      `json:"last_diff,omitempty"`
	MaxReActSteps int         `json:"max_re_act_steps,omitempty"`
	ModelName     string      `json:"model_name,omitempty"`
}

// ReActTurn captures one cycle for tracing (logged outside the LLM transcript).
type ReActTurn struct {
	Thought         string `json:"thought,omitempty"`
	Action          string `json:"action,omitempty"`
	ActionInputHint string `json:"action_input_hint,omitempty"`
	Observation     string `json:"observation,omitempty"`
	At              int64  `json:"timestamp_unix_ms,omitempty"`
}

// CoderResult is emitted after running the coder flow.
type CoderResult struct {
	UnifiedDiff   string      `json:"unified_diff"`
	TranscriptLog string      `json:"transcript_log,omitempty"`
	Turns         []ReActTurn `json:"react_turns,omitempty"`
	Terminated    string      `json:"terminated_reason"` // final_patch | max_iterations | error
	ModelTrace    []string    `json:"-"`                 // ephemeral console lines when verbose
	GeneratedAt   time.Time   `json:"generated_at"`
}

// SandboxReport wraps isolated command execution outcomes.
type SandboxReport struct {
	Command   string `json:"command"`
	Stdout    string `json:"stdout"`
	Stderr    string `json:"stderr"`
	ExitCode  int    `json:"exit_code"`
	Duration  string `json:"duration,omitempty"`
	Succeeded bool   `json:"succeeded"`
}

// ReviewResult is reviewer structured output.
type ReviewResult struct {
	Approved bool     `json:"approved"`
	Feedback []string `json:"feedback,omitempty"`
	Risk     string   `json:"risk_assessment,omitempty"`
}

// HumanPatchDecision is returned from HITL when reviewing a patch.
type HumanPatchDecision string

const (
	HumanApprove HumanPatchDecision = "approve"
	HumanReject  HumanPatchDecision = "reject"
	HumanEdit    HumanPatchDecision = "edit"
)

// HumanPatchResponse contains HITL outcome for a patch proposal.
type HumanPatchResponse struct {
	Decision    HumanPatchDecision `json:"decision"`
	EditedPatch string             `json:"edited_patch,omitempty"`
	Note        string             `json:"note,omitempty"`
}
