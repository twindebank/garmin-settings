package connect_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/twindebank/garmin-settings/connect"
	"github.com/twindebank/garmin-settings/garmin"
)

func TestEndpoints(t *testing.T) {
	t.Run("every endpoint is complete and has its own name", func(t *testing.T) {
		seen := map[connect.EndpointName]bool{}
		for _, endpoint := range connect.Endpoints() {
			require.False(t, seen[endpoint.Name], "%s is listed twice", endpoint.Name)
			seen[endpoint.Name] = true
			require.NotEmpty(t, endpoint.Description, endpoint.Name)
			parameters := map[string]bool{}
			for _, parameter := range endpoint.Parameters() {
				require.False(t, parameters[parameter.Name], "%s lists %s twice", endpoint.Name, parameter.Name)
				parameters[parameter.Name] = true
			}
			if endpoint.IDField != "" {
				require.LessOrEqual(t, len(endpoint.Parameters()), 1, endpoint.Name)
			}
			require.Regexp(t, `^/[a-z-]+/`, endpoint.Path, endpoint.Name)
			require.Equal(t, endpoint.Effect == connect.EffectRead, endpoint.Method == http.MethodGet, endpoint.Name)
			if endpoint.Method == http.MethodDelete {
				require.Empty(t, endpoint.Body, endpoint.Name)
			}
		}
	})

	t.Run("an endpoint that merges names a read with the same parameters", func(t *testing.T) {
		for _, endpoint := range connect.Endpoints() {
			if endpoint.CurrentValueEndpoint == "" {
				continue
			}
			source, err := connect.Find(endpoint.CurrentValueEndpoint)
			require.NoError(t, err, endpoint.Name)
			require.Equal(t, connect.EffectRead, source.Effect, endpoint.Name)
			require.Equal(t, source.Parameters(), endpoint.Parameters(), endpoint.Name)
		}
	})
}

func TestClient_Call(t *testing.T) {
	t.Run("reads with the account's display name filled in", func(t *testing.T) {
		client, server := newClient(t, map[string]string{
			"GET /userprofile-service/socialProfile":                                    `{"displayName":"runner"}`,
			"GET /usersummary-service/usersummary/daily/runner?calendarDate=2026-01-31": `{"totalSteps":9000}`,
		})

		rsp, err := client.Call(context.Background(), connect.CallParams{
			Endpoint: "day.summary", Values: map[string]string{"date": "2026-01-31"},
		})

		require.NoError(t, err)
		require.JSONEq(t, `{"totalSteps":9000}`, string(rsp))
		require.Len(t, server.requests, 2)
	})

	t.Run("merges a change into the current object", func(t *testing.T) {
		client, server := newClient(t, map[string]string{
			"GET /workout-service/workout/7": `{"workoutId":7,"workoutName":"Old","author":{"name":"A","city":"B"},"big":12345678901234567}`,
			"PUT /workout-service/workout/7": ``,
		})

		rsp, err := client.Call(context.Background(), connect.CallParams{
			Endpoint: "workouts.update",
			Values:   map[string]string{"workout_id": "7"},
			Body:     json.RawMessage(`{"workoutName":"New","author":{"city":"C"}}`),
		})

		require.NoError(t, err)
		require.Nil(t, rsp)
		require.Equal(t,
			`{"author":{"city":"C","name":"A"},"big":12345678901234567,"workoutId":7,"workoutName":"New"}`,
			server.requests[1].body)
	})

	t.Run("fills in the id of an object sent without one", func(t *testing.T) {
		client, server := newClient(t, map[string]string{"PUT /activity-service/activity/7": ``})

		_, err := client.Call(context.Background(), connect.CallParams{
			Endpoint: "activity.update",
			Values:   map[string]string{"activity_id": "7"},
			Body:     json.RawMessage(`{"activityName":"Old","activityName":"New"}`),
		})

		require.NoError(t, err)
		require.Equal(t, `{"activityId":7,"activityName":"New"}`, server.requests[0].body)
	})

	t.Run("changes nothing when Garmin has no current value", func(t *testing.T) {
		client, server := newClient(t, map[string]string{"GET /workout-service/workout/7": `null`})

		_, err := client.Call(context.Background(), connect.CallParams{
			Endpoint: "workouts.update",
			Values:   map[string]string{"workout_id": "7"},
			Body:     json.RawMessage(`{"workoutName":"New"}`),
		})

		require.EqualError(t, err, "merge the changes for workouts.update: Garmin has no current value to change")
		require.Len(t, server.requests, 1)
	})

	tests := []struct {
		name   string
		params connect.CallParams
		err    string
	}{
		{"an unknown endpoint", connect.CallParams{Endpoint: "nope"}, `no such Garmin endpoint: "nope"`},
		{"a body on a read", connect.CallParams{Endpoint: "badges.earned", Body: json.RawMessage(`{}`)}, "badges.earned takes no body"},
		{"a change with no body", connect.CallParams{Endpoint: "courses.favorite"}, `courses.favorite needs a body: {"courseId":123}`},
		{"a body that is not JSON", connect.CallParams{Endpoint: "courses.favorite", Body: json.RawMessage(`{`)}, "the body for courses.favorite is not valid JSON"},
		{"an id that is a word", connect.CallParams{Endpoint: "workouts.get", Values: map[string]string{"workout_id": "types"}}, `workouts.get: workout_id must be a number, got "types"`},
		{"a body for another object", connect.CallParams{Endpoint: "workouts.update", Values: map[string]string{"workout_id": "7"}, Body: json.RawMessage(`{"workoutId":8}`)}, "the body's workoutId is 8, but workout_id is 7"},
		{"an id in another case", connect.CallParams{Endpoint: "workouts.update", Values: map[string]string{"workout_id": "7"}, Body: json.RawMessage(`{"workoutid":8}`)}, "the body's workoutid must be written workoutId"},
		{"a new object that names an old one", connect.CallParams{Endpoint: "workouts.create", Body: json.RawMessage(`{"workoutId":8}`)}, "workouts.create makes a new object, so its body cannot have workoutId 8"},
	}
	for _, test := range tests {
		t.Run("sends nothing for "+test.name, func(t *testing.T) {
			client, server := newClient(t, nil)

			_, err := client.Call(context.Background(), test.params)

			require.EqualError(t, err, test.err)
			require.Empty(t, server.requests)
		})
	}
}

// --- helpers ---

type recordedRequest struct {
	route       string
	contentType string
	body        string
}

type fakeGarmin struct {
	requests []recordedRequest
}

// newClient serves the replies given by method and path, and fails the test on any other request.
func newClient(t *testing.T, replies map[string]string) (*connect.Client, *fakeGarmin) {
	t.Helper()
	fake := &fakeGarmin{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		route := r.Method + " " + r.URL.RequestURI()
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read the body of %s: %v", route, err)
		}
		fake.requests = append(fake.requests, recordedRequest{route: route, contentType: r.Header.Get("Content-Type"), body: string(body)})
		reply, ok := replies[route]
		if !ok {
			t.Errorf("unexpected request %s", route)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if _, err := io.WriteString(w, reply); err != nil {
			t.Errorf("reply to %s: %v", route, err)
		}
	}))
	t.Cleanup(server.Close)

	api, err := garmin.New(garmin.Options{TokenSource: staticToken{}, BaseURL: server.URL})
	require.NoError(t, err)
	return connect.New(api), fake
}

type staticToken struct{}

func (staticToken) Token(context.Context) (garmin.Token, error) {
	return garmin.Token{AccessToken: "test"}, nil
}
