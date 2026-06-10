package crate

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ParseKeepDuration accepts <integer><unit> with unit ∈ {h,d,w,m};
// empty string returns 0.
func ParseKeepDuration(s string) (time.Duration, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, nil
	}
	if len(s) < 2 {
		return 0, fmt.Errorf("invalid duration %q: expected <integer><unit>", s)
	}
	unit := s[len(s)-1]
	numStr := s[:len(s)-1]
	n, err := strconv.Atoi(numStr)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("invalid duration %q: %q is not a non-negative integer", s, numStr)
	}
	var d time.Duration
	switch unit {
	case 'h':
		d = time.Hour
	case 'd':
		d = 24 * time.Hour
	case 'w':
		d = 7 * 24 * time.Hour
	case 'm':
		d = 30 * 24 * time.Hour
	default:
		return 0, fmt.Errorf("invalid duration %q: unit must be one of h/d/w/m", s)
	}
	return time.Duration(n) * d, nil
}
