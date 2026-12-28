package connect

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/twindebank/garmin-settings/garmin"
)

// WorkoutSport is a sport Garmin has structured workouts for.
type WorkoutSport string

const (
	WorkoutRunning  WorkoutSport = "running"
	WorkoutCycling  WorkoutSport = "cycling"
	WorkoutOther    WorkoutSport = "other"
	WorkoutStrength WorkoutSport = "strength_training"
	WorkoutCardio   WorkoutSport = "cardio_training"
	WorkoutYoga     WorkoutSport = "yoga"
	WorkoutPilates  WorkoutSport = "pilates"
	WorkoutHIIT     WorkoutSport = "hiit"
	WorkoutMobility WorkoutSport = "mobility"
	WorkoutRucking  WorkoutSport = "rucking"
)

// StepKind is what a step is for, which the watch shows as its title.
type StepKind string

const (
	StepWarmup   StepKind = "warmup"
	StepCooldown StepKind = "cooldown"
	StepInterval StepKind = "interval"
	StepRecovery StepKind = "recovery"
	StepRest     StepKind = "rest"
	StepOther    StepKind = "other"
	StepRepeat   StepKind = "repeat"
)

// The ids below are what workouts.types returns.
var (
	workoutSportIDs = map[WorkoutSport]int{
		WorkoutRunning: 1, WorkoutCycling: 2, WorkoutOther: 3, WorkoutStrength: 5, WorkoutCardio: 6,
		WorkoutYoga: 7, WorkoutPilates: 8, WorkoutHIIT: 9, WorkoutMobility: 11, WorkoutRucking: 13,
	}
	stepKindIDs = map[StepKind]int{
		StepWarmup: 1, StepCooldown: 2, StepInterval: 3, StepRecovery: 4, StepRest: 5, StepRepeat: 6, StepOther: 7,
	}

	endLapButton  = endCondition{ID: 1, Key: "lap.button"}
	endTime       = endCondition{ID: 2, Key: "time"}
	endDistance   = endCondition{ID: 3, Key: "distance"}
	endCalories   = endCondition{ID: 4, Key: "calories"}
	endIterations = endCondition{ID: 7, Key: "iterations"}
	endReps       = endCondition{ID: 10, Key: "reps"}

	targetNone      = stepTarget{ID: 1, Key: "no.target"}
	targetPower     = stepTarget{ID: 2, Key: "power.zone"}
	targetCadence   = stepTarget{ID: 3, Key: "cadence"}
	targetHeartRate = stepTarget{ID: 4, Key: "heart.rate.zone"}
	targetPace      = stepTarget{ID: 6, Key: "pace.zone"}
)

const maxRepeats = 99

// Workout is a structured workout.
type Workout struct {
	Name        string       `json:"name"`
	Sport       WorkoutSport `json:"sport"`
	Description string       `json:"description,omitempty"`
	Steps       []Step       `json:"steps"`
}

// Step is one part of a workout. It ends on the one length given, or on the lap button when there is none.
type Step struct {
	Kind StepKind `json:"kind"`

	Seconds  int     `json:"seconds,omitempty"`
	Metres   float64 `json:"metres,omitempty"`
	Calories int     `json:"calories,omitempty"`
	Reps     int     `json:"reps,omitempty"`

	// At most one target is allowed. A zone is a number from 1 to 5 for heart rate and 1 to 7 for power.
	HeartRateZone int        `json:"heart_rate_zone,omitempty"`
	HeartRate     *Range     `json:"heart_rate,omitempty"`
	PowerZone     int        `json:"power_zone,omitempty"`
	Power         *Range     `json:"power,omitempty"`
	Cadence       *Range     `json:"cadence,omitempty"`
	Pace          *PaceRange `json:"pace,omitempty"`

	// Category and Exercise are Garmin's names, such as SQUAT and GOBLET_SQUAT.
	Category string  `json:"category,omitempty"`
	Exercise string  `json:"exercise,omitempty"`
	WeightKG float64 `json:"weight_kg,omitempty"`

	Notes string `json:"notes,omitempty"`

	// Times and Steps are the only fields a repeat has besides its kind.
	Times int    `json:"times,omitempty"`
	Steps []Step `json:"steps,omitempty"`
}

// Range is a target between two values, in beats, watts or steps per minute.
type Range struct {
	Low  int `json:"low"`
	High int `json:"high"`
}

// PaceRange is a target between two paces, written as minutes and seconds per kilometre, such as 4:30.
type PaceRange struct {
	Fast string `json:"fast"`
	Slow string `json:"slow"`
}

// SavedWorkout is a workout Garmin has stored.
type SavedWorkout struct {
	ID   int64  `json:"workoutId"`
	Name string `json:"workoutName"`
}

// CreateWorkout saves a workout.
func (c *Client) CreateWorkout(ctx context.Context, workout Workout) (SavedWorkout, error) {
	body, err := workoutBody(workout)
	if err != nil {
		return SavedWorkout{}, err
	}
	var saved SavedWorkout
	req := garmin.Request{Method: http.MethodPost, Path: "/workout-service/workout", Body: body}
	if err := c.api.DoJSON(ctx, req, &saved); err != nil {
		return SavedWorkout{}, fmt.Errorf("save the workout: %w", err)
	}
	return saved, nil
}

// ScheduledWorkout is a workout on a day of the calendar.
type ScheduledWorkout struct {
	ID   int64  `json:"workoutScheduleId"`
	Date string `json:"calendarDate"`
}

// ScheduleWorkout puts a saved workout on a day. The watch fetches it on its next sync.
func (c *Client) ScheduleWorkout(ctx context.Context, workoutID int64, day time.Time) (ScheduledWorkout, error) {
	var scheduled ScheduledWorkout
	req := garmin.Request{
		Method: http.MethodPost,
		Path:   fmt.Sprintf("/workout-service/schedule/%d", workoutID),
		Body:   map[string]string{"date": day.Format(time.DateOnly)},
	}
	if err := c.api.DoJSON(ctx, req, &scheduled); err != nil {
		return ScheduledWorkout{}, fmt.Errorf("schedule the workout: %w", err)
	}
	return scheduled, nil
}

// --- helpers ---

type endCondition struct {
	ID  int    `json:"conditionTypeId"`
	Key string `json:"conditionTypeKey"`
}

type stepTarget struct {
	ID  int    `json:"workoutTargetTypeId"`
	Key string `json:"workoutTargetTypeKey"`
}

func workoutBody(workout Workout) (map[string]any, error) {
	var problems []error
	sportID, ok := workoutSportIDs[workout.Sport]
	if !ok {
		problems = append(problems, fmt.Errorf("Garmin workouts have no sport %q", workout.Sport))
	}
	if workout.Name == "" {
		problems = append(problems, errors.New("a workout needs a name"))
	}
	if len(workout.Steps) == 0 {
		problems = append(problems, errors.New("a workout needs at least one step"))
	}
	builder := stepBuilder{}
	steps, err := builder.build(workout.Steps, nil)
	if err := errors.Join(append(problems, err)...); err != nil {
		return nil, err
	}
	sport := map[string]any{"sportTypeId": sportID, "sportTypeKey": workout.Sport}
	return map[string]any{
		"workoutName":     workout.Name,
		"description":     workout.Description,
		"sportType":       sport,
		"workoutSegments": []any{map[string]any{"segmentOrder": 1, "sportType": sport, "workoutSteps": steps}},
	}, nil
}

// stepBuilder numbers steps in reading order across repeats, and numbers the repeats themselves.
type stepBuilder struct {
	order   int
	repeats int
}

func (b *stepBuilder) build(steps []Step, repeatID *int) ([]any, error) {
	var built []any
	var problems []error
	for i, step := range steps {
		b.order++
		body, err := b.buildOne(step, repeatID)
		if err != nil {
			problems = append(problems, fmt.Errorf("step %d: %w", i+1, err))
			continue
		}
		built = append(built, body)
	}
	if len(problems) > 0 {
		return nil, errors.Join(problems...)
	}
	return built, nil
}

func (b *stepBuilder) buildOne(step Step, repeatID *int) (map[string]any, error) {
	kindID, ok := stepKindIDs[step.Kind]
	if !ok {
		return nil, fmt.Errorf("unknown kind %q", step.Kind)
	}
	body := map[string]any{
		"stepOrder":   b.order,
		"stepType":    map[string]any{"stepTypeId": kindID, "stepTypeKey": step.Kind},
		"childStepId": repeatID,
	}
	if step.Kind == StepRepeat {
		if repeatID != nil {
			return nil, errors.New("a repeat cannot sit inside another repeat")
		}
		if step.Times < 1 || step.Times > maxRepeats {
			return nil, fmt.Errorf("times must be between 1 and %d, got %d", maxRepeats, step.Times)
		}
		if len(step.Steps) == 0 {
			return nil, errors.New("a repeat needs steps")
		}
		others := step
		others.Kind, others.Times, others.Steps = "", 0, nil
		if !reflect.DeepEqual(others, Step{}) {
			return nil, errors.New("a repeat takes only times and steps; put lengths, targets and notes on the steps inside it")
		}
		b.repeats++
		id := b.repeats
		steps, err := b.build(step.Steps, &id)
		if err != nil {
			return nil, err
		}
		body["type"] = "RepeatGroupDTO"
		body["childStepId"] = id
		body["numberOfIterations"] = step.Times
		body["endCondition"] = endIterations
		body["endConditionValue"] = step.Times
		body["workoutSteps"] = steps
		return body, nil
	}
	if step.Times != 0 || len(step.Steps) > 0 {
		return nil, errors.New("only a repeat takes times and steps")
	}

	length, err := lengthOf(step)
	if err != nil {
		return nil, err
	}
	target, err := targetOf(step)
	if err != nil {
		return nil, err
	}
	body["type"] = "ExecutableStepDTO"
	body["description"] = step.Notes
	body["endCondition"] = length.condition
	body["endConditionValue"] = length.value
	body["targetType"] = target.kind
	if target.zone > 0 {
		body["zoneNumber"] = target.zone
	}
	if target.high > 0 {
		body["targetValueOne"] = target.low
		body["targetValueTwo"] = target.high
	}
	if step.Category != "" {
		body["category"] = step.Category
		body["exerciseName"] = step.Exercise
	} else if step.Exercise != "" {
		return nil, errors.New("an exercise needs its category")
	}
	if step.WeightKG < 0 {
		return nil, errors.New("weight_kg cannot be negative")
	}
	if step.WeightKG > 0 {
		body["weightValue"] = step.WeightKG
		body["weightUnit"] = map[string]any{"unitId": 8, "unitKey": "kilogram", "factor": 1000}
	}
	return body, nil
}

type stepLength struct {
	condition endCondition

	// value is unset for the lap button.
	value *float64
}

func lengthOf(step Step) (stepLength, error) {
	lengths := []struct {
		condition endCondition
		value     float64
	}{
		{endTime, float64(step.Seconds)},
		{endDistance, step.Metres},
		{endCalories, float64(step.Calories)},
		{endReps, float64(step.Reps)},
	}
	chosen := stepLength{condition: endLapButton}
	for _, length := range lengths {
		if length.value < 0 {
			return stepLength{}, fmt.Errorf("%s cannot be negative", length.condition.Key)
		}
		if length.value == 0 {
			continue
		}
		if chosen.value != nil {
			return stepLength{}, errors.New("give one of seconds, metres, calories or reps")
		}
		chosen = stepLength{condition: length.condition, value: &length.value}
	}
	return chosen, nil
}

type targetValues struct {
	kind      stepTarget
	zone      int
	low, high float64
}

func targetOf(step Step) (targetValues, error) {
	var targets []targetValues
	if step.HeartRateZone != 0 {
		if step.HeartRateZone < 1 || step.HeartRateZone > 5 {
			return targetValues{}, fmt.Errorf("heart_rate_zone must be 1 to 5, got %d", step.HeartRateZone)
		}
		targets = append(targets, targetValues{kind: targetHeartRate, zone: step.HeartRateZone})
	}
	if step.PowerZone != 0 {
		if step.PowerZone < 1 || step.PowerZone > 7 {
			return targetValues{}, fmt.Errorf("power_zone must be 1 to 7, got %d", step.PowerZone)
		}
		targets = append(targets, targetValues{kind: targetPower, zone: step.PowerZone})
	}
	ranges := []struct {
		name   string
		kind   stepTarget
		values *Range
	}{
		{"heart_rate", targetHeartRate, step.HeartRate},
		{"power", targetPower, step.Power},
		{"cadence", targetCadence, step.Cadence},
	}
	for _, target := range ranges {
		if target.values == nil {
			continue
		}
		if target.values.Low <= 0 || target.values.High <= target.values.Low {
			return targetValues{}, fmt.Errorf("%s needs a low above 0 and a high above the low", target.name)
		}
		targets = append(targets, targetValues{
			kind: target.kind, low: float64(target.values.Low), high: float64(target.values.High),
		})
	}
	if step.Pace != nil {
		fast, err := metresPerSecond(step.Pace.Fast)
		if err != nil {
			return targetValues{}, err
		}
		slow, err := metresPerSecond(step.Pace.Slow)
		if err != nil {
			return targetValues{}, err
		}
		if fast <= slow {
			return targetValues{}, fmt.Errorf("the fast pace %s must be quicker than the slow pace %s", step.Pace.Fast, step.Pace.Slow)
		}
		targets = append(targets, targetValues{kind: targetPace, low: slow, high: fast})
	}
	switch len(targets) {
	case 0:
		return targetValues{kind: targetNone}, nil
	case 1:
		return targets[0], nil
	default:
		return targetValues{}, errors.New("give one target at most")
	}
}

// metresPerSecond reads a pace such as 4:30 per kilometre, which Garmin stores as a speed.
func metresPerSecond(pace string) (float64, error) {
	minutes, seconds, found := strings.Cut(pace, ":")
	wholeMinutes, minutesErr := strconv.Atoi(minutes)
	wholeSeconds, secondsErr := strconv.Atoi(seconds)
	total := wholeMinutes*60 + wholeSeconds
	if !found || minutesErr != nil || secondsErr != nil || wholeMinutes < 0 || wholeSeconds < 0 || wholeSeconds > 59 || total == 0 {
		return 0, fmt.Errorf("a pace is minutes and seconds per kilometre, such as 4:30, got %q", pace)
	}
	return math.Round(1000/float64(total)*1e7) / 1e7, nil
}
