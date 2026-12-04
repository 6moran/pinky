package main

import "testing"

// TestVersionTakesNothing: `pinky version` prints the version and does
// nothing else, so a word or a flag it does not take is a usage error, 2,
// as in `pinky quit`, and `-h` says what the command does rather than
// printing the version as it did.
func TestVersionTakesNothing(t *testing.T) {
	if got := exitCode(runVersion(nil)); got != 0 {
		t.Errorf("pinky version exits %d, want 0", got)
	}
	if got := exitCode(runVersion([]string{"-h"})); got != 0 {
		t.Errorf("pinky version -h exits %d, want 0", got)
	}
	for _, c := range []struct {
		name string
		args []string
	}{
		{"a word", []string{"now"}},
		{"a flag", []string{"--check"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := exitCode(runVersion(c.args)); got != 2 {
				t.Errorf("pinky version %v exits %d, want 2", c.args, got)
			}
		})
	}
}

// TestNeedsTakesNothing: `pinky needs` takes no command line, and used to
// drop one on the floor: with a gateway running, `pinky needs --bogus` and
// `pinky needs foo` listed the needs and quit 0. Both end as a usage
// error, 2, before the gateway is looked for, so neither needs one.
func TestNeedsTakesNothing(t *testing.T) {
	if got := exitCode(runNeeds([]string{"-h"})); got != 0 {
		t.Errorf("pinky needs -h exits %d, want 0", got)
	}
	for _, c := range []struct {
		name string
		args []string
	}{
		{"a word", []string{"now"}},
		{"a flag", []string{"--json"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := exitCode(runNeeds(c.args)); got != 2 {
				t.Errorf("pinky needs %v exits %d, want 2", c.args, got)
			}
		})
	}
}
