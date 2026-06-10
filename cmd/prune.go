package cmd

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/ramonoliveiraxyz/claudecrate/crate"
)

var (
	pruneKeep   string
	pruneDryRun bool
)

var pruneCmd = &cobra.Command{
	Use:   "prune",
	Short: "Remove claudecrate-managed Docker images",
	RunE: func(cmd *cobra.Command, args []string) error {
		return doPrune()
	},
}

func init() {
	pruneCmd.Flags().StringVar(&pruneKeep, "keep", "", "keep images newer than this duration (e.g. 7d, 2w, 1m)")
	pruneCmd.Flags().BoolVar(&pruneDryRun, "dry-run", false, "list images that would be removed without removing them")
	rootCmd.AddCommand(pruneCmd)
}

func doPrune() error {
	keep, err := crate.ParseKeepDuration(pruneKeep)
	if err != nil {
		return err
	}
	imgs, err := crate.ListManagedImages()
	if err != nil {
		return err
	}

	cutoff := time.Now().Add(-keep)
	var targets []crate.ManagedImage
	for _, img := range imgs {
		if keep > 0 && img.Created.After(cutoff) {
			continue
		}
		targets = append(targets, img)
	}

	if len(targets) == 0 {
		fmt.Fprintln(cmdStdout(), "no claudecrate-managed images to remove.")
		return nil
	}

	if pruneDryRun {
		fmt.Fprintln(cmdStdout(), "would remove:")
		for _, t := range targets {
			fmt.Fprintf(cmdStdout(), "  %s  %s:%s  (%s)\n", t.ID, t.Repository, t.Tag, crate.HumanSize(t.SizeBytes))
		}
		return nil
	}

	var removed, skipped int
	var reclaimed int64
	for _, t := range targets {
		ref := fmt.Sprintf("%s:%s", t.Repository, t.Tag)
		if t.Repository == "" || t.Tag == "<none>" {
			ref = t.ID
		}
		inUse, err := crate.RemoveImage(t.ID)
		if err != nil {
			fmt.Fprintf(cmdStderr(), "  skip %s: %v\n", ref, err)
			skipped++
			continue
		}
		if inUse {
			fmt.Fprintf(cmdStdout(), "  skip %s: in use by a container\n", ref)
			skipped++
			continue
		}
		fmt.Fprintf(cmdStdout(), "  removed %s (%s)\n", ref, crate.HumanSize(t.SizeBytes))
		removed++
		reclaimed += t.SizeBytes
	}

	fmt.Fprintf(cmdStdout(), "\ndone: removed %d, skipped %d, reclaimed %s\n", removed, skipped, crate.HumanSize(reclaimed))
	return nil
}
