package connect_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/twindebank/garmin-settings/connect"
)

func TestEndpoint_CallEffect(t *testing.T) {
	tests := []struct {
		name     string
		endpoint connect.EndpointName
		body     string
		expected connect.Effect
	}{
		{"renaming a workout", "workouts.update", `{"workoutName":"New"}`, connect.EffectChange},
		{"replacing a workout's steps", "workouts.update", `{"workoutSegments":[]}`, connect.EffectErase},
		{"replacing them under another case", "workouts.update", `{"WorkoutSegments":[]}`, connect.EffectErase},
		{"writing a sleep note", "sleep.set_note", `{"userNote":"Text"}`, connect.EffectChange},
		{"blanking a sleep note", "sleep.set_note", `{"userNote":" "}`, connect.EffectErase},
		{"leaving out a calendar note's text", "calendar.update_note", `{"noteName":"Title"}`, connect.EffectErase},
		{"saying how an activity felt", "activity.update", `{"summaryDTO":{"directWorkoutFeel":75}}`, connect.EffectChange},
		{"replacing an activity's distance", "activity.update", `{"summaryDTO":{"distance":1}}`, connect.EffectErase},
		{"deleting", "workouts.delete", ``, connect.EffectErase},
		{"reading", "badges.earned", ``, connect.EffectRead},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			endpoint, err := connect.Find(test.endpoint)
			require.NoError(t, err)

			require.Equal(t, test.expected, endpoint.CallEffect(json.RawMessage(test.body)))
		})
	}
}
