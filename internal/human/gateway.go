package human

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/antiqqt/reponavigator/internal/models"
)

// ClipGateway implements blocking CLI prompts for RepoNavigator HITL.
type ClipGateway struct {
	In  *bufio.Scanner
	Out Writer
	// Optional async decisions from api.Server (non-blocking probe then CLI fallback).
	HTTPDecisions <-chan models.HumanPatchResponse
}

// Writer abstracts stdout/testing.
type Writer interface {
	Write([]byte) (int, error)
}

type clipWriter struct{}

func (clipWriter) Write(b []byte) (int, error) { return os.Stdout.Write(b) }

func NewClipGateway() *ClipGateway {
	return &ClipGateway{In: bufio.NewScanner(os.Stdin), Out: clipWriter{}}
}

func (g *ClipGateway) println(msg string) {
	_, _ = fmt.Fprintln(g.Out, msg)
}

// Ask fulfills tools.HumanResponder.
func (g *ClipGateway) Ask(ctx context.Context, question string) (string, error) {
	g.println("[ask_human]")
	g.println(question)
	g.println("(answer)")
	if !g.In.Scan() {
		return "", fmt.Errorf("no stdin available")
	}
	return strings.TrimSpace(g.In.Text()), nil
}

// ReviewPatch waits for approve / reject / edit from the CLI operator.
func (g *ClipGateway) ReviewPatch(ctx context.Context, patch string, previewLines int, autoApprove bool) (models.HumanPatchResponse, error) {
	if autoApprove {
		return models.HumanPatchResponse{
			Decision: models.HumanApprove,
			Note:     "auto-approve enabled",
		}, nil
	}
	if g.HTTPDecisions != nil {
		select {
		case resp := <-g.HTTPDecisions:
			return resp, nil
		case <-ctx.Done():
			return models.HumanPatchResponse{}, ctx.Err()
		case <-time.After(75 * time.Millisecond):
		}
	}
	g.println("--- proposed patch preview (truncated) ---")
	lines := strings.Split(patch, "\n")
	show := previewLines
	if show <= 0 {
		show = 40
	}
	for i := 0; i < len(lines) && i < show; i++ {
		g.println(lines[i])
	}
	if len(lines) > show {
		g.println(fmt.Sprintf("... truncated (%d lines total)", len(lines)))
	}
	g.println("Decision? [approve|reject|edit]")

	if !g.In.Scan() {
		return models.HumanPatchResponse{}, fmt.Errorf("no stdin")
	}
	choice := strings.ToLower(strings.TrimSpace(g.In.Text()))
	switch choice {
	case "approve", "a", "y", "yes":
		return models.HumanPatchResponse{Decision: models.HumanApprove}, nil
	case "reject", "n", "no":
		return models.HumanPatchResponse{Decision: models.HumanReject}, nil
	case "edit", "e":
		g.println("Paste replacement unified diff, end with lone line EOF or empty line + Ctrl-D:")
		var b strings.Builder
		for g.In.Scan() {
			line := g.In.Text()
			if strings.TrimSpace(line) == "```" || line == "END" {
				break
			}
			fmt.Fprintln(&b, line)
		}
		return models.HumanPatchResponse{Decision: models.HumanEdit, EditedPatch: strings.TrimSuffix(b.String(), "\n")}, nil
	default:
		return models.HumanPatchResponse{Decision: models.HumanReject, Note: fmt.Sprintf("unrecognized input: %q", choice)}, nil
	}
}
