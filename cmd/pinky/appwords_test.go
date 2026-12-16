package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestAppRefusesWords: `pinky app` takes flags alone. A word it does not
// take is a usage error, 2, before the window or the log is opened, as it
// is for `pinky daemon`, `pinky mcp` and `pinky update`. Before this the
// word was ignored, and flag.Parse stopped there, so `pinky app now
// --verbose` dropped --verbose and started the window quietly.
func TestAppRefusesWords(t *testing.T) {
	// A Pinky home under a file, which no command can make: should runApp
	// get past the check, it fails at once instead of opening the app.
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PINKY_HOME", filepath.Join(file, "h"))
	for _, args := range [][]string{
		{"--background", "now"},
		{"--background", "now", "--verbose"},
	} {
		if got := exitCode(runApp(args)); got != 2 {
			t.Errorf("pinky app %q exits %d, want 2", args, got)
		}
	}
}
