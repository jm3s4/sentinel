package feed

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTTY_Send(t *testing.T) {
	t.Parallel()

	t.Run("section message", func(t *testing.T) {
		t.Parallel()

		out := &bytes.Buffer{}
		sink := &TTY{out: out}

		msg := &Message{
			Type:  Section,
			Title: "Test Section",
		}

		response, aborted, err := sink.Send(msg)
		require.NoError(t, err)
		require.False(t, aborted)
		require.Empty(t, response)
		require.Equal(t, "● Test Section\n", out.String())
	})

	t.Run("info message", func(t *testing.T) {
		t.Parallel()

		out := &bytes.Buffer{}
		sink := &TTY{out: out}

		msg := &Message{
			Type: Info,
			Text: "Information text",
		}

		response, aborted, err := sink.Send(msg)
		require.NoError(t, err)
		require.False(t, aborted)
		require.Empty(t, response)
		require.Equal(t, "    Information text\n", out.String())
	})

	t.Run("error message", func(t *testing.T) {
		t.Parallel()

		out := &bytes.Buffer{}
		sink := &TTY{out: out}

		msg := &Message{
			Type: Error,
			Text: "Error occurred",
		}

		response, aborted, err := sink.Send(msg)
		require.NoError(t, err)
		require.False(t, aborted)
		require.Empty(t, response)
		require.Equal(t, "✗ Error occurred\n", out.String())
	})

	t.Run("success message", func(t *testing.T) {
		t.Parallel()

		out := &bytes.Buffer{}
		sink := &TTY{out: out}

		msg := &Message{
			Type: Success,
			Text: "Operation successful",
		}

		response, aborted, err := sink.Send(msg)
		require.NoError(t, err)
		require.False(t, aborted)
		require.Empty(t, response)
		require.Equal(t, "✓ Operation successful\n", out.String())
	})

	t.Run("progress message nil spec", func(t *testing.T) {
		t.Parallel()

		out := &bytes.Buffer{}
		sink := &TTY{out: out}

		msg := &Message{
			Type:     Progress,
			Progress: nil,
		}

		response, aborted, err := sink.Send(msg)
		require.NoError(t, err)
		require.False(t, aborted)
		require.Empty(t, response)
		require.Empty(t, out.String())
	})

	t.Run("progress message with spec", func(t *testing.T) {
		t.Parallel()

		out := &bytes.Buffer{}
		sink := &TTY{out: out}

		msg := &Message{
			Type: Progress,
			Progress: &ProgressSpec{
				Current: 5,
				Total:   10,
				Label:   "Processing",
			},
		}

		response, aborted, err := sink.Send(msg)
		require.NoError(t, err)
		require.False(t, aborted)
		require.Empty(t, response)

		output := out.String()
		require.Contains(t, output, "Processing")
		require.Contains(t, output, "█")
		require.Contains(t, output, "░")
		fmt.Println(output)
	})
}

func TestTTY_renderProgress(t *testing.T) {
	t.Parallel()

	t.Run("nil progress spec", func(t *testing.T) {
		t.Parallel()

		out := &bytes.Buffer{}
		sink := &TTY{out: out}

		sink.renderProgress(nil)
		require.Empty(t, out.String())
	})

	t.Run("zero total", func(t *testing.T) {
		t.Parallel()

		out := &bytes.Buffer{}
		sink := &TTY{out: out}

		sink.renderProgress(&ProgressSpec{
			Current: 5,
			Total:   0,
			Label:   "Test",
		})
		require.Empty(t, out.String())
	})

	t.Run("0% progress", func(t *testing.T) {
		t.Parallel()

		out := &bytes.Buffer{}
		sink := &TTY{out: out}

		sink.renderProgress(&ProgressSpec{
			Current: 0,
			Total:   10,
			Label:   "Starting",
		})

		output := out.String()
		require.Contains(t, output, "Starting")
		require.Contains(t, output, "░")
		require.NotContains(t, output, "█")
	})

	t.Run("50% progress", func(t *testing.T) {
		t.Parallel()

		out := &bytes.Buffer{}
		sink := &TTY{out: out}

		sink.renderProgress(&ProgressSpec{
			Current: 5,
			Total:   10,
			Label:   "Halfway",
		})

		output := out.String()
		require.Contains(t, output, "Halfway")

		filledCount := strings.Count(output, "█")
		emptyCount := strings.Count(output, "░")

		require.Equal(t, 16, filledCount)
		require.Equal(t, 16, emptyCount)
	})

	t.Run("100% progress", func(t *testing.T) {
		t.Parallel()

		out := &bytes.Buffer{}
		sink := &TTY{out: out}

		sink.renderProgress(&ProgressSpec{
			Current: 10,
			Total:   10,
			Label:   "Complete",
		})

		output := out.String()
		require.Contains(t, output, "Complete")
		require.NotContains(t, output, "░")

		filledCount := strings.Count(output, "█")
		require.Equal(t, 32, filledCount)
	})

	t.Run("over 100% progress clamped", func(t *testing.T) {
		t.Parallel()

		out := &bytes.Buffer{}
		sink := &TTY{out: out}

		sink.renderProgress(&ProgressSpec{
			Current: 15,
			Total:   10,
			Label:   "Overflow",
		})

		output := out.String()
		require.Contains(t, output, "Overflow")

		// should be clamped to 100% if there's overflow
		filledCount := strings.Count(output, "█")
		require.Equal(t, 32, filledCount)
	})
}

func TestSinkTTY_Close(t *testing.T) {
	t.Parallel()

	out := &bytes.Buffer{}
	sink := &TTY{out: out}

	err := sink.Close()
	require.NoError(t, err)
	require.Equal(t, "\n", out.String())
}
