package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
)

func TestNewCallsignAccepts(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		raw            string
		wantDisplay    string
		wantNormalized string
	}{
		{
			name:           "keeps the letter case it was given",
			raw:            "ChiLLgUy",
			wantDisplay:    "ChiLLgUy",
			wantNormalized: "chillguy",
		},
		{
			name:           "trims the edges and collapses interior spaces",
			raw:            "  Дядя   Ваня  ",
			wantDisplay:    "Дядя Ваня",
			wantNormalized: "дядя ваня",
		},
		{
			name:           "folds case for cyrillic too",
			raw:            "БАРМАЛЕЙ",
			wantDisplay:    "БАРМАЛЕЙ",
			wantNormalized: "бармалей",
		},
		{
			name:           "allows digits alongside letters",
			raw:            "Барс-17",
			wantDisplay:    "Барс-17",
			wantNormalized: "барс-17",
		},
		{
			name:           "plain cyrillic passes untouched",
			raw:            "Барс",
			wantDisplay:    "Барс",
			wantNormalized: "барс",
		},
		{
			name:           "plain latin passes untouched",
			raw:            "Bars",
			wantDisplay:    "Bars",
			wantNormalized: "bars",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			callsign, err := model.NewCallsign(test.raw)

			require.NoError(t, err)
			assert.Equal(t, test.wantDisplay, callsign.Display())
			assert.Equal(t, test.wantNormalized, callsign.Normalized())
			assert.False(t, callsign.IsZero())
		})
	}
}

func TestNewCallsignRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		raw     string
		wantErr error
	}{
		{
			name:    "empty input",
			raw:     "",
			wantErr: model.ErrInvalidCallsign,
		},
		{
			name:    "spaces only",
			raw:     "   ",
			wantErr: model.ErrInvalidCallsign,
		},
		{
			name:    "control characters",
			raw:     "Барс\a",
			wantErr: model.ErrInvalidCallsign,
		},
		{
			name:    "latin letter hidden inside cyrillic",
			raw:     "Бapc",
			wantErr: model.ErrMixedScriptCallsign,
		},
		{
			name:    "cyrillic letter hidden inside latin",
			raw:     "Ваrs",
			wantErr: model.ErrMixedScriptCallsign,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			callsign, err := model.NewCallsign(test.raw)

			require.ErrorIs(t, err, test.wantErr)
			assert.True(t, callsign.IsZero())
		})
	}
}

func TestCallsignsDifferingOnlyInCaseShareOneKey(t *testing.T) {
	t.Parallel()

	first, err := model.NewCallsign("Бармалей")
	require.NoError(t, err)

	second, err := model.NewCallsign("бАрМаЛеЙ")
	require.NoError(t, err)

	assert.Equal(t, first.Normalized(), second.Normalized())
	assert.NotEqual(t, first.Display(), second.Display())
}

func TestZeroCallsignHoldsNothing(t *testing.T) {
	t.Parallel()

	var callsign model.Callsign

	assert.True(t, callsign.IsZero())
	assert.Empty(t, callsign.Display())
	assert.Empty(t, callsign.Normalized())
}

func TestRestoreCallsignSkipsDerivation(t *testing.T) {
	t.Parallel()

	// A value the current rules would refuse must still be readable once stored.
	callsign := model.RestoreCallsign("Бapc", "бapc")

	assert.Equal(t, "Бapc", callsign.Display())
	assert.Equal(t, "бapc", callsign.Normalized())
	assert.False(t, callsign.IsZero())
}
