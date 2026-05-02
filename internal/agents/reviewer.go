package agents

import (
	"context"

	"github.com/antiqqt/reponavigator/internal/llm"
	"github.com/antiqqt/reponavigator/internal/models"
)

type ReviewerAgent struct {
	Runtime *llm.Runtime
}

func (r ReviewerAgent) Evaluate(ctx context.Context, in llm.ReviewerFlowInput) (models.ReviewResult, error) {
	return r.Runtime.RunReviewerFlow(ctx, in)
}
