package ui

import "testing"

// TestMBRoundsUpToTheNextUnit checks that an update size just under 1 MB
// is not shown as 1024 KB.
func TestMBRoundsUpToTheNextUnit(t *testing.T) {
	for n, want := range map[int64]string{
		1024:         "1 KB",
		1<<20 - 1024: "1023 KB",
		1<<20 - 1023: "1.0 MB",
		1<<20 - 1:    "1.0 MB",
		1 << 20:      "1.0 MB",
	} {
		if got := mb(n); got != want {
			t.Errorf("mb(%d) = %q, want %q", n, got, want)
		}
	}
}
