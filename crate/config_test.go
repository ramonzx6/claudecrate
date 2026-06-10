package crate

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestMergeConfig(t *testing.T) {
	t.Run("nil inputs use defaults", func(t *testing.T) {
		m := MergeConfig(nil, nil)
		if m.AutoDetect != true {
			t.Fatalf("auto_detect default: got %v, want true", m.AutoDetect)
		}
		if len(m.Env) != 0 || len(m.Mounts) != 0 || m.ClaudeArgs != nil {
			t.Fatalf("expected empty maps/slices, got %+v", m)
		}
	})

	t.Run("global value flows through", func(t *testing.T) {
		trueP := true
		g := &GlobalConfig{
			DefaultProfile: "nodejs",
			AutoDetect:     &trueP,
			Editor:         "code",
			Env:            StringMap{"A": "1"},
			Mounts:         []string{"/a:/b"},
			ClaudeArgs:     []string{"--print"},
		}
		m := MergeConfig(g, nil)
		if m.DefaultProfile != "nodejs" || m.Editor != "code" {
			t.Fatalf("scalars: %+v", m)
		}
		if m.Env["A"] != "1" {
			t.Fatalf("env: %+v", m.Env)
		}
		if !reflect.DeepEqual(m.Mounts, []string{"/a:/b"}) {
			t.Fatalf("mounts: %+v", m.Mounts)
		}
		if !reflect.DeepEqual(m.ClaudeArgs, []string{"--print"}) {
			t.Fatalf("claude_args: %+v", m.ClaudeArgs)
		}
	})

	t.Run("project overrides scalars and adds env/mounts", func(t *testing.T) {
		g := &GlobalConfig{
			DefaultProfile: "nodejs",
			Env:            StringMap{"A": "1", "B": "2"},
			Mounts:         []string{"/a:/b"},
			ClaudeArgs:     []string{"--global"},
		}
		p := &ProjectConfig{
			Env:        StringMap{"B": "two", "C": "3"},
			Mounts:     []string{"/c:/d"},
			ClaudeArgs: []string{"--project"},
		}
		m := MergeConfig(g, p)
		wantEnv := map[string]string{"A": "1", "B": "two", "C": "3"}
		if !reflect.DeepEqual(m.Env, wantEnv) {
			t.Fatalf("env merge: got %+v want %+v", m.Env, wantEnv)
		}
		wantMounts := []string{"/a:/b", "/c:/d"}
		if !reflect.DeepEqual(m.Mounts, wantMounts) {
			t.Fatalf("mounts concat: got %+v want %+v", m.Mounts, wantMounts)
		}
		if !reflect.DeepEqual(m.ClaudeArgs, []string{"--project"}) {
			t.Fatalf("claude_args replaced: got %+v", m.ClaudeArgs)
		}
		if m.DefaultProfile != "nodejs" {
			t.Fatalf("default_profile preserved through merge: %q", m.DefaultProfile)
		}
	})

	t.Run("explicit auto_detect false is honored", func(t *testing.T) {
		falseP := false
		g := &GlobalConfig{AutoDetect: &falseP}
		m := MergeConfig(g, nil)
		if m.AutoDetect != false {
			t.Fatalf("auto_detect: got %v want false", m.AutoDetect)
		}
	})
}

func TestLoadGlobalConfig_Missing(t *testing.T) {
	c, err := LoadGlobalConfig("/nonexistent/path/config.yaml")
	if err != nil {
		t.Fatalf("missing file should not error, got %v", err)
	}
	if c != nil {
		t.Fatalf("missing file should return nil config, got %+v", c)
	}
}

func TestLoadGlobalConfig_Malformed(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "bad.yaml")
	if err := writeFile(path, "default_profile: [unterminated\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadGlobalConfig(path); err == nil {
		t.Fatal("expected error for malformed YAML, got nil")
	}
}

func TestLoadProjectConfig_Empty(t *testing.T) {
	c, err := LoadProjectConfig("")
	if err != nil || c != nil {
		t.Fatalf("empty path should be (nil,nil), got (%v,%v)", c, err)
	}
}
