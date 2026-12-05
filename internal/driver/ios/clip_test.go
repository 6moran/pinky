package ios

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/danielpaulus/go-ios/ios/ostrace"
)

// A cut at a byte count must not land inside a character: log lines, crash
// summaries and the phone's replies are not all ASCII, and half a character
// is what the agent then reads.
func TestACutTextKeepsWholeCharacters(t *testing.T) {
	zh := strings.Repeat("中", 6000)

	l := entryLine(ostrace.LogEntry{Message: zh})
	if !utf8.ValidString(l.Text) {
		t.Errorf("a log line cut at %d bytes ends in half a character: %q", logTextMax, lastBytes(l.Text))
	}
	if len(l.Text) > logTextMax+len("…") {
		t.Errorf("a log line kept %d bytes, more than %d", len(l.Text), logTextMax)
	}

	if s := oneLine("a"+strings.Repeat("中", 200), crashSummaryMax); !utf8.ValidString(s) {
		t.Errorf("a crash summary cut at %d bytes ends in half a character: %q", crashSummaryMax, lastBytes(s))
	}

	if r := shortReply(map[string]any{"k": strings.Repeat("中", 300)}); !utf8.ValidString(r) {
		t.Errorf("a reply cut at 400 bytes ends in half a character: %q", lastBytes(r))
	}

	// ASCII is cut where it was, and text that fits is left alone.
	if got, want := oneLine(strings.Repeat("x", 400), 300), strings.Repeat("x", 300)+"…"; got != want {
		t.Errorf("an ASCII summary is cut as %q, not %q", got, want)
	}
	if got, want := oneLine(strings.Repeat("x", 300), 300), strings.Repeat("x", 300); got != want {
		t.Errorf("a summary that fits is cut as %q, not %q", got, want)
	}
}

// lastBytes is the end of s, for a failure message.
func lastBytes(s string) string {
	if len(s) < 16 {
		return s
	}
	return s[len(s)-16:]
}
