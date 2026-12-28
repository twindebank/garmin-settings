package connect_test

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/twindebank/garmin-settings/connect"
)

func TestEndpoint_Resolve(t *testing.T) {
	endpoint := connect.Endpoint{
		Name:  "test.range",
		Path:  "/service/{display_name}/{start}/{aggregation=daily}",
		Query: "limit={limit=20}&sport={sport?}&all=true",
	}

	t.Run("fills in defaults and leaves out optional values", func(t *testing.T) {
		route, err := endpoint.Resolve(connect.ResolveParams{
			Values:      map[string]string{"start": "2026-01-31"},
			DisplayName: "a runner",
		})

		require.NoError(t, err)
		require.Equal(t, connect.Route{
			Path:  "/service/a%20runner/2026-01-31/daily",
			Query: url.Values{"limit": {"20"}, "all": {"true"}},
		}, route)
	})

	t.Run("uses the values given", func(t *testing.T) {
		route, err := endpoint.Resolve(connect.ResolveParams{
			Values:      map[string]string{"start": "2026-01-31", "aggregation": "weekly", "limit": "5", "sport": "trail running"},
			DisplayName: "runner",
		})

		require.NoError(t, err)
		require.Equal(t, connect.Route{
			Path:  "/service/runner/2026-01-31/weekly",
			Query: url.Values{"limit": {"5"}, "sport": {"trail running"}, "all": {"true"}},
		}, route)
	})

	t.Run("needs the display name when the route has it", func(t *testing.T) {
		_, err := endpoint.Resolve(connect.ResolveParams{Values: map[string]string{"start": "2026-01-31"}})

		require.EqualError(t, err, "test.range needs the account's display name")
	})

	tests := []struct {
		name   string
		values map[string]string
		err    string
	}{
		{"a missing value", nil, "test.range: start is required"},
		{"a bad date", map[string]string{"start": "31/01/2026"}, "test.range: start must be a date such as 2026-01-31, got \"31/01/2026\"\nstart cannot be \"31/01/2026\""},
		{"a path that leads elsewhere", map[string]string{"start": "2026-01-31", "aggregation": "../x"}, `test.range: aggregation cannot be "../x"`},
		{"an unknown parameter", map[string]string{"start": "2026-01-31", "day": "1"}, `test.range: there is no parameter "day", only: start, aggregation, limit, sport`},
	}
	for _, test := range tests {
		t.Run("rejects "+test.name, func(t *testing.T) {
			_, err := endpoint.Resolve(connect.ResolveParams{Values: test.values})

			require.EqualError(t, err, test.err)
		})
	}
}
