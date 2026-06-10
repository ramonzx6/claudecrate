package cmd

import (
	"fmt"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/ramonoliveiraxyz/claudecrate/crate"
)

var (
	buildProfile string
	buildRebuild bool
	buildNoCache bool
	buildAll     bool
)

var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "Build a profile's image without starting a session",
	Long: `Builds the image for the resolved profile and prints the resulting
image tag on success. Profile resolution and --rebuild / --no-cache behave
exactly as for 'run'.

Use --all to build every available profile (bundled + user). Failures do
not abort the run; a per-profile OK/FAIL summary is printed and a non-zero
exit code is returned if any profile failed.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if buildProfile != "" {
			if err := validateProfileName(buildProfile); err != nil {
				return err
			}
		}
		return doBuild()
	},
}

func init() {
	buildCmd.Flags().StringVar(&buildProfile, "profile", "", "profile name (overrides resolution rules)")
	buildCmd.Flags().BoolVar(&buildRebuild, "rebuild", false, "rebuild even if a cached image exists")
	buildCmd.Flags().BoolVar(&buildNoCache, "no-cache", false, "pass --no-cache to docker build (implies --rebuild)")
	buildCmd.Flags().BoolVar(&buildAll, "all", false, "build every available profile (incompatible with --profile)")
	buildCmd.MarkFlagsMutuallyExclusive("profile", "all")
	_ = buildCmd.RegisterFlagCompletionFunc("profile", profileNameCompletion)
	rootCmd.AddCommand(buildCmd)
}

func doBuild() error {
	ctx, err := crate.LoadAppContext()
	if err != nil {
		return err
	}
	if buildAll {
		return doBuildAll(ctx)
	}
	prof, res, err := ctx.ResolveCurrentProfile(buildProfile)
	if err != nil {
		return err
	}
	printResolution(prof, res)
	tag, err := buildProfileImage(prof)
	if err != nil {
		return err
	}
	fmt.Fprintln(cmdStdout(), tag)
	return nil
}

func doBuildAll(ctx *crate.AppContext) error {
	profs, err := crate.ListProfiles(ctx.Paths.UserProfilesDir)
	if err != nil {
		return err
	}
	if len(profs) == 0 {
		return fmt.Errorf("no profiles found")
	}

	type result struct {
		name   string
		status string
		tag    string
		err    error
	}
	results := make([]result, 0, len(profs))
	failures := 0

	for _, p := range profs {
		fmt.Fprintf(cmdStderr(), "claudecrate: building %s [%s]\n", p.Name, p.Source)
		tag, err := buildProfileImage(p)
		if err != nil {
			failures++
			fmt.Fprintf(cmdStderr(), "claudecrate: %s FAILED: %v\n", p.Name, err)
			results = append(results, result{name: p.Name, status: "FAIL", err: err})
			continue
		}
		results = append(results, result{name: p.Name, status: "OK", tag: tag})
	}

	w := tabwriter.NewWriter(cmdStderr(), 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "PROFILE\tSTATUS\tTAG")
	for _, r := range results {
		fmt.Fprintf(w, "%s\t%s\t%s\n", r.name, r.status, r.tag)
	}
	_ = w.Flush()

	if failures > 0 {
		return fmt.Errorf("%d of %d profile(s) failed to build", failures, len(results))
	}
	return nil
}

// buildProfileImage resolves the image for a single profile. There are
// three cases:
//   - manifest.image is set: always `docker pull` it (so rebuild refreshes
//     against the registry rather than wastefully building a local hash
//     tag that `run` would then ignore).
//   - multi-container: build via `docker compose build`, which builds the
//     claude service from the profile's Dockerfile context. Other-service
//     registry images are not refreshed here.
//   - single-container: hash the Dockerfile and `docker build` it, reusing
//     the cached image when available unless --rebuild/--no-cache is set.
func buildProfileImage(prof *crate.Profile) (string, error) {
	if prof.Manifest != nil && prof.Manifest.Image != "" {
		if err := crate.PullImage(prof.Manifest.Image); err != nil {
			return "", err
		}
		return prof.Manifest.Image, nil
	}

	if prof.Manifest.IsMultiContainer() {
		return composeBuildProfile(prof)
	}

	tag, err := prof.HashTag()
	if err != nil {
		return "", err
	}

	rebuild := buildRebuild || buildNoCache
	if !rebuild {
		ex, err := crate.ImageExists(tag)
		if err != nil {
			return "", err
		}
		if ex {
			return tag, nil
		}
	}

	ctxDir, cleanup, err := prof.MaterializeContext()
	if err != nil {
		return "", err
	}
	defer cleanup()
	if err := crate.Build(crate.BuildArgs{
		ContextDir: ctxDir,
		Tag:        tag,
		Profile:    prof.Name,
		NoCache:    buildNoCache,
	}); err != nil {
		return "", err
	}
	return tag, nil
}

func composeBuildProfile(prof *crate.Profile) (string, error) {
	ctxDir, cleanup, err := prof.MaterializeContext()
	if err != nil {
		return "", err
	}
	defer cleanup()

	// Runtime-only fields (Workspace/ClaudeConfig/Workdir) are not consulted
	// during `docker compose build`; pass the context dir as a placeholder
	// so the emitted YAML stays well-formed.
	composeYAML, err := crate.GenerateCompose(crate.ComposeArgs{
		ProfileName:      prof.Name,
		BuildContext:     ctxDir,
		WorkspaceDir:     ctxDir,
		ContainerWorkdir: crate.DefaultContainerWorkdir,
		ClaudeConfigDir:  ctxDir,
		Manifest:         prof.Manifest,
	})
	if err != nil {
		return "", err
	}

	composeFile, cleanupCompose, err := crate.WriteEphemeralCompose(prof.Name, composeYAML)
	if err != nil {
		return "", err
	}
	defer cleanupCompose()

	if err := crate.ComposeBuild(composeFile, buildNoCache); err != nil {
		return "", err
	}
	return "(multi-container)", nil
}
