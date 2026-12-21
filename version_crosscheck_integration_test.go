//go:build integration

package dyalpm

import (
	"testing"

	"github.com/Jguer/dyalpm/internal/lib"
)

// TestVerCmp_MatchesLibalpm compares the pure-Go VerCmp against libalpm's
// own alpm_pkg_vercmp on a corpus of version pairs. Any divergence means the
// Go port has a bug.
func TestVerCmp_MatchesLibalpm(t *testing.T) {
	if err := lib.EnsureAlpmLoaded(); err != nil {
		t.Skipf("libalpm not available: %v", err)
	}
	if lib.AlpmPkgVerCmp == nil {
		t.Skip("alpm_pkg_vercmp not bound")
	}

	versions := []string{
		"1.0", "2.0", "1.0.1", "1.0-1", "1.0-2",
		"1:1.0", "2:1.0", "0:1.0", "1:2.0-3",
		"1.0a", "1.0b", "1.0alpha", "1.0beta", "1.0rc1",
		"1.0.0.1", "1.0.0",
		"2024-01-01", "2024.01.01",
		"1.0.r100.gabcdef", "1.0.r99.g123456",
		"0.9.9", "1.0~rc1", "1.0_rc1",
		"7.0.0", "7.0.0-1", "8.0.0",
		"1:0.5-2", "2:0.1-1",
		"1.0-1.1", "1.0-1.2",
		"1.0a1", "1.0a2", "1.0b1",
	}

	for _, v1 := range versions {
		for _, v2 := range versions {
			got := VerCmp(v1, v2)
			want := int(lib.AlpmPkgVerCmp(v1, v2))

			// Normalize to -1/0/1 for comparison.
			got = normalizeResult(got)
			want = normalizeResult(want)

			if got != want {
				t.Errorf("VerCmp(%q, %q) = %d, libalpm says %d", v1, v2, got, want)
			}
		}
	}
}
