package cmd

import (
	"github.com/spf13/cobra"
)

var (
	rebuildProfile string
	rebuildNoCache bool
)

var rebuildCmd = &cobra.Command{
	Use:   "rebuild",
	Short: "Rebuild profile images (defaults to all profiles)",
	Long: `Rebuilds profile images, bypassing any cached image. With no flags,
every available profile is rebuilt (equivalent to 'build --all --rebuild').
Use --profile to rebuild a single profile instead.

For profiles whose manifest declares a registry image, 'rebuild' re-pulls
that image so the locally-used image actually picks up upstream updates
(including new Claude CLI versions baked into the image).

A non-zero exit code is returned if any profile failed to build.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		buildRebuild = true
		buildNoCache = rebuildNoCache
		if rebuildProfile != "" {
			if err := validateProfileName(rebuildProfile); err != nil {
				return err
			}
			buildProfile = rebuildProfile
			buildAll = false
		} else {
			buildAll = true
			buildProfile = ""
		}
		return doBuild()
	},
}

func init() {
	rebuildCmd.Flags().StringVar(&rebuildProfile, "profile", "", "rebuild only the named profile instead of all")
	rebuildCmd.Flags().BoolVar(&rebuildNoCache, "no-cache", false, "pass --no-cache to docker build (implies --rebuild)")
	_ = rebuildCmd.RegisterFlagCompletionFunc("profile", profileNameCompletion)
	rootCmd.AddCommand(rebuildCmd)
}
