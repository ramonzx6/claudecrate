package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ramonoliveiraxyz/claudecrate/crate"
)

var editCmd = &cobra.Command{
	Use:   "edit NAME",
	Short: "Edit a profile's Dockerfile",
	Args:  requireArgs("NAME"),
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) > 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return profileNameCompletion(cmd, args, toComplete)
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		return doEdit(args[0])
	},
}

func init() {
	rootCmd.AddCommand(editCmd)
}

func doEdit(name string) error {
	if err := validateProfileName(name); err != nil {
		return err
	}
	ctx, err := crate.LoadAppContext()
	if err != nil {
		return err
	}
	prof, err := crate.FindProfile(name, ctx.Paths.UserProfilesDir)
	if err != nil {
		return err
	}

	dfPath := ""
	switch prof.Source {
	case crate.SourceUser:
		dfPath = filepath.Join(prof.Dir, "Dockerfile")
	case crate.SourceBundled:
		userDir := filepath.Join(ctx.Paths.UserProfilesDir, name)
		if _, err := os.Stat(userDir); err == nil {
			return fmt.Errorf("user override %q already exists at %s", name, userDir)
		}
		if err := os.MkdirAll(userDir, 0o755); err != nil {
			return err
		}
		data, err := prof.ReadDockerfile()
		if err != nil {
			return err
		}
		dfPath = filepath.Join(userDir, "Dockerfile")
		if err := os.WriteFile(dfPath, data, 0o644); err != nil {
			return err
		}
		fmt.Fprintf(cmdStdout(), "note: created user override of bundled profile %q at %s\n", name, userDir)
	}

	return runEditor(resolveEditor(ctx.Merged.Editor), dfPath)
}

func resolveEditor(configured string) string {
	if configured != "" {
		return configured
	}
	if v := os.Getenv("VISUAL"); v != "" {
		return v
	}
	if v := os.Getenv("EDITOR"); v != "" {
		return v
	}
	if runtime.GOOS == "windows" {
		return "notepad"
	}
	return "vi"
}

// runEditor execs the editor directly (no shell). The editor string is
// whitespace-split so `code -w`, `nvim --noplugin`, etc. work cross-platform.
// Limitation: editor paths containing spaces (e.g. `C:\Program Files\foo.exe`)
// won't parse correctly — use a wrapper script or symlink without spaces.
func runEditor(editor, file string) error {
	parts := strings.Fields(editor)
	if len(parts) == 0 {
		return fmt.Errorf("editor not configured")
	}
	parts = append(parts, file)
	cmd := exec.Command(parts[0], parts[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("editor %q failed: %w", parts[0], err)
	}
	return nil
}
