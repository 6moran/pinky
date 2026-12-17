package rppair

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// brief shortens a message a phone sent to 300 bytes for an error. The cut
// has to land between characters: a phone whose words are in Chinese sends
// three-byte characters, and cutting one in half leaves the error text the
// person reads (ios/core/pair.go sends it to the app) with broken bytes.
func TestBriefKeepsCharactersWhole(t *testing.T) {
	msg := map[string]any{"pairingRejectedWithError": map[string]any{
		"reason": "error: " + strings.Repeat("配对失败", 30),
	}}
	got := brief(msg)
	if !utf8.ValidString(got) {
		t.Fatalf("brief cut a character in half: %q", got)
	}
	if len(got) > 300+len("…") {
		t.Errorf("brief = %d bytes, want at most 300 plus the ellipsis", len(got))
	}
	if !strings.HasSuffix(got, "…") {
		t.Errorf("brief = %q, want it shortened with an ellipsis", got)
	}

	long := brief(map[string]any{"reason": strings.Repeat("a", 400)})
	if len(long) != 303 || !strings.HasSuffix(long, "…") {
		t.Errorf("an ASCII message: brief = %d bytes, want 303 ending in an ellipsis", len(long))
	}
	if s := brief(map[string]any{"ok": true}); s != `{"ok":true}` {
		t.Errorf("a short message: brief = %q, want it unchanged", s)
	}
}
