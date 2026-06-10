package crate

import (
	"path/filepath"
	"testing"
)

func TestFindProjectConfig(t *testing.T) {
	root := t.TempDir()
	deep := filepath.Join(root, "a", "b", "c")
	if err := writeFile(filepath.Join(deep, "placeholder"), ""); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(root, "a", ".claudecrate")
	if err := writeFile(cfgPath, "profile: nodejs\n"); err != nil {
		t.Fatal(err)
	}
	got, err := FindProjectConfig(deep)
	if err != nil {
		t.Fatal(err)
	}
	if got != cfgPath {
		t.Fatalf("got %q want %q", got, cfgPath)
	}
}

func TestFindProjectConfig_NoneFound(t *testing.T) {
	root := t.TempDir()
	got, err := FindProjectConfig(root)
	if err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Fatalf("expected empty result, got %q", got)
	}
}
