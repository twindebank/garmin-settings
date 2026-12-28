package settings_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/twindebank/garmin-settings/garmin"
	"github.com/twindebank/garmin-settings/settings"
)

func TestDataScreens(t *testing.T) {
	t.Run("pairs fields with their zone count", func(t *testing.T) {
		document := documentWith(t, `[
          {"class":".DataFieldPageSettingValue","settingId":"SportSettingId.DATA_FIELD_PAGES",
           "settingTypeAttributes":[{"id":"GARMIN_SPORT","intValue":2},{"id":"GARMIN_SUBSPORT","intValue":7},{"id":"DATA_FIELD_PAGE","intValue":1}],
           "pageDTO":{"displayFields":["TIME","DISTANCE","SPEED"]}},
          {"class":".SettingValue","settingId":"SportSettingId.DATA_FIELD_PAGES_NUM_ZONES",
           "settingTypeAttributes":[{"id":"GARMIN_SPORT","intValue":2},{"id":"GARMIN_SUBSPORT","intValue":7},{"id":"DATA_FIELD_PAGE","intValue":1}],
           "intValue":3}]`)

		screens := settings.DataScreens(document)

		require.Len(t, screens, 1)
		require.Equal(t, settings.SportCycling, screens[0].Activity.Sport)
		require.Equal(t, settings.SubSportRoad, screens[0].Activity.SubSport)
		require.Equal(t, 1, screens[0].Page)
		require.Equal(t, 3, screens[0].Zones)
		require.Equal(t,
			[]settings.Field{settings.FieldTime, settings.FieldDistance, settings.FieldSpeed},
			screens[0].Fields)
	})

	t.Run("keeps pages apart when an activity has several", func(t *testing.T) {
		document := documentWith(t, `[
          {"class":".DataFieldPageSettingValue","settingId":"SportSettingId.DATA_FIELD_PAGES",
           "settingTypeAttributes":[{"id":"GARMIN_SPORT","intValue":1},{"id":"GARMIN_SUBSPORT","intValue":0},{"id":"DATA_FIELD_PAGE","intValue":1}],
           "pageDTO":{"displayFields":["PACE"]}},
          {"class":".DataFieldPageSettingValue","settingId":"SportSettingId.DATA_FIELD_PAGES",
           "settingTypeAttributes":[{"id":"GARMIN_SPORT","intValue":1},{"id":"GARMIN_SUBSPORT","intValue":0},{"id":"DATA_FIELD_PAGE","intValue":2}],
           "pageDTO":{"displayFields":["HEART_RATE","CADENCE"]}}]`)

		screens := settings.DataScreens(document)

		require.Len(t, screens, 2)
		byPage := map[int][]settings.Field{}
		for _, screen := range screens {
			byPage[screen.Page] = screen.Fields
		}
		require.Equal(t, []settings.Field{settings.FieldPace}, byPage[1])
		require.Equal(t, []settings.Field{settings.FieldHeartRate, settings.FieldCadence}, byPage[2])
	})

	t.Run("falls back to field count when zones are absent", func(t *testing.T) {
		document := documentWith(t, `[
          {"class":".DataFieldPageSettingValue","settingId":"SportSettingId.DATA_FIELD_PAGES",
           "settingTypeAttributes":[{"id":"GARMIN_SPORT","intValue":5},{"id":"GARMIN_SUBSPORT","intValue":17},{"id":"DATA_FIELD_PAGE","intValue":1}],
           "pageDTO":{"displayFields":["TIME","LENGTHS"]}}]`)

		screens := settings.DataScreens(document)

		require.Len(t, screens, 1)
		require.Equal(t, 2, screens[0].Zones)
	})

	t.Run("ignores values missing their attributes", func(t *testing.T) {
		document := documentWith(t, `[
          {"class":".DataFieldPageSettingValue","settingId":"SportSettingId.DATA_FIELD_PAGES",
           "settingTypeAttributes":[{"id":"GARMIN_SPORT","intValue":1}],
           "pageDTO":{"displayFields":["PACE"]}}]`)

		require.Empty(t, settings.DataScreens(document))
	})

	t.Run("returns nothing for a device with no screens", func(t *testing.T) {
		require.Empty(t, settings.DataScreens(documentWith(t, `[]`)))
	})
}

func TestDataScreen_Validate(t *testing.T) {
	valid := settings.DataScreen{
		Activity: settings.Activity{Sport: settings.SportRunning},
		Page:     1,
		Fields:   []settings.Field{settings.FieldPace, settings.FieldHeartRate},
		Zones:    2,
	}

	t.Run("accepts a well-formed screen", func(t *testing.T) {
		require.NoError(t, valid.Validate())
	})

	tests := []struct {
		name    string
		mutate  func(*settings.DataScreen)
		wantErr string
	}{
		{"rejects page zero", func(s *settings.DataScreen) { s.Page = 0 }, "page must be 1 or greater"},
		{"rejects no fields", func(s *settings.DataScreen) { s.Fields = nil }, "at least one field"},
		{"rejects zero zones", func(s *settings.DataScreen) { s.Zones = 0 }, "zones must be 1 or greater"},
		{"rejects more zones than fields", func(s *settings.DataScreen) { s.Zones = 5 }, "only 2 fields"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			screen := valid
			test.mutate(&screen)
			err := screen.Validate()
			require.Error(t, err)
			require.Contains(t, err.Error(), test.wantErr)
		})
	}

	t.Run("accepts unknown field names but reports them", func(t *testing.T) {
		screen := valid
		screen.Fields = []settings.Field{settings.FieldPace, "SOME_FUTURE_FIELD"}
		screen.Zones = 2

		require.NoError(t, screen.Validate(), "unknown names are the server's call, not ours")
		require.Equal(t, []settings.Field{"SOME_FUTURE_FIELD"}, screen.UnknownFields())
	})
}

func TestField_Known(t *testing.T) {
	t.Run("recognises confirmed fields", func(t *testing.T) {
		require.True(t, settings.FieldPace.Known())
		require.True(t, settings.Field("HEART_RATE_GRAPH_LITE").Known())
	})

	t.Run("does not recognise invented fields", func(t *testing.T) {
		require.False(t, settings.Field("NOT_A_REAL_FIELD").Known())
	})

	t.Run("lists known fields in sorted order", func(t *testing.T) {
		fields := settings.KnownFields()
		require.NotEmpty(t, fields)
		for i := 1; i < len(fields); i++ {
			require.Less(t, fields[i-1], fields[i])
		}
	})
}

func TestClient_RemoveDataScreen(t *testing.T) {
	existing := `{"settingValues":[
		{"class":".DataFieldPageSettingValue","settingId":"SportSettingId.DATA_FIELD_PAGES","settingTypeAttributes":` + runningPageOne + `,"pageDTO":{"displayFields":["TIME"]}},
		{"class":".SettingValue","settingId":"SportSettingId.DATA_FIELD_PAGES_NUM_ZONES","settingTypeAttributes":` + runningPageOne + `,"intValue":1}]}`
	params := settings.RemoveDataScreenParams{
		DeviceID: 5, ApplicationKey: "watch", Activity: settings.Activity{Sport: settings.SportRunning}, Page: 1,
	}

	t.Run("empties the page and returns what was there", func(t *testing.T) {
		client, written := newSettingsClient(t, existing, `{"settingValues":[]}`)

		removed, err := client.RemoveDataScreen(context.Background(), params)

		require.NoError(t, err)
		require.Equal(t, settings.DataScreen{
			Activity: settings.Activity{Sport: settings.SportRunning}, Page: 1, Fields: []settings.Field{settings.FieldTime}, Zones: 1,
		}, removed)
		require.Contains(t, *written, `"displayFields":[]`)
		require.Contains(t, *written, `"intValue":0`)
	})

	t.Run("writes nothing when there is no such screen", func(t *testing.T) {
		client, written := newSettingsClient(t, `{"settingValues":[]}`, "")

		_, err := client.RemoveDataScreen(context.Background(), params)

		require.EqualError(t, err, "device 5 has no screen at running/0 page 1")
		require.Empty(t, *written)
	})

	t.Run("reports a screen Garmin kept", func(t *testing.T) {
		client, _ := newSettingsClient(t, existing, existing)

		_, err := client.RemoveDataScreen(context.Background(), params)

		require.EqualError(t, err, "Garmin kept the screen running/0 page 1: [TIME] (1 zones)")
	})
}

// --- helpers ---

const runningPageOne = `[{"id":"GARMIN_SPORT","intValue":1},{"id":"GARMIN_SUBSPORT","intValue":0},{"id":"DATA_FIELD_PAGE","intValue":1}]`

func documentWith(t *testing.T, valuesJSON string) settings.Document {
	t.Helper()
	var values []settings.Value
	require.NoError(t, json.Unmarshal([]byte(valuesJSON), &values))
	return settings.Document{ApplicationKey: "test", DeviceID: 1, Values: values}
}

func newSettingsClient(t *testing.T, current, afterWrite string) (*settings.Client, *string) {
	t.Helper()
	var written string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reply := current
		if written != "" {
			reply = afterWrite
		}
		if r.Method == http.MethodPut {
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Errorf("read the body: %v", err)
			}
			written, reply = string(body), afterWrite
		}
		if _, err := io.WriteString(w, reply); err != nil {
			t.Errorf("reply: %v", err)
		}
	}))
	t.Cleanup(server.Close)
	api, err := garmin.New(garmin.Options{TokenSource: staticToken{}, BaseURL: server.URL})
	require.NoError(t, err)
	return settings.NewClient(api), &written
}

type staticToken struct{}

func (staticToken) Token(context.Context) (garmin.Token, error) {
	return garmin.Token{AccessToken: "test"}, nil
}
