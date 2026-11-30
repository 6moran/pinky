package main

import "testing"

// TestBadFlag: a flag the command does not take is a usage error, 2, in
// every command, and the flag package says why once. `pinky app`,
// `pinky daemon`, `pinky mcp` and `pinky update` used to end it through
// main's catch-all instead, so the reason was printed twice and the status
// was 1, which a script reads as the command having run and failed rather
// than as a command line Pinky could not use. The flags end a command
// before it starts its work, so this starts no gateway and no update.
func TestBadFlag(t *testing.T) {
	for _, c := range []struct {
		name string
		run  func([]string) error
	}{
		{"app", runApp},
		{"daemon", runDaemon},
		{"mcp", runMCP},
		{"update", runUpdate},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := exitCode(c.run([]string{"--no-such-flag"})); got != 2 {
				t.Errorf("pinky %s --no-such-flag exits %d, want 2", c.name, got)
			}
		})
	}
}
