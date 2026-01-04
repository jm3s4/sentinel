package feed

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestJSON_Send(t *testing.T) {
	t.Parallel()

	t.Run("non-prompt message", func(t *testing.T) {
		t.Parallel()

		out := &bytes.Buffer{}
		sink := &JSON{encoder: json.NewEncoder(out)}

		msg := &Message{
			Type: Info,
			Text: "Test info",
		}

		response, aborted, err := sink.Send(msg)
		require.NoError(t, err)
		require.False(t, aborted)
		require.Empty(t, response)

		var decoded Message
		err = json.Unmarshal(out.Bytes(), &decoded)
		require.NoError(t, err)
		require.Equal(t, Info, decoded.Type)
		require.Equal(t, "Test info", decoded.Text)
	})

	t.Run("prompt message with response", func(t *testing.T) {
		t.Parallel()

		out := &bytes.Buffer{}
		in := bytes.NewBufferString(`{"value":"test response"}`)

		sink := &JSON{
			encoder: json.NewEncoder(out),
			decoder: json.NewDecoder(in),
		}

		msg := &Message{
			Type: Prompt,
			Prompt: &PromptSpec{
				Label: "Enter value:",
			},
		}

		response, aborted, err := sink.Send(msg)
		require.NoError(t, err)
		require.False(t, aborted)
		require.Equal(t, "test response", response)
	})

	t.Run("section message", func(t *testing.T) {
		t.Parallel()

		out := &bytes.Buffer{}
		sink := &JSON{encoder: json.NewEncoder(out)}

		msg := &Message{
			Type:  Section,
			Title: "New Section",
		}

		_, _, err := sink.Send(msg)
		require.NoError(t, err)

		var decoded Message
		err = json.Unmarshal(out.Bytes(), &decoded)
		require.NoError(t, err)
		require.Equal(t, Section, decoded.Type)
		require.Equal(t, "New Section", decoded.Title)
	})

	t.Run("progress message with spec", func(t *testing.T) {
		t.Parallel()

		out := &bytes.Buffer{}
		sink := &JSON{encoder: json.NewEncoder(out)}

		msg := &Message{
			Type: Progress,
			Progress: &ProgressSpec{
				Current: 7,
				Total:   10,
				Label:   "Almost done",
			},
		}

		_, _, err := sink.Send(msg)
		require.NoError(t, err)

		var decoded Message
		err = json.Unmarshal(out.Bytes(), &decoded)
		require.NoError(t, err)
		require.Equal(t, Progress, decoded.Type)
		require.NotNil(t, decoded.Progress)
		require.Equal(t, 7, decoded.Progress.Current)
		require.Equal(t, 10, decoded.Progress.Total)
		require.Equal(t, "Almost done", decoded.Progress.Label)
	})
}

func TestJSON_Close(t *testing.T) {
	t.Parallel()

	sink := &JSON{
		encoder: json.NewEncoder(&bytes.Buffer{}),
	}

	err := sink.Close()
	require.NoError(t, err)
}
