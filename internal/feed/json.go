package feed

import (
	"encoding/json"
	"os"
)

// JSON implements a Sink for JSON-encoded messages.
type JSON struct {
	encoder *json.Encoder
	decoder *json.Decoder
}

// NewJSON returns a new Sink instance.
func NewJSON() *JSON {
	return &JSON{
		encoder: json.NewEncoder(os.Stdout),
		decoder: json.NewDecoder(os.Stdin),
	}
}

// Send implements [Sink] for JSON.
func (s *JSON) Send(msg *Message) (response string, aborted bool, err error) {
	if err := s.encoder.Encode(msg); err != nil {
		return "", false, err
	}

	if msg.Type != Prompt {
		return "", false, nil
	}

	var reply struct {
		Value string `json:"value"`
	}

	if err := s.decoder.Decode(&reply); err != nil {
		return "", false, err
	}

	return reply.Value, false, nil
}

// Close implements [Sink] for JSON.
func (s *JSON) Close() error {
	return nil
}

var _ Sink = (*JSON)(nil)
