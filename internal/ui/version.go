package ui

import (
	"strconv"
	"strings"
)

// compareVersions compares dotted numeric versions (e.g. "0.6.0" vs "0.7.0").
// Returns -1, 0, or 1. Non-numeric or pre-release suffixes are ignored beyond
// the leading integer of each segment; good enough for the warn-and-continue
// gate, which only needs "newer than known".
func compareVersions(a, b string) int {
	as := strings.Split(strings.TrimPrefix(a, "v"), ".")
	bs := strings.Split(strings.TrimPrefix(b, "v"), ".")
	n := len(as)
	if len(bs) > n {
		n = len(bs)
	}
	for i := 0; i < n; i++ {
		av, bv := segInt(as, i), segInt(bs, i)
		if av != bv {
			if av < bv {
				return -1
			}
			return 1
		}
	}
	return 0
}

func segInt(parts []string, i int) int {
	if i >= len(parts) {
		return 0
	}
	// Take the leading integer run of the segment ("6-rc1" -> 6).
	s := parts[i]
	end := 0
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	if end == 0 {
		return 0
	}
	v, _ := strconv.Atoi(s[:end])
	return v
}
