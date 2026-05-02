package llm

import "github.com/antiqqt/reponavigator/internal/models"

// PlannerFlowInput is the traced planner boundary.
type PlannerFlowInput struct {
	Summary models.RepoSummary `json:"repo_summary"`
}

// ReviewerFlowInput feeds the reviewer structured flow.
type ReviewerFlowInput struct {
	UnifiedDiff  string `json:"unified_diff"`
	TestStdout   string `json:"test_stdout"`
	TestExitCode int    `json:"test_exit_code"`
}
