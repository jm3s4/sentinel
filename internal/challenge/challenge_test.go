package challenge_test

import (
	"testing"

	"github.com/ju4n97/sentinel/internal/challenge"
	"github.com/ju4n97/sentinel/internal/config"
	"github.com/ju4n97/sentinel/internal/feed"
	"github.com/stretchr/testify/require"
)

type mockSink struct{}

func (m *mockSink) Send(msg *feed.Message) (string, bool, error) {
	return "", false, nil
}

func (m *mockSink) Close() error {
	return nil
}

func TestNew(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{}
	sink := &mockSink{}

	tests := []struct {
		name          string
		challengeType challenge.Type
		shouldError   bool
	}{
		{"RandomString challenge", challenge.RandomString, false},
		{"Cooldown challenge", challenge.Cooldown, false},
		{"Password challenge", challenge.Password, false},
		{"Email challenge", challenge.Email, false},
		{"TimeWindow challenge", challenge.TimeWindow, false},
		{"Justify challenge", challenge.Justify, false},
		{"Reminder challenge", challenge.Reminder, false},
		{"Math challenge", challenge.Math, false},
		{"RPS challenge", challenge.RPS, false},
		{"Chess challenge", challenge.Chess, false},
		{"Unknown challenge type", challenge.Type("unknown"), true},
		{"Empty challenge type", challenge.Type(""), true},
		{"Invalid challenge type", challenge.Type("invalid-type"), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			challenge, err := challenge.New(tt.challengeType, cfg, sink)

			if tt.shouldError {
				require.Error(t, err)
				require.Nil(t, challenge)
				require.Contains(t, err.Error(), "unknown challenge type")
			} else {
				require.NoError(t, err)
				require.NotNil(t, challenge)
			}
		})
	}
}

func TestNew_WithNilConfig(t *testing.T) {
	t.Parallel()

	sink := &mockSink{}

	// should not panic with nil config
	challenge, err := challenge.New(challenge.RandomString, nil, sink)
	require.NoError(t, err)
	require.NotNil(t, challenge)
}

func TestNew_WithNilSink(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{}

	// should not panic with nil sink
	challenge, err := challenge.New(challenge.RandomString, cfg, nil)
	require.NoError(t, err)
	require.NotNil(t, challenge)
}
