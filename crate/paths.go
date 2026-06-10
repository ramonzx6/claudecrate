package crate

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type Paths struct {
	ConfigDir       string
	UserProfilesDir string
	GlobalConfig    string
	DataDir         string
	ClaudeConfigDir string
}

func ResolvePaths() (*Paths, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("locate home directory: %w", err)
	}
	cfg := filepath.Join(home, ".config", "claudecrate")
	data := filepath.Join(home, ".local", "share", "claudecrate")
	return &Paths{
		ConfigDir:       cfg,
		UserProfilesDir: filepath.Join(cfg, "profiles"),
		GlobalConfig:    filepath.Join(cfg, "config.yaml"),
		DataDir:         data,
		ClaudeConfigDir: filepath.Join(data, "claude_config"),
	}, nil
}

func (p *Paths) EnsureDirs() error {
	for _, d := range []string{p.ConfigDir, p.DataDir, p.ClaudeConfigDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return fmt.Errorf("create %s: %w", d, err)
		}
	}
	return nil
}

// FindProjectConfig walks upward from start; returns "" if none found.
func FindProjectConfig(start string) (string, error) {
	abs, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	dir := abs
	for {
		candidate := filepath.Join(dir, ".claudecrate")
		info, err := os.Stat(candidate)
		if err == nil && !info.IsDir() {
			return candidate, nil
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", nil
		}
		dir = parent
	}
}
