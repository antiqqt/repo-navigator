package agents

import (
	"context"

	"github.com/antiqqt/reponavigator/internal/llm"
	"github.com/antiqqt/reponavigator/internal/models"
)

type PlannerAgent struct {
	Runtime *llm.Runtime
}

func (p PlannerAgent) Plan(ctx context.Context, summary models.RepoSummary) (models.PlanDocument, error) {
	return p.Runtime.RunPlannerFlow(ctx, summary)
}
