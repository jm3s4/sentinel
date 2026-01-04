package feed

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

// TTY implements a Sink for POSIX-style terminals.
type TTY struct {
	in  *bufio.Reader
	out io.Writer
}

// NewTTY returns a new Sink instance.
func NewTTY() *TTY {
	return &TTY{
		in:  bufio.NewReader(os.Stdin),
		out: os.Stdout,
	}
}

// Send implements [Sink] for TTY.
func (s *TTY) Send(msg *Message) (response string, aborted bool, err error) {
	switch msg.Type {
	case Section:
		fmt.Fprintf(s.out, "● %s\n", msg.Title)

	case Info:
		fmt.Fprintf(s.out, "    %s\n", msg.Text)

	case Error:
		fmt.Fprintf(s.out, "✗ %s\n", msg.Text)

	case Success:
		fmt.Fprintf(s.out, "✓ %s\n", msg.Text)

	case Progress:
		s.renderProgress(msg.Progress)

	case Prompt:
		return s.prompt(msg.Prompt)
	}

	return "", false, nil
}

// Close implements [Sink] for TTY.
func (s *TTY) Close() error {
	fmt.Fprintln(s.out)
	return nil
}

// prompt prints the prompt message and either reads a secret or unsecret string
// from the user. It checks for constraints and returns an error if they're not met.
func (s *TTY) prompt(p *PromptSpec) (string, bool, error) {
	fmt.Fprint(s.out, p.Label+" ")

	var input string
	var err error

	if p.Secret {
		bytes, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(s.out)
		if err != nil {
			return "", false, err
		}
		input = string(bytes)
	} else {
		input, err = s.in.ReadString('\n')
		if err != nil {
			return "", false, err
		}
		input = strings.TrimSpace(input)
	}

	if p.MinLength > 0 && len(input) < p.MinLength {
		fmt.Fprintf(s.out, "✗ input too short (minimum %d characters)\n", p.MinLength)
		return "", false, fmt.Errorf("input too short")
	}

	if p.MaxLength > 0 && len(input) > p.MaxLength {
		fmt.Fprintf(s.out, "✗ input too long (maximum %d characters)\n", p.MaxLength)
		return "", false, fmt.Errorf("input too long")
	}

	return input, false, nil
}

// renderProgress renders a progress bar based on the given ProgressSpec.
//
// It does not render anything if the ProgressSpec is nil or if the Total is 0.
//
// The progress bar is drawn as a string of "█" characters for the filled portion
// and "░" characters for the unfilled portion, with a width of 32 characters.
// The label from the ProgressSpec is printed before the progress bar.
// The progress bar is printed with a carriage return so that it overwrites the previous
// line on subsequent calls, giving the illusion of a dynamic progress bar.
func (s *TTY) renderProgress(p *ProgressSpec) {
	if p == nil || p.Total == 0 {
		return
	}

	const width = 32
	filled := min(int(float64(p.Current)/float64(p.Total)*float64(width)), width)

	bar := strings.Repeat("█", filled) + strings.Repeat("░", width-filled)

	fmt.Fprintf(
		s.out,
		"\r    %s [%s]",
		p.Label,
		bar,
	)
}

var _ Sink = (*TTY)(nil)
