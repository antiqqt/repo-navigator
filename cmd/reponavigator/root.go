package main

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/spf13/cobra"

	cfgpkg "github.com/antiqqt/reponavigator/internal/config"
)

var (
	verboseFlag       bool
	autoApproveFlag   bool
	maxIterationsFlag int
	hitlListenFlag    string

	cfgLoader = cfgpkg.NewLoader()
	logger    = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
)

var rootCmd = &cobra.Command{
	Use:   "reponavigator",
	Short: "RepoNavigator — local Genkit-driven multi-agent SDLC pilot",
	Long: `RepoNavigator analyses a repository, plans structured tasks, executes a ReAct coder
with sandboxed tests, reviews results, and gates changes behind human approval.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if err := cfgLoader.Load(); err != nil {
			return err
		}

		if verboseFlag {
			logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
		}
		return nil
	},
}

func Execute() {
	rootCmd.PersistentFlags().BoolVar(&verboseFlag, "verbose", false, "Enable debug logging")
	rootCmd.PersistentFlags().BoolVar(&autoApproveFlag, "auto-approve", false, "Skip interactive patch approval (dangerous)")
	rootCmd.PersistentFlags().IntVar(&maxIterationsFlag, "max-iterations", 0, "Repair/coder outer-loop cap (0 uses config default)")
	rootCmd.PersistentFlags().StringVar(&hitlListenFlag, "hitl-listen", "", "Optional HTTP listener addr for HITL decisions (e.g. :8099)")

	rootCmd.AddCommand(analyzeCmd())
	rootCmd.AddCommand(planCmd())
	rootCmd.AddCommand(runCmd())
	rootCmd.AddCommand(testCmd())
	rootCmd.AddCommand(applyCmd())

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func mergedResolved() cfgpkg.Resolved {
	r := cfgLoader.Resolved()
	r.AutoApprove = r.AutoApprove || autoApproveFlag
	r.VerboseLogging = r.VerboseLogging || verboseFlag
	if maxIterationsFlag > 0 {
		r.MaxIterations = maxIterationsFlag
	}
	if strings.TrimSpace(hitlListenFlag) != "" {
		r.HITListenAddr = hitlListenFlag
	}
	return r
}
