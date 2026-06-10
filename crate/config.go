package crate

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type GlobalConfig struct {
	DefaultProfile string    `yaml:"default_profile"`
	AutoDetect     *bool     `yaml:"auto_detect"` // pointer so absence ≠ false
	Editor         string    `yaml:"editor"`
	Env            StringMap `yaml:"env"`
	Mounts         []string  `yaml:"mounts"`
	ClaudeArgs     []string  `yaml:"claude_args"`
}

type ProjectConfig struct {
	Profile    string    `yaml:"profile"`
	Env        StringMap `yaml:"env"`
	Mounts     []string  `yaml:"mounts"`
	ClaudeArgs []string  `yaml:"claude_args"`
}

type MergedConfig struct {
	DefaultProfile string
	AutoDetect     bool
	Editor         string
	Env            map[string]string
	Mounts         []string
	ClaudeArgs     []string
}

func LoadGlobalConfig(path string) (*GlobalConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var c GlobalConfig
	if err := yaml.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &c, nil
}

func LoadProjectConfig(path string) (*ProjectConfig, error) {
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var c ProjectConfig
	if err := yaml.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &c, nil
}

// MergeConfig layers defaults → global → project. env merges by key;
// mounts concatenate; scalars replace.
func MergeConfig(global *GlobalConfig, project *ProjectConfig) *MergedConfig {
	out := &MergedConfig{
		AutoDetect: true,
		Env:        map[string]string{},
	}
	if global != nil {
		if global.DefaultProfile != "" {
			out.DefaultProfile = global.DefaultProfile
		}
		if global.AutoDetect != nil {
			out.AutoDetect = *global.AutoDetect
		}
		if global.Editor != "" {
			out.Editor = global.Editor
		}
		for k, v := range global.Env {
			out.Env[k] = v
		}
		out.Mounts = append(out.Mounts, global.Mounts...)
		if global.ClaudeArgs != nil {
			out.ClaudeArgs = append([]string(nil), global.ClaudeArgs...)
		}
	}
	if project != nil {
		for k, v := range project.Env {
			out.Env[k] = v
		}
		out.Mounts = append(out.Mounts, project.Mounts...)
		if project.ClaudeArgs != nil {
			out.ClaudeArgs = append([]string(nil), project.ClaudeArgs...)
		}
	}
	return out
}
