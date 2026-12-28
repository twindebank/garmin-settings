package connect

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
)

// exercisesURL is the public list Garmin's own workout editor loads. It needs no sign-in.
const exercisesURL = "https://connect.garmin.com/web-data/exercises/Exercises.json"

// Exercise is one strength exercise a workout step can name.
type Exercise struct {
	Category         string   `json:"category"`
	Name             string   `json:"exercise"`
	PrimaryMuscles   []string `json:"primary_muscles"`
	SecondaryMuscles []string `json:"secondary_muscles,omitempty"`
}

// ReadExercises fetches every exercise Garmin knows, sorted by category and name.
func ReadExercises(ctx context.Context, httpClient *http.Client) ([]Exercise, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, exercisesURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	rsp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch Garmin's exercises: %w", err)
	}
	exercises, err := decodeExercises(rsp)
	if err := errors.Join(err, rsp.Body.Close()); err != nil {
		return nil, fmt.Errorf("read Garmin's exercises: %w", err)
	}
	return exercises, nil
}

// CheckExercises reports every exercise in a workout that is not in the list. Garmin saves a wrong name without an
// error, and the watch then shows a step with no exercise.
func CheckExercises(steps []Step, known []Exercise) error {
	var problems []error
	for _, step := range steps {
		problems = append(problems, CheckExercises(step.Steps, known))
		if step.Category == "" {
			continue
		}
		found := slices.ContainsFunc(known, func(exercise Exercise) bool {
			return exercise.Category == step.Category && (step.Exercise == "" || exercise.Name == step.Exercise)
		})
		if !found {
			problems = append(problems, fmt.Errorf("Garmin has no exercise %s in %s", step.Exercise, step.Category))
		}
	}
	return errors.Join(problems...)
}

// --- helpers ---

func decodeExercises(rsp *http.Response) ([]Exercise, error) {
	if rsp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", rsp.StatusCode)
	}
	var list struct {
		Categories map[string]struct {
			Exercises map[string]struct {
				PrimaryMuscles   []string `json:"primaryMuscles"`
				SecondaryMuscles []string `json:"secondaryMuscles"`
			} `json:"exercises"`
		} `json:"categories"`
	}
	if err := json.NewDecoder(rsp.Body).Decode(&list); err != nil {
		return nil, err
	}
	if len(list.Categories) == 0 {
		return nil, errors.New("the list is empty, so its format may have changed")
	}
	var exercises []Exercise
	for category, group := range list.Categories {
		for name, muscles := range group.Exercises {
			exercises = append(exercises, Exercise{
				Category:         category,
				Name:             name,
				PrimaryMuscles:   muscles.PrimaryMuscles,
				SecondaryMuscles: muscles.SecondaryMuscles,
			})
		}
	}
	slices.SortFunc(exercises, func(a, b Exercise) int {
		return strings.Compare(a.Category+"/"+a.Name, b.Category+"/"+b.Name)
	})
	return exercises, nil
}
