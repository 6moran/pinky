package ios

import "unicode/utf8"

// clip returns s cut to at most max bytes, with "…" after it when it was
// longer, and never inside a character: what the phone says, and what the
// agent reads of it, is not all ASCII.
func clip(s string, max int) string {
	if len(s) <= max {
		return s
	}
	for max > 0 && !utf8.RuneStart(s[max]) {
		max--
	}
	return s[:max] + "…"
}
