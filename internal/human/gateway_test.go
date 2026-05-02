package human

import (
	"context"
	"testing"

	"github.com/antiqqt/reponavigator/internal/models"
)

func TestClipGateway_ReviewPatch_autoApprove(t *testing.T) {
	g := NewClipGateway()
	resp, err := g.ReviewPatch(context.Background(), "diff --git\n", 1, true)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Decision != models.HumanApprove {
		t.Fatal(resp.Decision)
	}
}
