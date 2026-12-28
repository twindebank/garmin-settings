package connect

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Effect is what a call to an endpoint does to the account.
type Effect string

const (
	EffectRead   Effect = "read"
	EffectChange Effect = "change"

	// EffectErase deletes or overwrites something Garmin keeps no copy of, such as an activity or a saved workout.
	EffectErase Effect = "erase"
)

// EndpointName is the name a caller uses for an endpoint, such as "sleep.day".
type EndpointName string

// Endpoint is one Garmin Connect API route. Path and Query hold parameters in braces: {date} is required, {limit=20}
// has a default, and {sport?} is left out of the query when it is not given.
type Endpoint struct {
	Name        EndpointName
	Effect      Effect
	Method      string
	Path        string
	Query       string
	Description string

	// Body describes the JSON body, for an endpoint that takes one.
	Body string

	// CurrentValueEndpoint reads the object this endpoint takes back whole. Call merges the caller's fields into it,
	// since Garmin clears whatever a partial object leaves out.
	CurrentValueEndpoint EndpointName

	// IDField is the body field that holds the object's id. It must match the id in the path, and be left out where the
	// path has none, since the call makes a new object.
	IDField string

	// overwrites reports whether a body, its field names in lower case, replaces something Garmin keeps no copy of.
	overwrites func(fields map[string]json.RawMessage) bool
}

// Parameter is one value an endpoint's path or query takes.
type Parameter struct {
	Name     string
	Required bool
	Default  string
}

// displayNameParameter is filled in by the client: Garmin addresses the account by it on many routes.
const displayNameParameter = "display_name"

// gearIDParameter is the only id that is not a number.
const gearIDParameter = "gear_id"

var (
	parameterPattern = regexp.MustCompile(`\{([a-z0-9_]+)(\?|=[^}]*)?\}`)

	// Garmin's dates, sport keys and gear ids all fit this, and it cannot add a path segment.
	pathValuePattern = regexp.MustCompile(`^[A-Za-z0-9_:-]+$`)

	// A word in place of a numeric id can reach another route, such as workout/types.
	numericIDPattern = regexp.MustCompile(`^[0-9]+$`)

	dateParameters = []string{"date", "start", "end"}
)

// Parameters lists what a caller may pass, in the order the route uses them.
func (e Endpoint) Parameters() []Parameter {
	var parameters []Parameter
	for _, match := range parameterPattern.FindAllStringSubmatch(e.Path+"?"+e.Query, -1) {
		parameter := parseParameter(match)
		if parameter.Name != displayNameParameter && !slices.Contains(parameters, parameter) {
			parameters = append(parameters, parameter)
		}
	}
	return parameters
}

// Route is an endpoint's path and query with the parameters filled in.
type Route struct {
	Path  string
	Query url.Values
}

// ResolveParams is the input to Endpoint.Resolve.
type ResolveParams struct {
	Values      map[string]string
	DisplayName string
}

// Resolve fills in the route. It reports every missing, unknown and badly formed value at once.
func (e Endpoint) Resolve(params ResolveParams) (Route, error) {
	if err := e.check(params.Values); err != nil {
		return Route{}, err
	}
	if params.DisplayName == "" && strings.Contains(e.Path, "{"+displayNameParameter+"}") {
		return Route{}, fmt.Errorf("%s needs the account's display name", e.Name)
	}

	path := parameterPattern.ReplaceAllStringFunc(e.Path, func(placeholder string) string {
		parameter := parseParameter(parameterPattern.FindStringSubmatch(placeholder))
		if parameter.Name == displayNameParameter {
			return url.PathEscape(params.DisplayName)
		}
		return url.PathEscape(valueOf(parameter, params.Values))
	})

	query := url.Values{}
	for _, pair := range strings.FieldsFunc(e.Query, func(r rune) bool { return r == '&' }) {
		key, value, _ := strings.Cut(pair, "=")
		if match := parameterPattern.FindStringSubmatch(value); match != nil {
			value = valueOf(parseParameter(match), params.Values)
		}
		if value != "" {
			query.Add(key, value)
		}
	}
	return Route{Path: path, Query: query}, nil
}

// --- helpers ---

func (e Endpoint) check(values map[string]string) error {
	var problems []error
	var known []string
	for _, parameter := range e.Parameters() {
		known = append(known, parameter.Name)
		value := values[parameter.Name]
		if value == "" {
			if parameter.Required {
				problems = append(problems, fmt.Errorf("%s is required", parameter.Name))
			}
			continue
		}
		if slices.Contains(dateParameters, parameter.Name) {
			if _, err := time.Parse(time.DateOnly, value); err != nil {
				problems = append(problems, fmt.Errorf("%s must be a date such as 2026-01-31, got %q", parameter.Name, value))
			}
		}
		isNumericID := strings.HasSuffix(parameter.Name, "_id") && parameter.Name != gearIDParameter
		switch {
		case isNumericID && !numericIDPattern.MatchString(value):
			problems = append(problems, fmt.Errorf("%s must be a number, got %q", parameter.Name, value))
		case strings.Contains(e.Path, "{"+parameter.Name) && !pathValuePattern.MatchString(value):
			problems = append(problems, fmt.Errorf("%s cannot be %q", parameter.Name, value))
		}
	}
	for name := range values {
		if !slices.Contains(known, name) {
			problems = append(problems, fmt.Errorf("there is no parameter %q, only: %s", name, strings.Join(known, ", ")))
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("%s: %w", e.Name, errors.Join(problems...))
	}
	return nil
}

func parseParameter(match []string) Parameter {
	return Parameter{
		Name:     match[1],
		Required: match[2] == "",
		Default:  strings.TrimLeft(match[2], "?="),
	}
}

func valueOf(parameter Parameter, values map[string]string) string {
	if value := values[parameter.Name]; value != "" {
		return value
	}
	return parameter.Default
}
