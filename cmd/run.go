package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/ramonoliveiraxyz/claudecrate/crate"
)

var (
	runProfile string
	runRebuild bool
	runNoCache bool
	runDryRun  bool
)

var runCmd = &cobra.Command{
	Use:   "run [-- CLAUDE_ARGS...]",
	Short: "Start an interactive Claude Code session in a container",
	Long: `Builds the profile image if needed, then runs an interactive Claude Code
session in a disposable container. Everything after a literal '--' is
passed verbatim to 'claude' inside the container.`,
	DisableFlagsInUseLine: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		return doRun(claudeArgsFromCmd(cmd, args))
	},
}

func init() {
	runCmd.Flags().StringVar(&runProfile, "profile", "", "profile name (overrides resolution rules)")
	runCmd.Flags().BoolVar(&runRebuild, "rebuild", false, "rebuild the image even if a cached one exists")
	runCmd.Flags().BoolVar(&runNoCache, "no-cache", false, "pass --no-cache to docker build (implies --rebuild)")
	runCmd.Flags().BoolVar(&runDryRun, "dry-run", false, "print docker command(s) that would run, then exit")
	_ = runCmd.RegisterFlagCompletionFunc("profile", profileNameCompletion)
	rootCmd.AddCommand(runCmd)
}

func claudeArgsFromCmd(cmd *cobra.Command, args []string) []string {
	dash := cmd.ArgsLenAtDash()
	if dash < 0 {
		return nil
	}
	return args[dash:]
}

func doRun(claudeArgsFlag []string) error {
	ctx, err := crate.LoadAppContext()
	if err != nil {
		return err
	}
	prof, res, err := ctx.ResolveCurrentProfile(runProfile)
	if err != nil {
		return err
	}
	printResolution(prof, res)

	wd, err := ctx.AbsWorkdir()
	if err != nil {
		return err
	}
	r := runState{
		ctx:         ctx,
		prof:        prof,
		wd:          wd,
		containerWd: crate.ProjectContainerPath(wd),
		apiKey:      os.Getenv("ANTHROPIC_API_KEY") != "",
		claudeArgs:  ctx.EffectiveClaudeArgs(claudeArgsFlag),
		rebuild:     runRebuild || runNoCache,
	}

	if prof.Manifest.IsMultiContainer() {
		return runMulti(r)
	}
	return runSingle(r)
}

// runState bundles everything a single `run` invocation needs after
// resolution. Passed by value into runSingle/runMulti so signatures stay
// compact and changes to the bundle don't ripple through both functions.
type runState struct {
	ctx         *crate.AppContext
	prof        *crate.Profile
	wd          string
	containerWd string
	apiKey      bool
	claudeArgs  []string
	rebuild     bool
}

func runSingle(r runState) error {
	image, err := ensureImage(r.prof, r.rebuild, runNoCache, runDryRun)
	if err != nil {
		return err
	}

	env, mounts, ports := mergeRunSettings(r.ctx, r.prof)

	args := crate.RunCommand(crate.RunArgs{
		Image:            image,
		WorkspaceDir:     r.wd,
		ContainerWorkdir: r.containerWd,
		ClaudeConfigDir:  r.ctx.Paths.ClaudeConfigDir,
		Env:              env,
		Mounts:           mounts,
		Ports:            ports,
		ForwardAPIKey:    r.apiKey,
		ClaudeArgs:       r.claudeArgs,
	})

	if runDryRun {
		fmt.Fprintln(cmdStdout(), shellQuote(args))
		return nil
	}

	code, err := crate.RunInteractive(args)
	if err != nil {
		return err
	}
	if code != 0 {
		os.Exit(code)
	}
	return nil
}

func runMulti(r runState) error {
	useImage := ""
	if r.prof.Manifest != nil && r.prof.Manifest.Image != "" && !r.rebuild {
		useImage = r.prof.Manifest.Image
	}

	buildCtx := ""
	cleanupCtx := func() {}
	if useImage == "" {
		dir, cleanup, err := r.prof.MaterializeContext()
		if err != nil {
			return err
		}
		buildCtx = dir
		cleanupCtx = cleanup
	}
	defer cleanupCtx()

	env, mounts, ports := mergeRunSettings(r.ctx, r.prof)

	composeYAML, err := crate.GenerateCompose(crate.ComposeArgs{
		ProfileName:      r.prof.Name,
		BuildContext:     buildCtx,
		UseImage:         useImage,
		WorkspaceDir:     r.wd,
		ContainerWorkdir: r.containerWd,
		ClaudeConfigDir:  r.ctx.Paths.ClaudeConfigDir,
		Env:              env,
		Mounts:           mounts,
		Ports:            ports,
		Manifest:         r.prof.Manifest,
		ForwardAPIKey:    r.apiKey,
	})
	if err != nil {
		return err
	}

	if runDryRun {
		fmt.Fprintln(cmdStdout(), "# generated docker-compose.yaml:")
		fmt.Fprint(cmdStdout(), string(composeYAML))
		fmt.Fprintln(cmdStdout())
		fmt.Fprintln(cmdStdout(), shellQuote(crate.ComposeRunCommand("<compose-file>", r.claudeArgs)))
		return nil
	}

	composePath, composeCleanup, err := crate.WriteEphemeralCompose(r.prof.Name, composeYAML)
	if err != nil {
		return err
	}
	defer composeCleanup()

	if useImage != "" {
		if err := crate.PullImage(useImage); err != nil {
			return err
		}
	}

	code, err := crate.RunCompose(composePath, r.claudeArgs)
	if err != nil {
		return err
	}
	if code != 0 {
		os.Exit(code)
	}
	return nil
}

func mergeRunSettings(ctx *crate.AppContext, prof *crate.Profile) (env map[string]string, mounts []string, ports []string) {
	env = map[string]string{}
	for k, v := range ctx.Merged.Env {
		env[k] = v
	}
	mounts = append([]string(nil), ctx.Merged.Mounts...)
	if prof.Manifest != nil {
		for k, v := range prof.Manifest.Env {
			env[k] = v
		}
		mounts = append(mounts, prof.Manifest.Mounts...)
		ports = append(ports, prof.Manifest.Ports...)
	}
	return env, mounts, ports
}

func ensureImage(prof *crate.Profile, rebuild, noCache, dryRun bool) (string, error) {
	if prof.Manifest != nil && prof.Manifest.Image != "" && !rebuild {
		ref := prof.Manifest.Image
		if !dryRun {
			exists, err := crate.ImageExists(ref)
			if err != nil {
				return "", err
			}
			if !exists {
				if err := crate.PullImage(ref); err != nil {
					return "", err
				}
			}
		} else {
			fmt.Fprintf(os.Stderr, "# would: docker pull %s (if missing)\n", ref)
		}
		return ref, nil
	}

	tag, err := prof.HashTag()
	if err != nil {
		return "", err
	}

	if !dryRun {
		exists := false
		if !rebuild {
			ex, err := crate.ImageExists(tag)
			if err != nil {
				return "", err
			}
			exists = ex
		}
		if !exists {
			ctxDir, cleanup, err := prof.MaterializeContext()
			if err != nil {
				return "", err
			}
			defer cleanup()
			if err := crate.Build(crate.BuildArgs{
				ContextDir: ctxDir,
				Tag:        tag,
				Profile:    prof.Name,
				NoCache:    noCache,
			}); err != nil {
				return "", err
			}
		}
	} else {
		ctxLabel := fmt.Sprintf("<context for %s>", prof.Name)
		fmt.Fprintln(os.Stderr, shellQuote(crate.BuildCommand(crate.BuildArgs{
			ContextDir: ctxLabel,
			Tag:        tag,
			Profile:    prof.Name,
			NoCache:    noCache,
		})))
	}
	return tag, nil
}
