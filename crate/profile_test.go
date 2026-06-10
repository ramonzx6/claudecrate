package crate

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveProfile(t *testing.T) {
	always := func(string) bool { return true }
	never := func(string) bool { return false }

	tests := []struct {
		name           string
		flag           string
		projectProfile string
		defaultProfile string
		workdir        string
		autoDetect     bool
		exists         func(string) bool
		wantName       string
		wantReason     ResolutionReason
	}{
		{
			name:       "flag wins",
			flag:       "golang",
			exists:     always,
			wantName:   "golang",
			wantReason: ReasonFlag,
		},
		{
			name:           "flag wins even over project",
			flag:           "golang",
			projectProfile: "nodejs",
			exists:         always,
			wantName:       "golang",
			wantReason:     ReasonFlag,
		},
		{
			name:           "project wins over default",
			projectProfile: "nodejs",
			defaultProfile: "golang",
			exists:         always,
			wantName:       "nodejs",
			wantReason:     ReasonProjectCfg,
		},
		{
			name:           "global default used",
			defaultProfile: "nodejs",
			exists:         always,
			wantName:       "nodejs",
			wantReason:     ReasonGlobalCfg,
		},
		{
			name:       "builtin fallback",
			exists:     always,
			wantName:   "base",
			wantReason: ReasonBuiltin,
		},
		{
			name:           "auto-detect skipped when disabled",
			defaultProfile: "nodejs",
			autoDetect:     false,
			exists:         always,
			wantName:       "nodejs",
			wantReason:     ReasonGlobalCfg,
		},
		{
			name:       "auto-detect requires the profile to exist",
			autoDetect: true,
			exists:     never,
			wantName:   "base",
			wantReason: ReasonBuiltin,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := ResolveProfile(tc.flag, tc.projectProfile, tc.defaultProfile, tc.workdir, tc.autoDetect, tc.exists)
			if r.Name != tc.wantName {
				t.Errorf("name: got %q want %q", r.Name, tc.wantName)
			}
			if r.Reason != tc.wantReason {
				t.Errorf("reason: got %q want %q", r.Reason, tc.wantReason)
			}
		})
	}
}

func TestResolveProfile_AutoDetectGoMod(t *testing.T) {
	dir := t.TempDir()
	if err := writeFile(filepath.Join(dir, "go.mod"), "module test\n"); err != nil {
		t.Fatal(err)
	}
	r := ResolveProfile("", "", "", dir, true, func(name string) bool { return name == "golang" })
	if r.Name != "golang" || r.Reason != ReasonAutoDetect || r.Detail != "go.mod" {
		t.Fatalf("got %+v", r)
	}
}

func TestResolveProfile_AutoDetectPackageJSON(t *testing.T) {
	dir := t.TempDir()
	if err := writeFile(filepath.Join(dir, "package.json"), "{}"); err != nil {
		t.Fatal(err)
	}
	r := ResolveProfile("", "", "", dir, true, func(name string) bool { return name == "nodejs" })
	if r.Name != "nodejs" || r.Reason != ReasonAutoDetect || r.Detail != "package.json" {
		t.Fatalf("got %+v", r)
	}
}

func TestResolveProfile_AutoDetectFirstMarkerWins(t *testing.T) {
	dir := t.TempDir()
	if err := writeFile(filepath.Join(dir, "go.mod"), "module test\n"); err != nil {
		t.Fatal(err)
	}
	if err := writeFile(filepath.Join(dir, "package.json"), "{}"); err != nil {
		t.Fatal(err)
	}
	r := ResolveProfile("", "", "", dir, true, func(name string) bool { return true })
	if r.Name != "golang" {
		t.Fatalf("expected first-match (golang), got %q", r.Name)
	}
}

func TestBundledProfilesPresent(t *testing.T) {
	profs, err := listBundled()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"base": false, "nodejs": false, "golang": false}
	for _, p := range profs {
		if _, ok := want[p.Name]; ok {
			want[p.Name] = true
		}
	}
	for name, found := range want {
		if !found {
			t.Errorf("bundled profile %q not embedded", name)
		}
	}
}

func TestBundledDockerfilesSatisfyContract(t *testing.T) {
	profs, err := listBundled()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range profs {
		t.Run(p.Name, func(t *testing.T) {
			data, err := p.ReadDockerfile()
			if err != nil {
				t.Fatal(err)
			}
			s := string(data)
			for _, needle := range []string{
				`ENTRYPOINT ["claude"]`,
				`useradd`,
				`uid 1000`,
				`/workspace`,
				`@anthropic-ai/claude-code`,
			} {
				if !strings.Contains(strings.ToLower(s), strings.ToLower(needle)) {
					t.Errorf("Dockerfile for %s missing %q", p.Name, needle)
				}
			}
		})
	}
}

func TestHashTagStability(t *testing.T) {
	p, err := FindProfile("base", "/nonexistent")
	if err != nil {
		t.Fatal(err)
	}
	a, err := p.HashTag()
	if err != nil {
		t.Fatal(err)
	}
	b, err := p.HashTag()
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Fatalf("hash unstable: %q vs %q", a, b)
	}
	if !strings.HasPrefix(a, "claudecrate-base:") {
		t.Fatalf("tag format: %q", a)
	}
	if len(strings.TrimPrefix(a, "claudecrate-base:")) != 12 {
		t.Fatalf("hash length: %q", a)
	}
}

func TestHashTagChangesWithContent(t *testing.T) {
	dir := t.TempDir()
	if err := writeFile(filepath.Join(dir, "Dockerfile"), "FROM alpine\nENTRYPOINT [\"claude\"]\n"); err != nil {
		t.Fatal(err)
	}
	p1 := &Profile{Name: "demo", Source: SourceUser, Dir: dir}
	h1, err := p1.HashTag()
	if err != nil {
		t.Fatal(err)
	}

	if err := writeFile(filepath.Join(dir, "Dockerfile"), "FROM alpine\nENTRYPOINT [\"claude\"]\n# changed\n"); err != nil {
		t.Fatal(err)
	}
	h2, err := p1.HashTag()
	if err != nil {
		t.Fatal(err)
	}
	if h1 == h2 {
		t.Fatalf("hash should change with Dockerfile contents: %q == %q", h1, h2)
	}
}

func TestFindProfile_UserOverridesBundled(t *testing.T) {
	dir := t.TempDir()
	if err := writeFile(filepath.Join(dir, "base", "Dockerfile"), "FROM scratch\nENTRYPOINT [\"claude\"]\n"); err != nil {
		t.Fatal(err)
	}
	p, err := FindProfile("base", dir)
	if err != nil {
		t.Fatal(err)
	}
	if p.Source != SourceUser {
		t.Fatalf("expected user override to win, got %v", p.Source)
	}
}

func TestFindProfile_Unknown(t *testing.T) {
	_, err := FindProfile("does-not-exist", t.TempDir())
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "claudecrate list") {
		t.Errorf("error should suggest `claudecrate list`, got: %v", err)
	}
}
