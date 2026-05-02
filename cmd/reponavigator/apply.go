package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/spf13/cobra"

	cfgpkg "github.com/antiqqt/reponavigator/internal/config"
)

func applyCmd() *cobra.Command {
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "apply [path]",
		Short: "Materialize last approved patch with git apply (expects .reponavigator/approved.patch)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			repo := "."
			if len(args) == 1 {
				repo = args[0]
			}
			root, err := cfgpkg.AbsRepoPath(repo)
			if err != nil {
				return err
			}
			patch := filepath.Join(root, ".reponavigator", "approved.patch")
			if _, err := os.Stat(patch); err != nil {
				return fmt.Errorf("missing approved patch at %s (run `reponavigator run` first)", patch)
			}
			gitArgs := []string{"-C", root, "apply"}
			if dryRun {
				gitArgs = append(gitArgs, "--check")
			}
			gitArgs = append(gitArgs, patch)
			c := exec.Command("git", gitArgs...)
			c.Stdout = os.Stdout
			c.Stderr = os.Stderr
			if err := c.Run(); err != nil {
				return err
			}
			if dryRun {
				logger.Info("git.apply.dry_run_ok", "path", patch)
			} else {
				logger.Info("git.apply.completed", "path", patch)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&dryRun, "check", false, "Run `git apply --check` only")
	return cmd
}
