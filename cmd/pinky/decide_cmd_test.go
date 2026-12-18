package main

import "testing"

// TestDecideHelp: `pinky decide -h`, --help and help print the command's
// usage and end it successfully, as TestHelpIsNotAUsageError checks for the
// other commands. They ended 2 as a missing request and decision before.
func TestDecideHelp(t *testing.T) {
	for _, arg := range []string{"help", "-h", "-help", "--help"} {
		if got := exitCode(dispatch("decide", []string{arg})); got != 0 {
			t.Errorf("pinky decide %s: exit %d; want 0", arg, got)
		}
	}
}

// TestDecideWithoutHelpIsAnsweredAsBefore: without a word asking for help,
// decide is the same command as before.
func TestDecideWithoutHelpIsAnsweredAsBefore(t *testing.T) {
	for _, args := range [][]string{nil, {"need-1"}} {
		if got, want := exitCode(runDecideCommand(args)), exitCode(runDecide(args)); got != want {
			t.Errorf("pinky decide %q: exit %d; want %d", args, got, want)
		}
	}
}
