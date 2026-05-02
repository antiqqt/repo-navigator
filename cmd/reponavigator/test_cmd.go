package main

import (
	"encoding/json"
	"os"

	"github.com/spf13/cobra"

	cfgpkg "github.com/antiqqt/reponavigator/internal/config"
	"github.com/antiqqt/reponavigator/internal/execbundle"
)

func testCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "test [path]",
		Short: "Run sandboxed `go test ./...` wrapper and print SandboxReport JSON",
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
			r := mergedResolved()
			rep, err := execbundle.RunGoTests(root, r.SandboxMode, r.SandboxDockerImage)
			if err != nil {
				return err
			}
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(rep)
		},
	}
}
