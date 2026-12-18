package main

import (
	"fmt"
	"os"
)

// decideUsage is what `pinky decide -h`, --help and help print.
const decideUsage = `Usage: pinkyctl decide <need-id> allow|allow_task|allow_always|deny|take_over [note]

Answers a need Pinky is waiting on, by its need id, as the app's panel does:
allow, allow_task, allow_always, deny or take_over, then an optional note for
the agent. A development aid: the gateway accepts it only when it runs fake
phones, and real approvals happen in the app.
`

// runDecideCommand runs `pinky decide`. Its -h, --help and help print what
// the command does and end it successfully, as the other commands do;
// before, they were taken as a missing request and decision, and ended 2.
func runDecideCommand(args []string) error {
	if len(args) == 1 {
		switch args[0] {
		case "help", "-h", "-help", "--help":
			fmt.Fprint(os.Stderr, decideUsage)
			return nil
		}
	}
	return runDecide(args)
}
