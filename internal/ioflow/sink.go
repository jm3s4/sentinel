package ioflow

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
