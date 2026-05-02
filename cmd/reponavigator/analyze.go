package main

import (
	"encoding/json"
	"os"

	"github.com/spf13/cobra"

	"github.com/antiqqt/reponavigator/internal/analyzer"
	cfgpkg "github.com/antiqqt/reponavigator/internal/config"
)

func analyzeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "analyze [path]",
		Short: "Emit repository summary JSON (analyzer only, no LLM)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo := "."
			if len(args) == 1 {
				repo = args[0]
			}
			root, err := cfgpkg.AbsRepoPath(repo)
			if err != nil {
				return err
			}
			summary := analyzer.Summarize(root)
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(summary)
		},
	}
}
