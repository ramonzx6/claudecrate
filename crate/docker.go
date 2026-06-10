package crate

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
	"strings"
	"time"
)

const (
	LabelManaged = "org.claudecrate.managed=true"
	LabelProfile = "org.claudecrate.profile"
)

type DockerError struct {
	Cmd    []string
	Stderr string
	Err    error
}

func (e *DockerError) Error() string {
	if strings.TrimSpace(e.Stderr) != "" {
		return strings.TrimSpace(e.Stderr)
	}
	return fmt.Sprintf("docker %v: %v", e.Cmd, e.Err)
}

func (e *DockerError) Unwrap() error { return e.Err }

func runDocker(args ...string) (stdout string, err error) {
	cmd := exec.Command("docker", args...)
	var out, errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err != nil {
		return out.String(), &DockerError{Cmd: append([]string{"docker"}, args...), Stderr: errBuf.String(), Err: err}
	}
	return out.String(), nil
}

type BuildArgs struct {
	ContextDir string
	Tag        string
	Profile    string
	NoCache    bool
}

func BuildCommand(b BuildArgs) []string {
	args := []string{"docker", "build"}
	if b.NoCache {
		args = append(args, "--no-cache")
	}
	args = append(args,
		"--label", LabelManaged,
		"--label", fmt.Sprintf("%s=%s", LabelProfile, b.Profile),
		"-t", b.Tag,
		b.ContextDir,
	)
	return args
}

func ImageExists(ref string) (bool, error) {
	cmd := exec.Command("docker", "image", "inspect", ref)
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func Build(args BuildArgs) error {
	argv := BuildCommand(args)
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker build failed: %w", err)
	}
	return nil
}

func PullImage(ref string) error {
	cmd := exec.Command("docker", "pull", ref)
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker pull %s failed: %w", ref, err)
	}
	return nil
}

type RunArgs struct {
	Image string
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
	ForwardAPIKey    bool
	ClaudeArgs       []string
}

func RunCommand(a RunArgs) []string {
	workdir := a.ContainerWorkdir
	if workdir == "" {
		workdir = DefaultContainerWorkdir
	}
	args := []string{"docker", "run", "--rm", "-it"}
	args = append(args,
		"-v", a.WorkspaceDir+":"+workdir,
		"-v", a.ClaudeConfigDir+":/home/claude/.claude",
		"-w", workdir,
		"-e", "CLAUDE_CONFIG_DIR=/home/claude/.claude",
	)
	if a.ForwardAPIKey {
		args = append(args, "-e", "ANTHROPIC_API_KEY")
	}
	for _, k := range sortedKeys(a.Env) {
		args = append(args, "-e", fmt.Sprintf("%s=%s", k, a.Env[k]))
	}
	for _, m := range a.Mounts {
		args = append(args, "-v", m)
	}
	for _, p := range a.Ports {
		args = append(args, "-p", p)
	}
	args = append(args, a.Image)
	args = append(args, a.ClaudeArgs...)
	return args
}

func RunInteractive(argv []string) (int, error) {
	if len(argv) == 0 {
		return 0, fmt.Errorf("empty command")
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.ExitCode(), nil
		}
		return 0, err
	}
	return 0, nil
}

type ManagedImage struct {
	ID         string
	Repository string
	Tag        string
	Profile    string
	Created    time.Time
	SizeBytes  int64
}

type dockerImageJSON struct {
	ID         string `json:"ID"`
	Repository string `json:"Repository"`
	Tag        string `json:"Tag"`
	Labels     string `json:"Labels"`
	CreatedAt  string `json:"CreatedAt"`
	Size       string `json:"Size"`
}

func ListManagedImages() ([]ManagedImage, error) {
	out, err := runDocker(
		"images",
		"--filter", "label="+LabelManaged,
		"--format", "{{json .}}",
		"--no-trunc",
	)
	if err != nil {
		return nil, err
	}
	var imgs []ManagedImage
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var raw dockerImageJSON
		if err := json.Unmarshal([]byte(line), &raw); err != nil {
			return nil, fmt.Errorf("parse docker images output: %w", err)
		}
		img := ManagedImage{
			ID:         raw.ID,
			Repository: raw.Repository,
			Tag:        raw.Tag,
			Profile:    extractLabel(raw.Labels, LabelProfile),
			SizeBytes:  parseDockerSize(raw.Size),
		}
		if t, err := parseDockerTime(raw.CreatedAt); err == nil {
			img.Created = t
		}
		imgs = append(imgs, img)
	}
	return imgs, nil
}

// RemoveImage returns inUse=true (no error) when docker refuses because
// a container holds the image; other failures bubble up.
func RemoveImage(id string) (inUse bool, err error) {
	cmd := exec.Command("docker", "rmi", id)
	var errBuf bytes.Buffer
	cmd.Stderr = &errBuf
	cmd.Stdout = io.Discard
	if runErr := cmd.Run(); runErr != nil {
		stderr := errBuf.String()
		if strings.Contains(stderr, "is being used by") || strings.Contains(stderr, "image is being used") {
			return true, nil
		}
		return false, fmt.Errorf("docker rmi %s: %s", id, strings.TrimSpace(stderr))
	}
	return false, nil
}

func CheckDockerAvailable() error {
	_, err := exec.LookPath("docker")
	return err
}

func CheckDockerDaemon() error {
	cmd := exec.Command("docker", "info")
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	return cmd.Run()
}

func CheckComposeV2() error {
	cmd := exec.Command("docker", "compose", "version")
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	return cmd.Run()
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func extractLabel(labels, key string) string {
	for _, kv := range strings.Split(labels, ",") {
		kv = strings.TrimSpace(kv)
		if i := strings.IndexByte(kv, '='); i > 0 {
			if kv[:i] == key {
				return kv[i+1:]
			}
		}
	}
	return ""
}

func parseDockerTime(s string) (time.Time, error) {
	layouts := []string{
		"2006-01-02 15:04:05 -0700 MST",
		time.RFC3339,
		time.RFC3339Nano,
	}
	for _, l := range layouts {
		if t, err := time.Parse(l, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unrecognized time %q", s)
}

func parseDockerSize(s string) int64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	multipliers := []struct {
		suffix string
		mult   float64
	}{
		{"GB", 1e9},
		{"MB", 1e6},
		{"kB", 1e3},
		{"B", 1},
	}
	for _, m := range multipliers {
		if strings.HasSuffix(s, m.suffix) {
			num := strings.TrimSuffix(s, m.suffix)
			var v float64
			if _, err := fmt.Sscanf(num, "%f", &v); err == nil {
				return int64(v * m.mult)
			}
		}
	}
	return 0
}

func HumanSize(b int64) string {
	const unit = 1000
	if b < unit {
		return fmt.Sprintf("%dB", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f%cB", float64(b)/float64(div), "kMGTPE"[exp])
}
