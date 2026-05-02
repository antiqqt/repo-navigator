package orchestrator

import (
	"context"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/antiqqt/reponavigator/internal/agents"
	"github.com/antiqqt/reponavigator/internal/analyzer"
	"github.com/antiqqt/reponavigator/internal/config"
	"github.com/antiqqt/reponavigator/internal/execbundle"
	"github.com/antiqqt/reponavigator/internal/human"
	"github.com/antiqqt/reponavigator/internal/llm"
	"github.com/antiqqt/reponavigator/internal/models"
	"github.com/antiqqt/reponavigator/internal/tools"
)

// Harness wires deterministic orchestration primitives for CLI entrypoints.
type Harness struct {
	RepoAbs string
	Runtime *llm.Runtime
	Gateway *human.ClipGateway
	Log     *slog.Logger

	Agents struct {
		Planner  agents.PlannerAgent
		Coder    agents.CoderAgent
		Reviewer agents.ReviewerAgent
	}

	Resolved config.Resolved
}

func NewHarness(ctx context.Context, repo string, gw *human.ClipGateway, r config.Resolved, log *slog.Logger) (*Harness, error) {
	root, err := config.AbsRepoPath(repo)
	if err != nil {
		return nil, err
	}

	reg := tools.NewRegistry()

	staging := filepath.Join(root, ".reponavigator")
	if err := reg.Register(tools.NewReadFile(root)); err != nil {
		return nil, err
	}
	if err := reg.Register(tools.NewListFiles(root, 500)); err != nil {
		return nil, err
	}
	if err := reg.Register(tools.NewApplyPatch(staging)); err != nil {
		return nil, err
	}

	var sandbox tools.SandboxMode
	switch r.SandboxMode {
	case string(tools.NoopExec):
		sandbox = tools.NoopExec
	case string(tools.Docker):
		sandbox = tools.Docker
	default:
		sandbox = tools.Subprocess
	}
	if err := reg.Register(tools.NewRunTests(root, sandbox, r.SandboxDockerImage)); err != nil {
		return nil, err
	}

	if gw == nil {
		gw = human.NewClipGateway()
	}
	if err := reg.Register(tools.NewAskHuman(gw)); err != nil {
		return nil, err
	}

	llmRt, err := llm.NewRuntime(ctx, r.Model, reg)
	if err != nil {
		return nil, err
	}

	h := &Harness{
		RepoAbs:  root,
		Runtime:  llmRt,
		Gateway:  gw,
		Log:      log,
		Resolved: r,
	}
	h.Agents.Planner = agents.PlannerAgent{Runtime: llmRt}
	h.Agents.Coder = agents.CoderAgent{Runtime: llmRt}
	h.Agents.Reviewer = agents.ReviewerAgent{Runtime: llmRt}
	return h, nil
}

func (h *Harness) Analyze() models.RepoSummary {
	LogTransition(h.Log, h.RepoAbs, PhaseAnalyzing)
	return analyzer.Summarize(h.RepoAbs)
}

func (h *Harness) PlanOnly(ctx context.Context, summary models.RepoSummary) (models.PlanDocument, error) {
	LogTransition(h.Log, h.RepoAbs, PhasePlanning)
	return h.Agents.Planner.Plan(ctx, summary)
}

// Run stitches analyzer → planner → per-task coder, sandbox verification, reviewer, repair, and mandatory HITL.
func (h *Harness) Run(ctx context.Context) error {
	summary := h.Analyze()
	LogTransition(h.Log, h.RepoAbs, PhasePlanning)

	plan, err := h.Agents.Planner.Plan(ctx, summary)
	if err != nil {
		h.Log.Error("planner.flow_failed", slog.Any("error", err))
		return err
	}
	h.Log.Info("plan.ready", slog.Int("tasks", len(plan.Tasks)))

	maxRepair := h.Resolved.MaxIterations
	if maxRepair <= 0 {
		maxRepair = 5
	}

taskLoop:
	for ti, task := range plan.Tasks {
		LogTransition(h.Log, h.RepoAbs, PhaseCoding,
			slog.Int("task_index", ti),
			slog.String("task_id", task.ID),
			slog.String("title", task.Title),
		)

		feedback := []string{}
		seen := map[string]struct{}{}

		diff := ""

		skipCoderNext := false
	repairLoop:
		for repair := 0; repair < maxRepair; repair++ {
			if repair > 0 {
				LogTransition(h.Log, h.RepoAbs, PhaseRepairing,
					slog.Int("attempt", repair),
					slog.String("task_id", task.ID))
			}

			if !skipCoderNext {
				cr, coderErr := h.Agents.Coder.Code(ctx, models.CoderSessionInput{
					RepoSummary:   summary,
					Task:          task,
					Feedback:      feedback,
					LastDiff:      diff,
					MaxReActSteps: h.Resolved.MaxReActStepsPerRound,
					ModelName:     h.Runtime.Model,
				})
				if coderErr != nil {
					h.Log.Error("coder.flow_failed",
						slog.Int("repair", repair),
						slog.String("task_id", task.ID),
						slog.Any("error", coderErr))
					feedback = AppendDedupe(feedback, seen, "Coder flow error: "+coderErr.Error())
					continue repairLoop
				}

				nextDiff := cr.UnifiedDiff
				if strings.TrimSpace(nextDiff) == "" {
					feedback = AppendDedupe(feedback, seen,
						"Missing <<<FINAL_DIFF_START>>> sentinel block with unified diff.")
					continue repairLoop
				}
				diff = nextDiff
			} else {
				skipCoderNext = false
			}

			LogTransition(h.Log, h.RepoAbs, PhaseSandbox)
			report, sbErr := execbundle.RunGoTests(h.RepoAbs, h.Resolved.SandboxMode, h.Resolved.SandboxDockerImage)
			if sbErr != nil || report == nil {
				reason := "sandbox_runner_error"
				if sbErr != nil {
					reason = sbErr.Error()
				}
				feedback = AppendDedupe(feedback, seen,
					FormatSandboxHint(-1, reason, Fingerprint(reason)))
				continue repairLoop
			}
			testsOK := report.Succeeded || report.ExitCode == 0
			sbStdout := truncateForOrchestrator(report.Stdout + report.Stderr)

			sig := Fingerprint(strconv.Itoa(report.ExitCode), sbStdout)

			LogTransition(h.Log, h.RepoAbs, PhaseReviewing)

			review, revErr := h.Agents.Reviewer.Evaluate(ctx, llm.ReviewerFlowInput{
				UnifiedDiff:  diff,
				TestStdout:   sbStdout,
				TestExitCode: report.ExitCode,
			})
			if revErr != nil {
				h.Log.Error("reviewer.flow_failed",
					slog.Int("repair", repair),
					slog.String("task_id", task.ID),
					slog.Any("error", revErr))
				break repairLoop
			}

			if !testsOK || !review.Approved {
				feedback = AppendDedupe(feedback, seen, FormatSandboxHint(report.ExitCode, sbStdout, sig))
				for _, f := range review.Feedback {
					feedback = AppendDedupe(feedback, seen, f)
				}
				continue repairLoop
			}

			LogTransition(h.Log, h.RepoAbs, PhaseHumanGate)
			hResp, hitlErr := h.Gateway.ReviewPatch(ctx, diff, 40, h.Resolved.AutoApprove)
			if hitlErr != nil {
				h.Log.Error("human_review_failed",
					slog.String("task_id", task.ID),
					slog.Any("error", hitlErr))
				return hitlErr
			}

			switch hResp.Decision {
			case models.HumanApprove:
				h.materializeApprovedPatch(diff, hResp)
				continue taskLoop
			case models.HumanReject:
				feedback = AppendDedupe(feedback, seen, humanRejectMessage(hResp))
				continue repairLoop
			case models.HumanEdit:
				if strings.TrimSpace(hResp.EditedPatch) == "" {
					feedback = AppendDedupe(feedback, seen, "Edited patch missing content; reuse previous diff boundaries.")
					continue repairLoop
				}
				diff = hResp.EditedPatch
				skipCoderNext = true
				feedback = AppendDedupe(feedback, seen, "Human revised patch manually; rerun validation.")
				continue repairLoop
			default:
				feedback = AppendDedupe(feedback, seen, "Unrecognized human response; restarting repair guidance.")
				continue repairLoop
			}
		}

		h.Log.Warn("task.repair_budget_exceeded",
			slog.String("task_id", task.ID))
	}

	return nil
}

func humanRejectMessage(resp models.HumanPatchResponse) string {
	if strings.TrimSpace(resp.Note) != "" {
		return "human reject: " + resp.Note
	}
	return "human rejected patch proposal"
}

func truncateForOrchestrator(s string) string {
	const cap = 4000
	if len(s) <= cap {
		return s
	}
	return s[:cap] + "\n...[truncated]...\n"
}

func (h *Harness) materializeApprovedPatch(baseDiff string, resp models.HumanPatchResponse) {
	LogTransition(h.Log, h.RepoAbs, PhaseApply)
	patch := strings.TrimSpace(resp.EditedPatch)
	if patch == "" {
		patch = baseDiff
	}

	dir := filepath.Join(h.RepoAbs, ".reponavigator")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		h.Log.Error("apply.mkdir_failed", slog.Any("error", err))
		return
	}
	ap := filepath.Join(dir, "approved.patch")
	if err := os.WriteFile(ap, []byte(patch), 0o600); err != nil {
		h.Log.Error("apply.write_failed", slog.String("path", ap), slog.Any("error", err))
		return
	}

	out, err := exec.Command("git", "-C", h.RepoAbs, "apply", "--check", ap).CombinedOutput()
	if err != nil {
		h.Log.Warn("git.apply_precheck_failed", slog.Any("error", err), slog.String("output", string(out)))
	}

	h.Log.Info("git.apply_precheck_ok", slog.String("path", ap))
}
