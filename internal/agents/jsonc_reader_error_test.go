package agents

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// TestJSONReaderErrorLocation covers the mistakes the parser passes to the
// JSON reader, which include anything inside a literal or a number. Their
// error says where it stopped like every other one.
func TestJSONReaderErrorLocation(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{"a short true literal", `{"a": tru}`, "1:10"},
		{"a literal on a later line", "{\n  \"name\": tru\n}", "2:14"},
		{"a short null literal", `{"a": nul}`, "1:10"},
		{"a literal in a list", `{"a": [1, tru]}`, "1:14"},
		{"an exponent with no digits", `{"a": 1e}`, "1:9"},
		{"a leading zero", `{"a": 01}`, "1:8"},
		{"a non-ASCII key", `{"名": tru}`, "1:10"},
		{"after a byte order mark", "\xef\xbb\xbf{\"a\": tru}", "1:10"},
	}
	for _, tc := range cases {
		_, err := readJSONC([]byte(tc.src))
		var nj *errNotJSON
		if !errors.As(err, &nj) {
			t.Fatalf("%s: got %v, want *errNotJSON", tc.name, err)
		}
		if got := fmt.Sprintf("%d:%d", nj.line, nj.col); got != tc.want {
			t.Errorf("%s: located at %s, want %s (%v)", tc.name, got, tc.want, err)
		}
		if nj.line == 0 || !strings.HasPrefix(err.Error(), "not valid JSON at line ") {
			t.Errorf("%s: error has no place: %q", tc.name, err.Error())
		}
	}
}
