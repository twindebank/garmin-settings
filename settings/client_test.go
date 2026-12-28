package settings_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/twindebank/garmin-settings/garmin"
	"github.com/twindebank/garmin-settings/settings"
)

const runningPageOne = `[{"id":"GARMIN_SPORT","intValue":1},{"id":"GARMIN_SUBSPORT","intValue":0},{"id":"DATA_FIELD_PAGE","intValue":1}]`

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

		require.EqualError(t, err, "Garmin kept the screen at running/0 page 1")
	})
}

// --- helpers ---

func newSettingsClient(t *testing.T, current, afterWrite string) (*settings.Client, *string) {
	t.Helper()
	var written string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reply := current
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
