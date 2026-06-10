package crate

import (
	"crypto/sha256"
	"fmt"
	"strings"
)

// DefaultContainerWorkdir is used when callers don't supply a per-project
// path. Real `run` calls always pass ProjectContainerPath(hostDir); tests
// and direct callers of RunCommand/GenerateCompose may omit it.
const DefaultContainerWorkdir = "/workspace"

// ProjectContainerPath returns the in-container path at which a host
// workspace directory should be mounted. Format: /workspace/<basename>-<6hex>.
// The 6-char hash of the full host path keeps sibling projects with the
// same basename from colliding, while still being human-readable. Claude
// Code keys sessions by cwd, so distinct paths per host project give
// /resume project-scoped history.
func ProjectContainerPath(hostDir string) string {
	base := hostDir
	if i := strings.LastIndexAny(base, `/\`); i >= 0 {
		base = base[i+1:]
	}
	safe := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' || r == '.' {
			return r
		}
		return '_'
	}, base)
	if safe == "" || safe == "." || safe == ".." {
		safe = "project"
	}
	sum := sha256.Sum256([]byte(hostDir))
	return fmt.Sprintf("%s/%s-%s", DefaultContainerWorkdir, safe, hexShort(sum[:], 6))
}
