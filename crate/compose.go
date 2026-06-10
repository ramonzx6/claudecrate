package crate

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"

	"gopkg.in/yaml.v3"
)

type composeFile struct {
	Services map[string]composeService `yaml:"services"`
}

type composeService struct {
	Image       string            `yaml:"image,omitempty"`
	Build       *composeBuild     `yaml:"build,omitempty"`
	Environment map[string]string `yaml:"environment,omitempty"`
	Volumes     []string          `yaml:"volumes,omitempty"`
	Ports       []string          `yaml:"ports,omitempty"`
	WorkingDir  string            `yaml:"working_dir,omitempty"`
	Command     []string          `yaml:"command,omitempty"`
	StdinOpen   bool              `yaml:"stdin_open,omitempty"`
	Tty         bool              `yaml:"tty,omitempty"`
}

type composeBuild struct {
	Context    string            `yaml:"context"`
	Dockerfile string            `yaml:"dockerfile,omitempty"`
	Labels     map[string]string `yaml:"labels,omitempty"`
}

type ComposeArgs struct {
	ProfileName  string
	BuildContext string
	UseImage     string
	// WorkspaceDir is the host path mounted at ContainerWorkdir.
	WorkspaceDir string
	// ContainerWorkdir is where WorkspaceDir is mounted *and* the
	// container's working directory. Use ProjectContainerPath(WorkspaceDir)
	// for project-scoped /resume; empty defaults to DefaultContainerWorkdir.
	ContainerWorkdir string
	ClaudeConfigDir  string
	Env              map[string]string
	Mounts           []string
	Ports            []string
	Manifest         *Manifest
	ForwardAPIKey    bool
}

func GenerateCompose(a ComposeArgs) ([]byte, error) {
	workdir := a.ContainerWorkdir
	if workdir == "" {
		workdir = DefaultContainerWorkdir
	}
	env := map[string]string{
		"CLAUDE_CONFIG_DIR": "/home/claude/.claude",
	}
	for k, v := range a.Env {
		env[k] = v
	}
	if a.ForwardAPIKey {
		env["ANTHROPIC_API_KEY"] = "${ANTHROPIC_API_KEY}"
	}

	volumes := []string{
		a.WorkspaceDir + ":" + workdir,
		a.ClaudeConfigDir + ":/home/claude/.claude",
	}
	volumes = append(volumes, a.Mounts...)

	claudeSvc := composeService{
		Environment: env,
		Volumes:     volumes,
		Ports:       a.Ports,
		WorkingDir:  workdir,
		StdinOpen:   true,
		Tty:         true,
	}
	if a.UseImage != "" {
		claudeSvc.Image = a.UseImage
	} else {
		claudeSvc.Build = &composeBuild{
			Context: a.BuildContext,
			Labels: map[string]string{
				"org.claudecrate.managed": "true",
				"org.claudecrate.profile": a.ProfileName,
			},
		}
	}

	services := map[string]composeService{
		"claude": claudeSvc,
	}
	if a.Manifest != nil {
		for _, s := range a.Manifest.Services {
			if s.Name == "" || s.Name == "claude" {
				return nil, fmt.Errorf("invalid service name %q (must be non-empty and not 'claude')", s.Name)
			}
			cs := composeService{
				Image:       s.Image,
				Environment: copyMap(s.Env),
				Volumes:     append([]string(nil), s.Volumes...),
				Ports:       append([]string(nil), s.Ports...),
				Command:     append([]string(nil), s.Command...),
			}
			services[s.Name] = cs
		}
	}

	cf := composeFile{Services: services}
	return yaml.Marshal(cf)
}

func WriteEphemeralCompose(profile string, data []byte) (path string, cleanup func(), err error) {
	dir, err := os.MkdirTemp("", "claudecrate-compose-"+profile+"-")
	if err != nil {
		return "", nil, err
	}
	cleanup = func() { _ = os.RemoveAll(dir) }
	path = filepath.Join(dir, "docker-compose.yaml")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		cleanup()
		return "", nil, err
	}
	return path, cleanup, nil
}

func ComposeRunCommand(composeFile string, claudeArgs []string) []string {
	args := []string{"docker", "compose", "-f", composeFile, "run", "--rm", "claude"}
	args = append(args, claudeArgs...)
	return args
}

func ComposeBuildCommand(composeFile string, noCache bool) []string {
	args := []string{"docker", "compose", "-f", composeFile, "build"}
	if noCache {
		args = append(args, "--no-cache")
	}
	return args
}

func ComposeBuild(composeFile string, noCache bool) error {
	argv := ComposeBuildCommand(composeFile, noCache)
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker compose build failed: %w", err)
	}
	return nil
}

func ComposeDownCommand(composeFile string) []string {
	return []string{"docker", "compose", "-f", composeFile, "down", "-v"}
}

func RunCompose(composeFile string, claudeArgs []string) (int, error) {
	runArgv := ComposeRunCommand(composeFile, claudeArgs)
	run := exec.Command(runArgv[0], runArgv[1:]...)
	run.Stdin = os.Stdin
	run.Stdout = os.Stdout
	run.Stderr = os.Stderr
	runErr := run.Run()

	downArgv := ComposeDownCommand(composeFile)
	down := exec.Command(downArgv[0], downArgv[1:]...)
	down.Stdout = os.Stderr
	down.Stderr = os.Stderr
	_ = down.Run()

	if runErr != nil {
		var exitErr *exec.ExitError
		if errors.As(runErr, &exitErr) {
			return exitErr.ExitCode(), nil
		}
		return 0, runErr
	}
	return 0, nil
}

func copyMap(m map[string]string) map[string]string {
	if m == nil {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func SortedComposeServices(s map[string]composeService) []string {
	keys := make([]string, 0, len(s))
	for k := range s {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
