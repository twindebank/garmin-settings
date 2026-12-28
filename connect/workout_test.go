package connect_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/twindebank/garmin-settings/connect"
)

func TestClient_CreateWorkout(t *testing.T) {
	t.Run("numbers steps across a repeat and writes each target", func(t *testing.T) {
		client, server := newClient(t, map[string]string{"POST /workout-service/workout": `{"workoutId":3,"workoutName":"Intervals"}`})

		saved, err := client.CreateWorkout(context.Background(), connect.Workout{
			Name: "Intervals", Sport: connect.WorkoutRunning,
			Steps: []connect.Step{
				{Kind: connect.StepWarmup, Seconds: 600, HeartRateZone: 2},
				{Kind: connect.StepRepeat, Times: 3, Steps: []connect.Step{
					{Kind: connect.StepInterval, Metres: 1000, Pace: &connect.PaceRange{Fast: "4:00", Slow: "5:00"}},
					{Kind: connect.StepRest, Seconds: 60},
				}},
				{Kind: connect.StepCooldown},
			},
		})

		require.NoError(t, err)
		require.Equal(t, connect.SavedWorkout{ID: 3, Name: "Intervals"}, saved)
		require.JSONEq(t, `{
			"workoutName":"Intervals","description":"","sportType":{"sportTypeId":1,"sportTypeKey":"running"},
			"workoutSegments":[{"segmentOrder":1,"sportType":{"sportTypeId":1,"sportTypeKey":"running"},"workoutSteps":[
				{"type":"ExecutableStepDTO","stepOrder":1,"childStepId":null,"description":"",
				 "stepType":{"stepTypeId":1,"stepTypeKey":"warmup"},
				 "endCondition":{"conditionTypeId":2,"conditionTypeKey":"time"},"endConditionValue":600,
				 "targetType":{"workoutTargetTypeId":4,"workoutTargetTypeKey":"heart.rate.zone"},"zoneNumber":2},
				{"type":"RepeatGroupDTO","stepOrder":2,"childStepId":1,"numberOfIterations":3,
				 "stepType":{"stepTypeId":6,"stepTypeKey":"repeat"},
				 "endCondition":{"conditionTypeId":7,"conditionTypeKey":"iterations"},"endConditionValue":3,
				 "workoutSteps":[
					{"type":"ExecutableStepDTO","stepOrder":3,"childStepId":1,"description":"",
					 "stepType":{"stepTypeId":3,"stepTypeKey":"interval"},
					 "endCondition":{"conditionTypeId":3,"conditionTypeKey":"distance"},"endConditionValue":1000,
					 "targetType":{"workoutTargetTypeId":6,"workoutTargetTypeKey":"pace.zone"},
					 "targetValueOne":3.3333333,"targetValueTwo":4.1666667},
					{"type":"ExecutableStepDTO","stepOrder":4,"childStepId":1,"description":"",
					 "stepType":{"stepTypeId":5,"stepTypeKey":"rest"},
					 "endCondition":{"conditionTypeId":2,"conditionTypeKey":"time"},"endConditionValue":60,
					 "targetType":{"workoutTargetTypeId":1,"workoutTargetTypeKey":"no.target"}}]},
				{"type":"ExecutableStepDTO","stepOrder":5,"childStepId":null,"description":"",
				 "stepType":{"stepTypeId":2,"stepTypeKey":"cooldown"},
				 "endCondition":{"conditionTypeId":1,"conditionTypeKey":"lap.button"},"endConditionValue":null,
				 "targetType":{"workoutTargetTypeId":1,"workoutTargetTypeKey":"no.target"}}]}]}`,
			server.requests[0].body)
	})

	t.Run("writes a strength set with its exercise and weight", func(t *testing.T) {
		client, server := newClient(t, map[string]string{"POST /workout-service/workout": `{"workoutId":4}`})

		_, err := client.CreateWorkout(context.Background(), connect.Workout{
			Name: "Legs", Sport: connect.WorkoutStrength,
			Steps: []connect.Step{{Kind: connect.StepInterval, Reps: 8, Category: "SQUAT", Exercise: "GOBLET_SQUAT", WeightKG: 20}},
		})

		require.NoError(t, err)
		var body struct {
			Segments []struct {
				Steps []struct {
					Category     string         `json:"category"`
					ExerciseName string         `json:"exerciseName"`
					WeightValue  float64        `json:"weightValue"`
					WeightUnit   map[string]any `json:"weightUnit"`
				} `json:"workoutSteps"`
			} `json:"workoutSegments"`
		}
		require.NoError(t, json.Unmarshal([]byte(server.requests[0].body), &body))
		step := body.Segments[0].Steps[0]
		require.Equal(t, "SQUAT", step.Category)
		require.Equal(t, "GOBLET_SQUAT", step.ExerciseName)
		require.Equal(t, 20.0, step.WeightValue)
		require.Equal(t, map[string]any{"unitId": 8.0, "unitKey": "kilogram", "factor": 1000.0}, step.WeightUnit)
	})

	pace := &connect.PaceRange{Fast: "4:00", Slow: "5:00"}
	tests := []struct {
		name string
		step connect.Step
		err  string
	}{
		{"an unknown kind", connect.Step{Kind: "sprint"}, `step 1: unknown kind "sprint"`},
		{"two lengths", connect.Step{Kind: connect.StepInterval, Seconds: 60, Metres: 400}, "step 1: give one of seconds, metres, calories or reps"},
		{"two targets", connect.Step{Kind: connect.StepInterval, HeartRateZone: 2, Pace: pace}, "step 1: give one target at most"},
		{"a zone out of range", connect.Step{Kind: connect.StepInterval, HeartRateZone: 6}, "step 1: heart_rate_zone must be 1 to 5, got 6"},
		{"paces the wrong way round", connect.Step{Kind: connect.StepInterval, Pace: &connect.PaceRange{Fast: "5:00", Slow: "4:00"}}, "step 1: the fast pace 5:00 must be quicker than the slow pace 4:00"},
		{"a pace that is not one", connect.Step{Kind: connect.StepInterval, Pace: &connect.PaceRange{Fast: "4.5", Slow: "5:00"}}, `step 1: a pace is minutes and seconds per kilometre, such as 4:30, got "4.5"`},
		{"an exercise with no category", connect.Step{Kind: connect.StepInterval, Exercise: "GOBLET_SQUAT"}, "step 1: an exercise needs its category"},
		{"steps outside a repeat", connect.Step{Kind: connect.StepInterval, Times: 2}, "step 1: only a repeat takes times and steps"},
		{"a repeat in a repeat", connect.Step{Kind: connect.StepRepeat, Times: 2, Steps: []connect.Step{{Kind: connect.StepRepeat, Times: 2}}}, "step 1: step 1: a repeat cannot sit inside another repeat"},
		{"a repeat that never runs", connect.Step{Kind: connect.StepRepeat}, "step 1: times must be between 1 and 99, got 0"},
		{"a repeat with a length", connect.Step{Kind: connect.StepRepeat, Times: 2, Seconds: 60, Steps: []connect.Step{{Kind: connect.StepRest}}}, "step 1: a repeat takes only times and steps; put lengths, targets and notes on the steps inside it"},
		{"a negative weight", connect.Step{Kind: connect.StepInterval, WeightKG: -1}, "step 1: weight_kg cannot be negative"},
		{"every bad step of a repeat", connect.Step{Kind: connect.StepRepeat, Times: 2, Steps: []connect.Step{{Kind: "a"}, {Kind: "b"}}}, "step 1: step 1: unknown kind \"a\"\nstep 2: unknown kind \"b\""},
	}
	for _, test := range tests {
		t.Run("sends nothing for "+test.name, func(t *testing.T) {
			client, _ := newClient(t, nil)

			_, err := client.CreateWorkout(context.Background(), connect.Workout{
				Name: "Test", Sport: connect.WorkoutRunning, Steps: []connect.Step{test.step},
			})

			require.EqualError(t, err, test.err)
		})
	}
}

func TestClient_ScheduleWorkout(t *testing.T) {
	t.Run("puts a workout on a day", func(t *testing.T) {
		client, server := newClient(t, map[string]string{"POST /workout-service/schedule/3": `{"workoutScheduleId":8,"calendarDate":"2026-01-31"}`})

		scheduled, err := client.ScheduleWorkout(context.Background(), 3, time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC))

		require.NoError(t, err)
		require.Equal(t, connect.ScheduledWorkout{ID: 8, Date: "2026-01-31"}, scheduled)
		require.Equal(t, `{"date":"2026-01-31"}`, server.requests[0].body)
	})
}
