package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/ramonoliveiraxyz/claudecrate/crate"
)

var initCmd = &cobra.Command{
	Use:   "init NAME",
	Short: "Scaffold a new user profile",
	Args:  requireArgs("NAME"),
	RunE: func(cmd *cobra.Command, args []string) error {
		return doInit(args[0])
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}

func doInit(name string) error {
	if err := validateProfileName(name); err != nil {
		return err
	}
	ctx, err := crate.LoadAppContext()
	if err != nil {
		return err
	}
	dir := filepath.Join(ctx.Paths.UserProfilesDir, name)
	if _, err := os.Stat(dir); err == nil {
		return fmt.Errorf("user profile %q already exists at %s", name, dir)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	base, err := crate.FindProfile("base", ctx.Paths.UserProfilesDir)
	if err != nil {
		return fmt.Errorf("locate bundled base profile: %w", err)
	}
	data, err := base.ReadDockerfile()
	if err != nil {
		return err
	}
	dfPath := filepath.Join(dir, "Dockerfile")
	if err := os.WriteFile(dfPath, data, 0o644); err != nil {
		return err
	}
	fmt.Fprintf(cmdStdout(), "created %s\n", dfPath)
	fmt.Fprintf(cmdStdout(), "edit: claudecrate edit %s\n", name)
	fmt.Fprintf(cmdStdout(), "run:  claudecrate run --profile %s\n", name)
	return nil
}
