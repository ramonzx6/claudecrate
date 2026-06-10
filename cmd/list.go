package cmd

import (
	"fmt"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/ramonoliveiraxyz/claudecrate/crate"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List available profiles",
	RunE: func(cmd *cobra.Command, args []string) error {
		return doList()
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}

func doList() error {
	ctx, err := crate.LoadAppContext()
	if err != nil {
		return err
	}
	profs, err := crate.ListProfiles(ctx.Paths.UserProfilesDir)
	if err != nil {
		return err
	}

	w := tabwriter.NewWriter(cmdStdout(), 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tSOURCE\tMODE\tDESCRIPTION")
	for _, p := range profs {
		mode := "single"
		if p.Manifest.IsMultiContainer() {
			mode = "multi-container"
		}
		desc := ""
		if p.Manifest != nil {
			desc = strings.TrimSpace(p.Manifest.Description)
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", p.Name, p.Source, mode, desc)
	}
	_ = w.Flush()
	fmt.Fprintln(cmdStdout())
	fmt.Fprintf(cmdStdout(), "user profiles dir: %s\n", ctx.Paths.UserProfilesDir)
	fmt.Fprintf(cmdStdout(), "global config:     %s\n", ctx.Paths.GlobalConfig)
	return nil
}
