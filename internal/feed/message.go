package feed

// Type describes the semantic meaning of a Message.
type Type string

const (
	// Section introduces a new logical block (e.g. "cooldown challenge").
	Section Type = "section"

	// Info displays contextual information.
	Info Type = "info"

	// Prompt requests user input.
	Prompt Type = "prompt"

	// Progress reports ongoing work or waiting.
	Progress Type = "progress"

	// Error reports a failure that prevents continuation.
	Error Type = "error"

	// Success reports successful completion of a step or flow.
	Success Type = "success"
)

// Message is a structured unit of interaction emitted by Sentinel.
//
// A Message describes what should be communicated, not how it is shown.
// Rendering is handled by a Sink (e.g. TTY, JSON, TUI).
type Message struct {
	Type  Type
	Title string
	Text  string

	Prompt   *PromptSpec
	Progress *ProgressSpec
	Meta     map[string]string
}

// PromptSpec defines how input should be collected from the user.
type PromptSpec struct {
	// Label is shown to the user (e.g. "Enter password:").
	Label string

	// Secret hides input (for passwords or codes).
	Secret bool

	// Multiline allows multiple lines of input.
	Multiline bool

	// MinLength enforces a minimum number of characters.
	MinLength int

	// MaxLength enforces a maximum number of characters.
	MaxLength int
}

// ProgressSpec represents progress toward completion.
type ProgressSpec struct {
	// Current is the number of completed steps.
	Current int

	// Total is the total number of steps.
	Total int

	// Label is a human-readable description (e.g. "9 minutes remaining").
	Label string
}
