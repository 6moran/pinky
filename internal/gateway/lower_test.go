package gateway

import "testing"

// TestLowerKeepsTheFirstCharacter: lower lowercases the first character of a
// step, whatever its width. It cut the first byte before, which turns 你, Ä or
// 🚀 into text no one can read.
func TestLowerKeepsTheFirstCharacter(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"", ""},
		{"Set the appearance to dark", "set the appearance to dark"},
		{"Set the location to Tokyo", "set the location to Tokyo"},
		{"Put the screen's rotation back to portrait", "put the screen's rotation back to portrait"},
		{"你好", "你好"},
		{"Änderung", "änderung"},
		{"🚀 Launch", "🚀 Launch"},
		{"Écran", "écran"},
	} {
		if got := lower(c.in); got != c.want {
			t.Errorf("lower(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
