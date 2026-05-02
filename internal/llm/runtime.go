package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/core"
	"github.com/firebase/genkit/go/genkit"
	genkitOpenAI "github.com/firebase/genkit/go/plugins/compat_oai/openai"

	"github.com/antiqqt/reponavigator/internal/models"
	"github.com/antiqqt/reponavigator/internal/tools"
)

// Runtime wires Genkit, registered flows, and tool bindings. All agent LLM work runs through flows here.
type Runtime struct {
	G         *genkit.Genkit
	Model     string
	coderCaps []ai.ToolRef

	planner *core.Flow[PlannerFlowInput, models.PlanDocument, struct{}]
	coder   *core.Flow[models.CoderSessionInput, models.CoderResult, struct{}]
	review  *core.Flow[ReviewerFlowInput, models.ReviewResult, struct{}]
}

// NewRuntime constructs Genkit + flows. OpenAI credentials are taken from OPENAI_API_KEY (trimmed) and passed into the compat OpenAI plugin.
func NewRuntime(ctx context.Context, model string, reg *tools.Registry) (*Runtime, error) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	g := genkit.Init(ctx,
		genkit.WithPlugins(&genkitOpenAI.OpenAI{APIKey: apiKey}),
		genkit.WithDefaultModel(model),
	)

	coderTools, err := RegisterStructuredTools(g, reg)
	if err != nil {
		return nil, err
	}

	rt := &Runtime{G: g, Model: model, coderCaps: coderTools}
	rt.planner = rt.definePlannerFlow()
	rt.coder = rt.defineCoderFlow()
	rt.review = rt.defineReviewerFlow()
	return rt, nil
}

func (r *Runtime) RunPlannerFlow(ctx context.Context, summary models.RepoSummary) (models.PlanDocument, error) {
	return r.planner.Run(ctx, PlannerFlowInput{
		Summary: summary,
	})
}

func (r *Runtime) RunCoderFlow(ctx context.Context, in models.CoderSessionInput) (models.CoderResult, error) {
	return r.coder.Run(ctx, in)
}

func (r *Runtime) RunReviewerFlow(ctx context.Context, in ReviewerFlowInput) (models.ReviewResult, error) {
	return r.review.Run(ctx, in)
}

func (r *Runtime) definePlannerFlow() *core.Flow[PlannerFlowInput, models.PlanDocument, struct{}] {
	return genkit.DefineFlow(r.G, "RepoNavigator_PlannerFlow",
		func(ctx context.Context, in PlannerFlowInput) (models.PlanDocument, error) {
			raw, err := json.MarshalIndent(in.Summary, "", "  ")
			if err != nil {
				return models.PlanDocument{}, err
			}
			docPtr, _, err := genkit.GenerateData[models.PlanDocument](ctx, r.G,
				ai.WithSystem(`You are the Planner Agent for RepoNavigator.

Output structured JSON ONLY (schema: tasks array). Each task states WHAT engineering work remains.
Do NOT include implementation hints, filenames, shell commands, or code.
Keep tasks sequential and mutually clear.`),
				ai.WithPrompt(fmt.Sprintf(`Repository summary JSON:
%s

Return a compact plan describing tasks to evolve this repository responsibly.`, string(raw))),
				ai.WithModelName(r.Model),
			)
			if err != nil {
				return models.PlanDocument{}, err
			}
			if docPtr == nil {
				return models.PlanDocument{}, fmt.Errorf("planner returned empty structured output")
			}
			return *docPtr, nil
		},
	)
}

func (r *Runtime) defineCoderFlow() *core.Flow[models.CoderSessionInput, models.CoderResult, struct{}] {
	return genkit.DefineFlow(r.G, "RepoNavigator_Coder_ReActFlow",
		func(ctx context.Context, in models.CoderSessionInput) (models.CoderResult, error) {
			steps := in.MaxReActSteps
			if steps <= 0 {
				steps = 12
			}
			summaryJSON, _ := json.MarshalIndent(in.RepoSummary, "", "  ")
			feedbackBlock := "(none)"
			if len(in.Feedback) > 0 {
				feedbackBlock = strings.Join(in.Feedback, "\n- ")
			}

			system := strings.TrimSpace(`
You are the Coder Agent. Follow deterministic ReAct control:
Thought → Tool Action → Observation, repeating ONLY via supplied tools.

Rules:
1) NEVER invent unread file contents — always call read_file before citing code.
2) Use list_files before broad exploration when needed.
3) run_tests only after substantive edits; prefer small iterations.
4) apply_patch submits ONE unified git diff spanning all intended edits.
5) ask_human ONLY when ambiguity blocks safe progress.

When satisfied, respond with plaintext containing the markers exactly:
<<<FINAL_DIFF_START>>>
<unified diff>
<<<FINAL_DIFF_END>>>


If you reach limits without certainty, omit final markers but leave an explicit note.`)

			user := fmt.Sprintf(`TASK:
ID: %s
Title: %s
Detail: %s

Repository summary JSON:
%s

Reviewer/tooling feedback so far:
- %s

Last diff snippet (possibly empty): %s
`, in.Task.ID, in.Task.Title, in.Task.Description, string(summaryJSON), feedbackBlock, truncate(in.LastDiff, 800))

			resp, err := genkit.Generate(ctx, r.G,
				ai.WithModelName(r.Model),
				ai.WithSystem(system),
				ai.WithPrompt(user),
				ai.WithTools(r.coderCaps...),
				ai.WithMaxTurns(steps),
			)
			if err != nil {
				return models.CoderResult{
					UnifiedDiff: "",
					Terminated:  "error",
					GeneratedAt: time.Now(),
				}, err
			}
			txt := resp.Text()

			cr := models.CoderResult{
				UnifiedDiff:   extractFinalDiff(txt),
				TranscriptLog: truncate(txt, 32768),
				Terminated:    "final_patch",
				GeneratedAt:   time.Now(),
			}
			if strings.TrimSpace(cr.UnifiedDiff) == "" {
				cr.Terminated = "max_iterations"
			}

			cr.ModelTrace = []string{fmt.Sprintf("(finish_reason=%s)", resp.FinishReason)}

			var turns []models.ReActTurn
			msgs := resp.History()
			for _, m := range msgs {
				if m == nil {
					continue
				}
				snippet := truncate(strings.TrimSpace(m.Text()), 800)
				if snippet == "" {
					continue
				}
				turns = append(turns, models.ReActTurn{
					Thought:     fmt.Sprintf("[%s] %s", string(m.Role), snippet),
					Observation: "",
					At:          time.Now().UnixMilli(),
				})
			}
			cr.Turns = turns
			return cr, nil
		},
	)
}

func (r *Runtime) defineReviewerFlow() *core.Flow[ReviewerFlowInput, models.ReviewResult, struct{}] {
	return genkit.DefineFlow(r.G, "RepoNavigator_ReviewerFlow",
		func(ctx context.Context, in ReviewerFlowInput) (models.ReviewResult, error) {
			revPtr, _, err := genkit.GenerateData[models.ReviewResult](ctx, r.G,
				ai.WithModelName(r.Model),
				ai.WithSystem(`You independently review RepoNavigator coder output.
Use JSON schema semantics: approved flag plus concise actionable feedback bullets.
Reject if patch seems unsafe without tests reasoning or materially conflicts with sandbox results.`),
				ai.WithPrompt(fmt.Sprintf(`Sandbox exit=%d stdout/stderr excerpt:
%s

Proposed unified diff excerpt:
%s
`, in.TestExitCode, truncate(in.TestStdout, 4000), truncate(in.UnifiedDiff, 4000))),
			)
			if err != nil {
				return models.ReviewResult{}, err
			}
			if revPtr == nil {
				return models.ReviewResult{}, fmt.Errorf("reviewer returned empty structured output")
			}
			return *revPtr, nil
		},
	)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "\n...[truncated]..."
}

func extractFinalDiff(text string) string {
	const startMarker = "<<<FINAL_DIFF_START>>>"
	const endMarker = "<<<FINAL_DIFF_END>>>"
	i := strings.Index(text, startMarker)
	j := strings.Index(text, endMarker)
	if i == -1 || j == -1 || j <= i {
		return ""
	}
	return strings.TrimSpace(text[i+len(startMarker) : j])
}
