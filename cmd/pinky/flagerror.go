package main

import (
	"errors"
	"flag"
)

// flagError ends a command whose flags the flag package would not read.
// The package has already said why, with the command's usage; main
// printing the error again would say it twice. A flag the command does
// not take is a usage error, 2, as `pinky task` ends one, so a script can
// tell the command line it got wrong from a command that ran and failed.
func flagError(err error) error {
	if errors.Is(err, flag.ErrHelp) {
		return err
	}
	return &exitError{code: 2}
}
