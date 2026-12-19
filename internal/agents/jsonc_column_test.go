package agents

import "testing"

func TestJSONErrorColumnCountsCharacters(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"ASCII, one line", `{"name" 1}`, "not valid JSON at line 1, column 9: expected a colon"},
		{"Chinese key, one line", `{"名字" 1}`, "not valid JSON at line 1, column 7: expected a colon"},
		{"Chinese key, second line", "{\n  \"坏\" 2\n}", "not valid JSON at line 2, column 7: expected a colon"},
		{"after a byte order mark", "\xef\xbb\xbf{\"名字\" 1}", "not valid JSON at line 1, column 7: expected a colon"},
	}
	for _, tc := range cases {
		_, err := readJSONC([]byte(tc.in))
		if err == nil || err.Error() != tc.want {
			t.Errorf("%s:\n got  %v\n want %s", tc.name, err, tc.want)
		}
	}
}
