package ioflow

import (
	"os"

	"golang.org/x/term"
)

// Select returns an appropriate Sink based on runtime context.
//
// If stdout is a terminal, a TTY sink is used.
// Otherwise, a JSON sink is selected for machine consumption.
func Select() Sink {
	if term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd())) {
		return NewTTY()
	}

	return NewJSON()
}
