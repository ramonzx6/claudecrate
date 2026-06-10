package cmd

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
)

// versionString is overridden at build time via -ldflags by GoReleaser.
// Keep it a var (not a const) so -X can set it.
var versionString = "0.1.0"

var (
	outWriter io.Writer = os.Stdout
	errWriter io.Writer = os.Stderr
)

func cmdStdout() io.Writer { return outWriter }
func cmdStderr() io.Writer { return errWriter }

var rootCmd = &cobra.Command{
	Use:   "claudecrate",
	Short: "Run Claude Code in disposable Docker containers",
	Long: `claudecrate starts Claude Code sessions inside disposable Docker containers
using named, reusable profiles (bundled or user-defined).

Run with no command to see usage; see ` + "`claudecrate help <command>`" + ` for details.`,
	SilenceUsage:  true,
	SilenceErrors: true,
	Version:       versionString,
	RunE: func(cmd *cobra.Command, args []string) error {
		_ = cmd.Usage()
		os.Exit(1)
		return nil
	},
}

func Execute() {
	rootCmd.SetErr(os.Stderr)
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %s\n", err)
		os.Exit(1)
	}
}
