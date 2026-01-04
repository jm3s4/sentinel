package feed_test

import (
	"testing"

	"github.com/gkampitakis/go-snaps/snaps"
	"github.com/ju4n97/sentinel/internal/feed"
	"github.com/stretchr/testify/require"
)

func TestMessage(t *testing.T) {
	t.Parallel()

	t.Run("basic message", func(t *testing.T) {
		t.Parallel()

		msg := &feed.Message{
			Type:  feed.Info,
			Title: "Test Title",
			Text:  "Test Text",
		}

		require.Equal(t, feed.Info, msg.Type)
		require.Equal(t, "Test Title", msg.Title)
		require.Equal(t, "Test Text", msg.Text)
		require.Nil(t, msg.Prompt)
		require.Nil(t, msg.Progress)
		require.Nil(t, msg.Meta)
	})

	t.Run("message with prompt", func(t *testing.T) {
		t.Parallel()

		msg := &feed.Message{
			Type: feed.Prompt,
			Prompt: &feed.PromptSpec{
				Label:     "Enter value:",
				Secret:    true,
				MinLength: 8,
				MaxLength: 32,
			},
		}

		require.Equal(t, feed.Prompt, msg.Type)
		require.NotNil(t, msg.Prompt)
		require.Equal(t, "Enter value:", msg.Prompt.Label)
		require.True(t, msg.Prompt.Secret)
		require.Equal(t, 8, msg.Prompt.MinLength)
		require.Equal(t, 32, msg.Prompt.MaxLength)
	})

	t.Run("message with progress", func(t *testing.T) {
		t.Parallel()

		msg := &feed.Message{
			Type: feed.Progress,
			Progress: &feed.ProgressSpec{
				Current: 5,
				Total:   10,
				Label:   "Processing...",
			},
		}

		require.Equal(t, feed.Progress, msg.Type)
		require.NotNil(t, msg.Progress)
		require.Equal(t, 5, msg.Progress.Current)
		require.Equal(t, 10, msg.Progress.Total)
		require.Equal(t, "Processing...", msg.Progress.Label)
	})

	t.Run("message with metadata", func(t *testing.T) {
		t.Parallel()

		msg := &feed.Message{
			Type: feed.Info,
			Meta: map[string]string{
				"key1": "value1",
				"key2": "value2",
			},
		}

		require.Equal(t, feed.Info, msg.Type)
		require.Equal(t, 2, len(msg.Meta))
		require.Equal(t, "value1", msg.Meta["key1"])
		require.Equal(t, "value2", msg.Meta["key2"])
	})
}

func TestPromptSpec(t *testing.T) {
	t.Parallel()

	t.Run("standard prompt", func(t *testing.T) {
		t.Parallel()

		prompt := &feed.PromptSpec{
			Label:     "Username:",
			Secret:    false,
			Multiline: false,
			MinLength: 3,
			MaxLength: 20,
		}

		require.Equal(t, "Username:", prompt.Label)
		require.False(t, prompt.Secret)
		require.False(t, prompt.Multiline)
		require.Equal(t, 3, prompt.MinLength)
		require.Equal(t, 20, prompt.MaxLength)
	})

	t.Run("password prompt", func(t *testing.T) {
		t.Parallel()

		prompt := &feed.PromptSpec{
			Label:     "Password:",
			Secret:    true,
			MinLength: 8,
		}

		require.Equal(t, "Password:", prompt.Label)
		require.True(t, prompt.Secret)
		require.Equal(t, 8, prompt.MinLength)
	})

	t.Run("multiline prompt", func(t *testing.T) {
		t.Parallel()

		prompt := &feed.PromptSpec{
			Label:     "Justification:",
			Multiline: true,
			MinLength: 100,
			MaxLength: 500,
		}

		require.Equal(t, "Justification:", prompt.Label)
		require.True(t, prompt.Multiline)
		require.Equal(t, 100, prompt.MinLength)
		require.Equal(t, 500, prompt.MaxLength)
	})
}

func TestProgressSpec(t *testing.T) {
	t.Parallel()

	t.Run("progress at start", func(t *testing.T) {
		t.Parallel()

		progress := &feed.ProgressSpec{
			Current: 0,
			Total:   100,
			Label:   "Starting...",
		}

		require.Equal(t, 0, progress.Current)
		require.Equal(t, 100, progress.Total)
		require.Equal(t, "Starting...", progress.Label)
	})

	t.Run("progress halfway", func(t *testing.T) {
		t.Parallel()

		progress := &feed.ProgressSpec{
			Current: 50,
			Total:   100,
			Label:   "50% complete",
		}

		require.Equal(t, 50, progress.Current)
		require.Equal(t, 100, progress.Total)
		require.Equal(t, "50% complete", progress.Label)
	})

	t.Run("progress complete", func(t *testing.T) {
		t.Parallel()

		progress := &feed.ProgressSpec{
			Current: 100,
			Total:   100,
			Label:   "Done!",
		}

		require.Equal(t, progress.Current, progress.Total)
		require.Equal(t, "Done!", progress.Label)
	})
}

func TestMessageSnapshot(t *testing.T) {
	msg := &feed.Message{
		Type:  feed.Section,
		Title: "Blocking websites",
		Text:  "Starting block operation",
		Prompt: &feed.PromptSpec{
			Label:     "Username:",
			Secret:    false,
			Multiline: false,
			MinLength: 3,
			MaxLength: 20,
		},
		Progress: &feed.ProgressSpec{
			Current: 5,
			Total:   10,
			Label:   "Processing...",
		},
		Meta: map[string]string{
			"operation": "block",
			"count":     "5",
		},
	}

	snaps.MatchSnapshot(t, msg)
}
