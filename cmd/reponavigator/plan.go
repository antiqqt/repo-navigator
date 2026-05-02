package main

import (
	"context"
	"encoding/json"
	"os"

	"github.com/spf13/cobra"

	"github.com/antiqqt/reponavigator/internal/analyzer"
	cfgpkg "github.com/antiqqt/reponavigator/internal/config"
	"github.com/antiqqt/reponavigator/internal/human"
	"github.com/antiqqt/reponavigator/internal/orchestrator"
)

func planCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "plan [path]",
		Short: "Run analyzer + planner Genkit flow (structured tasks JSON)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo := "."
			if len(args) == 1 {
				repo = args[0]
			}

			ctx := context.Background()
			root, err := cfgpkg.AbsRepoPath(repo)
			if err != nil {
				return err
			}

			summary := analyzer.Summarize(root)
			h, err := orchestrator.NewHarness(ctx, root, human.NewClipGateway(), mergedResolved(), logger)
			if err != nil {
				return err
			}

			plan, err := h.PlanOnly(ctx, summary)
			if err != nil {
				return err
			}
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")

			return enc.Encode(plan)
		},
	}
}
