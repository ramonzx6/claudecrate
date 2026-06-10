package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ramonoliveiraxyz/claudecrate/crate"
)

func printResolution(p *crate.Profile, r crate.Resolution) {
	detail := string(r.Reason)
	if r.Detail != "" {
		detail = fmt.Sprintf("%s (%s)", detail, r.Detail)
	}
	fmt.Fprintf(os.Stderr, "claudecrate: profile %s [%s] (%s)\n", p.Name, p.Source, detail)
}

func shellQuote(argv []string) string {
	var sb strings.Builder
	for i, a := range argv {
		if i > 0 {
			sb.WriteByte(' ')
		}
		if needsQuote(a) {
			sb.WriteByte('\'')
			sb.WriteString(strings.ReplaceAll(a, "'", `'\''`))
			sb.WriteByte('\'')
		} else {
			sb.WriteString(a)
		}
	}
	return sb.String()
}

func needsQuote(s string) bool {
	if s == "" {
		return true
	}
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			continue
		}
		switch r {
		case '_', '-', '.', '/', ':', '=', '@', ',', '+':
			continue
		}
		return true
	}
	return false
}

// requireArgs builds a positional-args validator that names each missing
// or unexpected argument, rather than cobra's bare "accepts N arg(s)".
func requireArgs(names ...string) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) < len(names) {
			missing := names[len(args):]
			return fmt.Errorf("missing %s argument; usage: %s", strings.Join(missing, ", "), cmd.UseLine())
		}
		if len(args) > len(names) {
			return fmt.Errorf("unexpected extra argument(s) %v; usage: %s", args[len(names):], cmd.UseLine())
		}
		return nil
	}
}

func validateProfileName(name string) error {
	if name == "" {
		return fmt.Errorf("profile name must not be empty")
	}
	for _, r := range name {
		ok := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_'
		if !ok {
			return fmt.Errorf("invalid profile name %q: only [A-Za-z0-9_-] allowed", name)
		}
	}
	return nil
}

func profileNameCompletion(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	ctx, err := crate.LoadAppContext()
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}
	profs, err := crate.ListProfiles(ctx.Paths.UserProfilesDir)
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}
	names := make([]string, 0, len(profs))
	for _, p := range profs {
		if strings.HasPrefix(p.Name, toComplete) {
			names = append(names, p.Name)
		}
	}
	return names, cobra.ShellCompDirectiveNoFileComp
}
