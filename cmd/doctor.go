package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/ramonoliveiraxyz/claudecrate/crate"
)

type checkLevel int

const (
	levelPass checkLevel = iota
	levelWarn
	levelFail
)

func (l checkLevel) String() string {
	switch l {
	case levelPass:
		return "PASS"
	case levelWarn:
		return "WARN"
	case levelFail:
		return "FAIL"
	}
	return "?"
}

type checkResult struct {
	Level  checkLevel
	Name   string
	Detail string
	Remedy string
}

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Diagnose the local environment",
	RunE: func(cmd *cobra.Command, args []string) error {
		results := runDoctorChecks()
		anyFail := false
		for _, r := range results {
			line := fmt.Sprintf("[%s] %s", r.Level, r.Name)
			if r.Detail != "" {
				line += " — " + r.Detail
			}
			fmt.Fprintln(cmdStdout(), line)
			if r.Remedy != "" {
				fmt.Fprintf(cmdStdout(), "      remediation: %s\n", r.Remedy)
			}
			if r.Level == levelFail {
				anyFail = true
			}
		}
		if anyFail {
			os.Exit(1)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(doctorCmd)
}

func runDoctorChecks() []checkResult {
	var results []checkResult

	if err := crate.CheckDockerAvailable(); err != nil {
		results = append(results, checkResult{levelFail, "docker on PATH", err.Error(), "install Docker (https://docs.docker.com/get-docker/)"})
	} else {
		results = append(results, checkResult{levelPass, "docker on PATH", "", ""})

		if err := crate.CheckDockerDaemon(); err != nil {
			results = append(results, checkResult{levelFail, "Docker daemon reachable", err.Error(), "start Docker (e.g. `systemctl start docker` or open Docker Desktop)"})
		} else {
			results = append(results, checkResult{levelPass, "Docker daemon reachable", "", ""})
		}

		if err := crate.CheckComposeV2(); err != nil {
			results = append(results, checkResult{levelWarn, "docker compose v2 available", err.Error(), "install the compose plugin (needed only for multi-container profiles)"})
		} else {
			results = append(results, checkResult{levelPass, "docker compose v2 available", "", ""})
		}
	}

	paths, err := crate.ResolvePaths()
	if err != nil {
		results = append(results, checkResult{levelFail, "resolve home directory", err.Error(), "ensure $HOME is set"})
		return results
	}

	for _, d := range []struct {
		label string
		path  string
	}{
		{"config directory", paths.ConfigDir},
		{"user profiles directory", paths.UserProfilesDir},
		{"data directory", paths.DataDir},
	} {
		if err := os.MkdirAll(d.path, 0o755); err != nil {
			results = append(results, checkResult{levelFail, d.label, err.Error(), "fix filesystem permissions on " + d.path})
			continue
		}
		test := filepath.Join(d.path, ".claudecrate-write-test")
		if err := os.WriteFile(test, []byte("x"), 0o644); err != nil {
			results = append(results, checkResult{levelFail, d.label + " writable", err.Error(), "fix filesystem permissions on " + d.path})
		} else {
			_ = os.Remove(test)
			results = append(results, checkResult{levelPass, d.label + " writable", d.path, ""})
		}
	}

	if _, err := os.Stat(paths.GlobalConfig); err == nil {
		if _, err := crate.LoadGlobalConfig(paths.GlobalConfig); err != nil {
			results = append(results, checkResult{levelFail, "global config.yaml is valid", err.Error(), "fix YAML syntax in " + paths.GlobalConfig})
		} else {
			results = append(results, checkResult{levelPass, "global config.yaml is valid", paths.GlobalConfig, ""})
		}
	} else {
		results = append(results, checkResult{levelPass, "global config.yaml", "not present (using defaults)", ""})
	}

	return results
}
