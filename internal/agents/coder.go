package agents

import (
	"context"

	"github.com/antiqqt/reponavigator/internal/llm"
	"github.com/antiqqt/reponavigator/internal/models"
)

type CoderAgent struct {
	Runtime *llm.Runtime
}

func (c CoderAgent) Code(ctx context.Context, in models.CoderSessionInput) (models.CoderResult, error) {
	return c.Runtime.RunCoderFlow(ctx, in)
}
