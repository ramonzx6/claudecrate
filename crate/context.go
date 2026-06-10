package crate

import (
	"fmt"
	"os"
	"path/filepath"
)

type AppContext struct {
	Paths             *Paths
	Global            *GlobalConfig
	Project           *ProjectConfig
	ProjectConfigPath string
	Merged            *MergedConfig
	Workdir           string
}

func LoadAppContext() (*AppContext, error) {
	p, err := ResolvePaths()
	if err != nil {
		return nil, err
	}
	if err := p.EnsureDirs(); err != nil {
		return nil, err
	}

	g, err := LoadGlobalConfig(p.GlobalConfig)
	if err != nil {
		return nil, err
	}

	wd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	projectPath, err := FindProjectConfig(wd)
	if err != nil {
		return nil, err
	}
	proj, err := LoadProjectConfig(projectPath)
	if err != nil {
		return nil, err
	}

	return &AppContext{
		Paths:             p,
		Global:            g,
		Project:           proj,
		ProjectConfigPath: projectPath,
		Merged:            MergeConfig(g, proj),
		Workdir:           wd,
	}, nil
}

func (a *AppContext) ResolveCurrentProfile(flagProfile string) (*Profile, Resolution, error) {
	projectProfile := ""
	if a.Project != nil {
		projectProfile = a.Project.Profile
	}
	exists := func(name string) bool {
		_, err := FindProfile(name, a.Paths.UserProfilesDir)
		return err == nil
	}
	res := ResolveProfile(flagProfile, projectProfile, a.Merged.DefaultProfile, a.Workdir, a.Merged.AutoDetect, exists)
	prof, err := FindProfile(res.Name, a.Paths.UserProfilesDir)
	if err != nil {
		return nil, res, err
	}
	return prof, res, nil
}

func (a *AppContext) EffectiveClaudeArgs(flagArgs []string) []string {
	if flagArgs != nil {
		return append([]string(nil), flagArgs...)
	}
	if a.Merged.ClaudeArgs != nil {
		return append([]string(nil), a.Merged.ClaudeArgs...)
	}
	return []string{"--dangerously-skip-permissions"}
}

func (a *AppContext) AbsWorkdir() (string, error) {
	abs, err := filepath.Abs(a.Workdir)
	if err != nil {
		return "", fmt.Errorf("resolve workdir: %w", err)
	}
	return abs, nil
}
