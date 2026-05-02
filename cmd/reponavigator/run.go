package main

import (
	"context"
	"net/http"
	"time"

	"github.com/spf13/cobra"

	"github.com/antiqqt/reponavigator/internal/api"
	"github.com/antiqqt/reponavigator/internal/human"
	"github.com/antiqqt/reponavigator/internal/models"
	"github.com/antiqqt/reponavigator/internal/orchestrator"
)

func runCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "run [path]",
		Short: "Full orchestrator: analyze → plan → coder + sandbox + reviewer + HITL",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo := "."
			if len(args) == 1 {
				repo = args[0]
			}

			ctx := context.Background()
			r := mergedResolved()

			decisions := make(chan models.HumanPatchResponse, 8)
			gw := human.NewClipGateway()
			gw.HTTPDecisions = decisions

			var hitlSrv *http.Server
			if srv := api.StartHITL(r.HITListenAddr, decisions, logger); srv != nil {
				hitlSrv = srv
				defer func() {
					ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
					defer cancel()
					_ = hitlSrv.Shutdown(ctx)
				}()
			}

			h, err := orchestrator.NewHarness(ctx, repo, gw, r, logger)
			if err != nil {
				return err
			}
			return h.Run(ctx)
		},
	}
}
