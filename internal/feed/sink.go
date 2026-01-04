package feed

import (
	"os"

	"golang.org/x/term"
)

// Sink receives Messages and presents them to a human or external system.
//
// Implementations may render to a terminal, encode as JSON, or forward
// messages to another process.
//
// Send may block while waiting for user input.
type Sink interface {
	// Send delivers a Message.
	//
	// If the Message includes a PromptSpec, Send returns the user response.
	// aborted is true if the interaction was cancelled (e.g. Ctrl+C).
	Send(msg *Message) (response string, aborted bool, err error)

	// Close finalizes the interaction.
	Close() error
}

// DefaultSink returns an appropriate Sink based on runtime context.
// If stdout is a terminal, a TTY sink is used. Otherwise, a JSON sink is used.
func DefaultSink() Sink {
	if term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd())) {
		return NewTTY()
	}

	return NewJSON()
}
