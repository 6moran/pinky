package gateway

import "testing"

// TestSizeTextRoundsUpToTheNextUnit checks that a traffic size whose
// rounded number would reach 1024 of its unit is shown in the next unit.
func TestSizeTextRoundsUpToTheNextUnit(t *testing.T) {
	for n, want := range map[int64]string{
		1023:               "1023 B",
		1024:               "1.0 KB",
		1024*1024 - 1:      "1.0 MB",
		1024*1024*1024 - 1: "1.0 GB",
		1024 * 1024 * 1024: "1.0 GB",
	} {
		if got := sizeText(n); got != want {
			t.Errorf("sizeText(%d) = %q, want %q", n, got, want)
		}
	}
}
