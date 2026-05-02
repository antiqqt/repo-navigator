package orchestrator

import (
	"testing"

	"github.com/antiqqt/reponavigator/internal/models"
)

func TestHumanRejectMessage(t *testing.T) {
	if humanRejectMessage(models.HumanPatchResponse{Note: "no tests"}) != "human reject: no tests" {
		t.Fatal()
	}
	if humanRejectMessage(models.HumanPatchResponse{}) != "human rejected patch proposal" {
		t.Fatal()
	}
}
