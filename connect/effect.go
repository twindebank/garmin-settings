package connect

import (
	"encoding/json"
	"strings"
)

// CallEffect is what one call does. A change becomes an erase when its body overwrites something Garmin keeps no copy
// of, such as a workout's steps.
func (e Endpoint) CallEffect(body json.RawMessage) Effect {
	if e.overwrites == nil {
		return e.Effect
	}
	var given map[string]json.RawMessage
	if err := json.Unmarshal(body, &given); err != nil {
		// Call refuses a body that is not an object.
		return e.Effect
	}
	// Garmin may read a field whatever its case.
	fields := make(map[string]json.RawMessage, len(given))
	for name, value := range given {
		fields[strings.ToLower(name)] = value
	}
	if e.overwrites(fields) {
		return EffectErase
	}
	return e.Effect
}

// --- helpers ---

func replacesSteps(fields map[string]json.RawMessage) bool {
	_, ok := fields["workoutsegments"]
	return ok
}

func blanksSleepNote(fields map[string]json.RawMessage) bool { return isBlank(fields["usernote"]) }

func blanksCalendarNote(fields map[string]json.RawMessage) bool { return isBlank(fields["content"]) }

// replacesRecordedValues allows only the two summary fields the user fills in by hand.
func replacesRecordedValues(fields map[string]json.RawMessage) bool {
	summary, ok := fields["summarydto"]
	if !ok {
		return false
	}
	var values map[string]json.RawMessage
	if err := json.Unmarshal(summary, &values); err != nil {
		return true
	}
	for name := range values {
		if name != "directWorkoutFeel" && name != "directWorkoutRpe" {
			return true
		}
	}
	return false
}

func isBlank(value json.RawMessage) bool {
	var text string
	if err := json.Unmarshal(value, &text); err != nil {
		return true
	}
	return strings.TrimSpace(text) == ""
}
