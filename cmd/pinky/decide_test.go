package main

import (
	"strings"
	"testing"
)

// TestDecideRefusesAWordThatIsNotADecision: a decision `pinky decide` does
// not take is a usage error, and it is refused before the gateway is looked
// for. As it was, `pinky decide need-1 denny` read as "no gateway running",
// and with a gateway as its "unknown decision", which names no word to pick.
func TestDecideRefusesAWordThatIsNotADecision(t *testing.T) {
	err := runDecide([]string{"need-1", "denny"})
	if err == nil {
		t.Fatal("a word that is not a decision was taken")
	}
	if got := exitCode(err); got != 2 {
		t.Errorf("exit status %d, want 2: %v", got, err)
	}
	for _, want := range []string{`"denny" is not a decision`, "take_over"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not say %q", err, want)
		}
	}
}

// TestDecideNeedsARequestAndADecision: too few words is a usage error too,
// and quits 2 as the other commands' do, not 1.
func TestDecideNeedsARequestAndADecision(t *testing.T) {
	for _, args := range [][]string{nil, {"need-1"}} {
		if got := exitCode(runDecide(args)); got != 2 {
			t.Errorf("pinky decide %q: exit status %d, want 2", args, got)
		}
	}
}
