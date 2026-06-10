package crate

import (
	"reflect"
	"strings"
	"testing"
)

func TestBuildCommand(t *testing.T) {
	got := BuildCommand(BuildArgs{
		ContextDir: "/ctx",
		Tag:        "claudecrate-base:abc123",
		Profile:    "base",
	})
	want := []string{
		"docker", "build",
		"--label", "org.claudecrate.managed=true",
		"--label", "org.claudecrate.profile=base",
		"-t", "claudecrate-base:abc123",
		"/ctx",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("\n got  %v\n want %v", got, want)
	}
}

func TestBuildCommand_NoCache(t *testing.T) {
	got := BuildCommand(BuildArgs{
		ContextDir: "/ctx",
		Tag:        "claudecrate-x:zzz",
		Profile:    "x",
		NoCache:    true,
	})
	if got[2] != "--no-cache" {
		t.Fatalf("expected --no-cache as the first build arg, got %v", got)
	}
}

func TestRunCommand_Defaults(t *testing.T) {
	got := RunCommand(RunArgs{
		Image:           "claudecrate-base:abc",
		WorkspaceDir:    "/home/user/proj",
		ClaudeConfigDir: "/home/user/.local/share/claudecrate/claude_config",
		ClaudeArgs:      []string{"--dangerously-skip-permissions"},
	})
	want := []string{
		"docker", "run", "--rm", "-it",
		"-v", "/home/user/proj:/workspace",
		"-v", "/home/user/.local/share/claudecrate/claude_config:/home/claude/.claude",
		"-w", "/workspace",
		"-e", "CLAUDE_CONFIG_DIR=/home/claude/.claude",
		"claudecrate-base:abc",
		"--dangerously-skip-permissions",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("\n got  %v\n want %v", got, want)
	}
}

func TestRunCommand_AllOptionsDeterministic(t *testing.T) {
	got := RunCommand(RunArgs{
		Image:           "img:1",
		WorkspaceDir:    "/w",
		ClaudeConfigDir: "/c",
		Env:             map[string]string{"FOO": "1", "BAR": "2"},
		Mounts:          []string{"/a:/b:ro", "/x:/y"},
		Ports:           []string{"8080:8080"},
		ForwardAPIKey:   true,
		ClaudeArgs:      []string{"--print", "hello"},
	})
	s := strings.Join(got, " ")
	if !strings.Contains(s, "-e ANTHROPIC_API_KEY -e BAR=2 -e FOO=1") {
		t.Errorf("expected ANTHROPIC_API_KEY before sorted env keys; got: %s", s)
	}
	if !strings.Contains(s, "-v /a:/b:ro -v /x:/y") {
		t.Errorf("mounts not preserved in order: %s", s)
	}
	if !strings.Contains(s, "-p 8080:8080") {
		t.Errorf("port forward missing: %s", s)
	}
	if got[len(got)-2] != "--print" || got[len(got)-1] != "hello" {
		t.Errorf("claude args should trail: %v", got)
	}
}

func TestParseDockerSize(t *testing.T) {
	cases := map[string]int64{
		"123B":  123,
		"1.5kB": 1500,
		"10MB":  10_000_000,
		"2.5GB": 2_500_000_000,
		"":      0,
		"bogus": 0,
	}
	for in, want := range cases {
		if got := parseDockerSize(in); got != want {
			t.Errorf("parseDockerSize(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestExtractLabel(t *testing.T) {
	labels := "org.claudecrate.managed=true,org.claudecrate.profile=golang,other=x"
	if got := extractLabel(labels, "org.claudecrate.profile"); got != "golang" {
		t.Errorf("got %q", got)
	}
	if got := extractLabel(labels, "missing"); got != "" {
		t.Errorf("missing should return empty, got %q", got)
	}
}

func TestSortedKeys(t *testing.T) {
	got := sortedKeys(map[string]string{"c": "1", "a": "2", "b": "3"})
	want := []string{"a", "b", "c"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestHumanSize(t *testing.T) {
	cases := map[int64]string{
		0:             "0B",
		512:           "512B",
		2_000:         "2.0kB",
		3_500_000:     "3.5MB",
		1_500_000_000: "1.5GB",
	}
	for in, want := range cases {
		if got := HumanSize(in); got != want {
			t.Errorf("HumanSize(%d) = %q, want %q", in, got, want)
		}
	}
}
