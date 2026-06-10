package crate

import (
	"strings"
	"testing"
)

func TestProjectContainerPath(t *testing.T) {
	a := ProjectContainerPath("/home/user/code/architectural")
	b := ProjectContainerPath("/home/user/code/architectural")
	if a != b {
		t.Fatalf("not deterministic: %q vs %q", a, b)
	}
	if !strings.HasPrefix(a, "/workspace/architectural-") {
		t.Errorf("path should start with /workspace/<basename>-, got %q", a)
	}
	if len(strings.TrimPrefix(a, "/workspace/architectural-")) != 6 {
		t.Errorf("hash suffix should be 6 hex chars, got %q", a)
	}
}

func TestProjectContainerPath_DistinctForSiblings(t *testing.T) {
	a := ProjectContainerPath("/home/user/projects/app")
	b := ProjectContainerPath("/home/user/other/app")
	if a == b {
		t.Fatalf("sibling projects with same basename collided: %q", a)
	}
	for _, p := range []string{a, b} {
		if !strings.HasPrefix(p, "/workspace/app-") {
			t.Errorf("expected /workspace/app- prefix, got %q", p)
		}
	}
}

func TestProjectContainerPath_SanitizesBasename(t *testing.T) {
	got := ProjectContainerPath(`C:\Users\ompan\My Project!`)
	if !strings.HasPrefix(got, "/workspace/My_Project_-") {
		t.Errorf("expected sanitized basename, got %q", got)
	}
}

func TestProjectContainerPath_WindowsAndUnix(t *testing.T) {
	got := ProjectContainerPath(`C:\Users\ompan\architectural`)
	if !strings.Contains(got, "architectural-") {
		t.Errorf("Windows path: got %q", got)
	}
}
