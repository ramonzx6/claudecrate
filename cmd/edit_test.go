package cmd

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestResolveEditor(t *testing.T) {
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")

	if got := resolveEditor("code -w"); got != "code -w" {
		t.Errorf("configured wins: got %q", got)
	}

	t.Setenv("VISUAL", "nvim")
	if got := resolveEditor(""); got != "nvim" {
		t.Errorf("VISUAL: got %q", got)
	}

	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "nano")
	if got := resolveEditor(""); got != "nano" {
		t.Errorf("EDITOR: got %q", got)
	}

	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")
	want := "vi"
	if runtime.GOOS == "windows" {
		want = "notepad"
	}
	if got := resolveEditor(""); got != want {
		t.Errorf("platform default: got %q want %q", got, want)
	}
}

func TestRunEditor_DirectExec(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses /bin/true which is unix-only")
	}
	tmp := filepath.Join(t.TempDir(), "f.txt")
	if err := os.WriteFile(tmp, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := runEditor("true", tmp); err != nil {
		t.Errorf("runEditor true: %v", err)
	}
	if err := runEditor("does-not-exist-binary-xyz", tmp); err == nil {
		t.Error("expected error for missing binary")
	}
}

func TestRunEditor_RejectsEmpty(t *testing.T) {
	if err := runEditor("   ", "f"); err == nil {
		t.Error("expected error for empty editor")
	}
}
