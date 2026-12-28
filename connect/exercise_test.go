package connect_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/twindebank/garmin-settings/connect"
)

func TestReadExercises(t *testing.T) {
	t.Run("lists exercises by category and name", func(t *testing.T) {
		httpClient := &http.Client{Transport: cannedReply{status: http.StatusOK, body: `{"categories":{
			"SQUAT":{"exercises":{"GOBLET_SQUAT":{"primaryMuscles":["QUADS"],"secondaryMuscles":["GLUTES"]}}},
			"CURL":{"exercises":{"HAMMER_CURL":{"primaryMuscles":["BICEPS"]}}}}}`}}

		exercises, err := connect.ReadExercises(context.Background(), httpClient)

		require.NoError(t, err)
		require.Equal(t, []connect.Exercise{
			{Category: "CURL", Name: "HAMMER_CURL", PrimaryMuscles: []string{"BICEPS"}},
			{Category: "SQUAT", Name: "GOBLET_SQUAT", PrimaryMuscles: []string{"QUADS"}, SecondaryMuscles: []string{"GLUTES"}},
		}, exercises)
	})

	t.Run("reports a list it cannot read", func(t *testing.T) {
		httpClient := &http.Client{Transport: cannedReply{status: http.StatusOK, body: `{"groups":{}}`}}

		_, err := connect.ReadExercises(context.Background(), httpClient)

		require.EqualError(t, err, "read Garmin's exercises: the list is empty, so its format may have changed")
	})

	t.Run("reports a failed fetch", func(t *testing.T) {
		httpClient := &http.Client{Transport: cannedReply{status: http.StatusBadGateway}}

		_, err := connect.ReadExercises(context.Background(), httpClient)

		require.EqualError(t, err, "read Garmin's exercises: HTTP 502")
	})
}

func TestCheckExercises(t *testing.T) {
	known := []connect.Exercise{{Category: "SQUAT", Name: "GOBLET_SQUAT"}}

	t.Run("accepts known exercises, a bare category and steps without one", func(t *testing.T) {
		steps := []connect.Step{{Kind: connect.StepRepeat, Steps: []connect.Step{
			{Category: "SQUAT", Exercise: "GOBLET_SQUAT"}, {Category: "SQUAT"}, {Kind: connect.StepRest},
		}}}

		require.NoError(t, connect.CheckExercises(steps, known))
	})

	t.Run("names every unknown exercise, inside repeats too", func(t *testing.T) {
		steps := []connect.Step{
			{Category: "SQUAT", Exercise: "NOPE"},
			{Kind: connect.StepRepeat, Steps: []connect.Step{{Category: "CURL", Exercise: "GOBLET_SQUAT"}}},
		}

		require.EqualError(t, connect.CheckExercises(steps, known),
			"Garmin has no exercise NOPE in SQUAT\nGarmin has no exercise GOBLET_SQUAT in CURL")
	})
}

// --- helpers ---

type cannedReply struct {
	status int
	body   string
}

func (c cannedReply) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: c.status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(c.body))}, nil
}
