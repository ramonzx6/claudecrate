package crate

import (
	"crypto/sha256"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

//go:embed all:profiles
var bundledProfilesFS embed.FS

type ProfileSource int

const (
	SourceBundled ProfileSource = iota
	SourceUser
)

func (s ProfileSource) String() string {
	switch s {
	case SourceBundled:
		return "bundled"
	case SourceUser:
		return "user"
	}
	return "unknown"
}

type Profile struct {
	Name     string
	Source   ProfileSource
	Dir      string
	Manifest *Manifest
}

// ListProfiles returns bundled + user profiles; user overrides bundled.
func ListProfiles(userProfilesDir string) ([]*Profile, error) {
	byName := map[string]*Profile{}

	bundled, err := listBundled()
	if err != nil {
		return nil, err
	}
	for _, p := range bundled {
		byName[p.Name] = p
	}

	user, err := listUser(userProfilesDir)
	if err != nil {
		return nil, err
	}
	for _, p := range user {
		byName[p.Name] = p
	}

	out := make([]*Profile, 0, len(byName))
	for _, p := range byName {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func listBundled() ([]*Profile, error) {
	entries, err := bundledProfilesFS.ReadDir("profiles")
	if err != nil {
		return nil, err
	}
	var out []*Profile
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dfPath := "profiles/" + e.Name() + "/Dockerfile"
		if _, err := fs.Stat(bundledProfilesFS, dfPath); err != nil {
			continue
		}
		p := &Profile{Name: e.Name(), Source: SourceBundled}
		mfPath := "profiles/" + e.Name() + "/profile.yaml"
		if data, err := bundledProfilesFS.ReadFile(mfPath); err == nil {
			m, err := parseManifestBytes(data, mfPath)
			if err != nil {
				return nil, err
			}
			p.Manifest = m
		}
		out = append(out, p)
	}
	return out, nil
}

func listUser(userProfilesDir string) ([]*Profile, error) {
	entries, err := os.ReadDir(userProfilesDir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var out []*Profile
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(userProfilesDir, e.Name())
		if _, err := os.Stat(filepath.Join(dir, "Dockerfile")); err != nil {
			continue
		}
		p := &Profile{Name: e.Name(), Source: SourceUser, Dir: dir}
		mfPath := filepath.Join(dir, "profile.yaml")
		if _, err := os.Stat(mfPath); err == nil {
			m, err := ParseManifest(mfPath)
			if err != nil {
				return nil, err
			}
			p.Manifest = m
		}
		out = append(out, p)
	}
	return out, nil
}

func FindProfile(name, userProfilesDir string) (*Profile, error) {
	if name == "" {
		return nil, fmt.Errorf("empty profile name")
	}
	userDir := filepath.Join(userProfilesDir, name)
	if _, err := os.Stat(filepath.Join(userDir, "Dockerfile")); err == nil {
		p := &Profile{Name: name, Source: SourceUser, Dir: userDir}
		if data, err := os.ReadFile(filepath.Join(userDir, "profile.yaml")); err == nil {
			m, err := parseManifestBytes(data, filepath.Join(userDir, "profile.yaml"))
			if err != nil {
				return nil, err
			}
			p.Manifest = m
		}
		return p, nil
	}
	dfPath := "profiles/" + name + "/Dockerfile"
	if _, err := fs.Stat(bundledProfilesFS, dfPath); err == nil {
		p := &Profile{Name: name, Source: SourceBundled}
		mfPath := "profiles/" + name + "/profile.yaml"
		if data, err := bundledProfilesFS.ReadFile(mfPath); err == nil {
			m, err := parseManifestBytes(data, mfPath)
			if err != nil {
				return nil, err
			}
			p.Manifest = m
		}
		return p, nil
	}
	return nil, fmt.Errorf("unknown profile %q (try `claudecrate list`)", name)
}

func (p *Profile) ReadDockerfile() ([]byte, error) {
	if p.Source == SourceUser {
		return os.ReadFile(filepath.Join(p.Dir, "Dockerfile"))
	}
	return bundledProfilesFS.ReadFile("profiles/" + p.Name + "/Dockerfile")
}

// HashTag returns claudecrate-<name>:<12-hex-sha256-of-Dockerfile>.
func (p *Profile) HashTag() (string, error) {
	data, err := p.ReadDockerfile()
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return fmt.Sprintf("claudecrate-%s:%s", p.Name, hexShort(sum[:], 12)), nil
}

func hexShort(b []byte, n int) string {
	const hexdigits = "0123456789abcdef"
	out := make([]byte, 0, n)
	for _, by := range b {
		out = append(out, hexdigits[by>>4], hexdigits[by&0x0f])
		if len(out) >= n {
			break
		}
	}
	return string(out[:n])
}

// MaterializeContext returns a docker build context dir. For bundled
// profiles it extracts the embedded files to a tempdir; caller must
// defer cleanup().
func (p *Profile) MaterializeContext() (dir string, cleanup func(), err error) {
	if p.Source == SourceUser {
		return p.Dir, func() {}, nil
	}
	tmp, err := os.MkdirTemp("", "claudecrate-build-"+p.Name+"-")
	if err != nil {
		return "", nil, err
	}
	cleanup = func() { _ = os.RemoveAll(tmp) }
	root := "profiles/" + p.Name
	err = fs.WalkDir(bundledProfilesFS, root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel := strings.TrimPrefix(path, root)
		rel = strings.TrimPrefix(rel, "/")
		dst := filepath.Join(tmp, rel)
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		data, err := bundledProfilesFS.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, data, 0o644)
	})
	if err != nil {
		cleanup()
		return "", nil, err
	}
	return tmp, cleanup, nil
}

func parseManifestBytes(data []byte, name string) (*Manifest, error) {
	var m Manifest
	if err := yaml.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return &m, nil
}

type ResolutionReason string

const (
	ReasonFlag       ResolutionReason = "explicit --profile flag"
	ReasonProjectCfg ResolutionReason = "per-project .claudecrate"
	ReasonAutoDetect ResolutionReason = "auto-detected from project files"
	ReasonGlobalCfg  ResolutionReason = "global config default_profile"
	ReasonBuiltin    ResolutionReason = "built-in default (base)"
)

type Resolution struct {
	Name   string
	Reason ResolutionReason
	Detail string
}

type AutoDetectMarker struct {
	File    string
	Profile string
}

var DefaultAutoDetect = []AutoDetectMarker{
	{File: "go.mod", Profile: "golang"},
	{File: "package.json", Profile: "nodejs"},
}

func ResolveProfile(
	flagProfile, projectProfile, defaultProfile, workdir string,
	autoDetect bool,
	profileExists func(string) bool,
) Resolution {
	if flagProfile != "" {
		return Resolution{Name: flagProfile, Reason: ReasonFlag}
	}
	if projectProfile != "" {
		return Resolution{Name: projectProfile, Reason: ReasonProjectCfg}
	}
	if autoDetect {
		for _, m := range DefaultAutoDetect {
			if _, err := os.Stat(filepath.Join(workdir, m.File)); err == nil {
				if profileExists(m.Profile) {
					return Resolution{Name: m.Profile, Reason: ReasonAutoDetect, Detail: m.File}
				}
			}
		}
	}
	if defaultProfile != "" {
		return Resolution{Name: defaultProfile, Reason: ReasonGlobalCfg}
	}
	return Resolution{Name: "base", Reason: ReasonBuiltin}
}
