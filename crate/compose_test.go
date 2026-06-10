package crate

import (
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestGenerateCompose_SingleServiceBuild(t *testing.T) {
	yamlBytes, err := GenerateCompose(ComposeArgs{
		ProfileName:     "withdb",
		BuildContext:    "/ctx",
		WorkspaceDir:    "/w",
		ClaudeConfigDir: "/cc",
		Manifest: &Manifest{
			Services: []Service{
				{Name: "db", Image: "postgres:16"},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	var parsed composeFile
	if err := yaml.Unmarshal(yamlBytes, &parsed); err != nil {
		t.Fatal(err)
	}
	if _, ok := parsed.Services["claude"]; !ok {
		t.Error("claude service missing")
	}
	if _, ok := parsed.Services["db"]; !ok {
		t.Error("db service missing")
	}
	claude := parsed.Services["claude"]
	if claude.Build == nil || claude.Build.Context != "/ctx" {
		t.Errorf("expected build.context=/ctx, got %+v", claude.Build)
	}
	if claude.Build.Labels["org.claudecrate.profile"] != "withdb" {
		t.Errorf("missing profile label: %+v", claude.Build.Labels)
	}
}

func TestGenerateCompose_UseImage(t *testing.T) {
	yamlBytes, err := GenerateCompose(ComposeArgs{
		ProfileName:     "x",
		UseImage:        "ghcr.io/example/x:latest",
		WorkspaceDir:    "/w",
		ClaudeConfigDir: "/cc",
	})
	if err != nil {
		t.Fatal(err)
	}
	var parsed composeFile
	if err := yaml.Unmarshal(yamlBytes, &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed.Services["claude"].Image != "ghcr.io/example/x:latest" {
		t.Errorf("expected image, got %+v", parsed.Services["claude"])
	}
	if parsed.Services["claude"].Build != nil {
		t.Errorf("expected no build block when UseImage set")
	}
}

func TestGenerateCompose_RejectsClaudeService(t *testing.T) {
	_, err := GenerateCompose(ComposeArgs{
		ProfileName:     "x",
		BuildContext:    "/ctx",
		WorkspaceDir:    "/w",
		ClaudeConfigDir: "/cc",
		Manifest: &Manifest{
			Services: []Service{{Name: "claude", Image: "x"}},
		},
	})
	if err == nil {
		t.Fatal("expected error for service named 'claude'")
	}
}

func TestGenerateCompose_APIKeyInterpolation(t *testing.T) {
	yamlBytes, err := GenerateCompose(ComposeArgs{
		ProfileName:     "x",
		BuildContext:    "/ctx",
		WorkspaceDir:    "/w",
		ClaudeConfigDir: "/cc",
		ForwardAPIKey:   true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(yamlBytes), "ANTHROPIC_API_KEY: ${ANTHROPIC_API_KEY}") {
		t.Errorf("expected env interpolation, got:\n%s", yamlBytes)
	}
}

func TestComposeRunCommand(t *testing.T) {
	got := ComposeRunCommand("/tmp/x.yaml", []string{"--print"})
	want := []string{"docker", "compose", "-f", "/tmp/x.yaml", "run", "--rm", "claude", "--print"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}
