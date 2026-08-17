package garmin_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/twindebank/garmin-settings/garmin"
)

func TestToken_Expiry(t *testing.T) {
	t.Run("reads the exp claim", func(t *testing.T) {
		expiry := time.Now().Add(24 * time.Hour).Truncate(time.Second)
		token := garmin.Token{AccessToken: jwtExpiring(t, expiry)}

		got, err := token.Expiry()

		require.NoError(t, err)
		require.Equal(t, expiry.Unix(), got.Unix())
	})

	t.Run("rejects a malformed token", func(t *testing.T) {
		_, err := garmin.Token{AccessToken: "not-a-jwt"}.Expiry()
		require.Error(t, err)
		require.Contains(t, err.Error(), "3 JWT parts")
	})
}

func TestToken_Valid(t *testing.T) {
	tests := []struct {
		name   string
		expiry time.Time
		want   bool
	}{
		{"valid well before expiry", time.Now().Add(24 * time.Hour), true},
		{"invalid once expired", time.Now().Add(-time.Hour), false},
		// Renewing early matters: a call that starts valid must not finish expired.
		{"invalid inside the refresh leeway", time.Now().Add(5 * time.Minute), false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			token := garmin.Token{AccessToken: jwtExpiring(t, test.expiry)}
			require.Equal(t, test.want, token.Valid())
		})
	}

	t.Run("invalid when there is no token at all", func(t *testing.T) {
		require.False(t, garmin.Token{}.Valid())
	})
}

func TestFileTokenStore(t *testing.T) {
	t.Run("round-trips a token", func(t *testing.T) {
		store := garmin.NewFileTokenStore(filepath.Join(t.TempDir(), "nested", "token.json"))
		saved := garmin.Token{AccessToken: "access", RefreshToken: "refresh", ClientID: "client"}

		require.NoError(t, store.Save(context.Background(), saved))
		loaded, err := store.Load(context.Background())

		require.NoError(t, err)
		require.Equal(t, saved, loaded)
	})

	t.Run("reports a missing file as ErrNoToken", func(t *testing.T) {
		store := garmin.NewFileTokenStore(filepath.Join(t.TempDir(), "absent.json"))

		_, err := store.Load(context.Background())

		require.ErrorIs(t, err, garmin.ErrNoToken)
	})

	t.Run("reads the field names python-garminconnect writes", func(t *testing.T) {
		// Tokens are bootstrapped with that client, so the on-disk format must stay compatible.
		path := filepath.Join(t.TempDir(), "token.json")
		require.NoError(t, writeFile(path, `{"di_token":"a","di_refresh_token":"b","di_client_id":"c"}`))

		loaded, err := garmin.NewFileTokenStore(path).Load(context.Background())

		require.NoError(t, err)
		require.Equal(t, "a", loaded.AccessToken)
		require.Equal(t, "b", loaded.RefreshToken)
		require.Equal(t, "c", loaded.ClientID)
	})
}

func TestRefreshingTokenSource(t *testing.T) {
	t.Run("returns a still-valid token without calling the network", func(t *testing.T) {
		valid := garmin.Token{
			AccessToken:  jwtExpiring(t, time.Now().Add(24*time.Hour)),
			RefreshToken: "refresh", ClientID: "client",
		}
		store := garmin.NewMemoryTokenStore(valid)
		source := garmin.NewRefreshingTokenSource(store, refuseAllRequests(t))

		got, err := source.Token(context.Background())

		require.NoError(t, err)
		require.Equal(t, valid.AccessToken, got.AccessToken)
	})

	t.Run("refreshes an expired token and persists the result", func(t *testing.T) {
		fresh := jwtExpiring(t, time.Now().Add(24*time.Hour))
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			require.NoError(t, r.ParseForm())
			require.Equal(t, "refresh_token", r.Form.Get("grant_type"))
			require.Equal(t, "old-refresh", r.Form.Get("refresh_token"))
			_, _ = fmt.Fprintf(w, `{"access_token":%q,"refresh_token":"new-refresh"}`, fresh)
		}))
		defer server.Close()

		store := garmin.NewMemoryTokenStore(garmin.Token{
			AccessToken:  jwtExpiring(t, time.Now().Add(-time.Hour)),
			RefreshToken: "old-refresh", ClientID: "client",
		})
		source := garmin.NewRefreshingTokenSource(store, redirectingClient(server.URL))

		got, err := source.Token(context.Background())
		require.NoError(t, err)
		require.Equal(t, fresh, got.AccessToken)

		// Garmin rotates the refresh token; losing it would strand the caller needing a new MFA login.
		stored, err := store.Load(context.Background())
		require.NoError(t, err)
		require.Equal(t, "new-refresh", stored.RefreshToken)
	})

	t.Run("keeps the old refresh token when the response omits one", func(t *testing.T) {
		fresh := jwtExpiring(t, time.Now().Add(24*time.Hour))
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprintf(w, `{"access_token":%q}`, fresh)
		}))
		defer server.Close()

		store := garmin.NewMemoryTokenStore(garmin.Token{
			AccessToken:  jwtExpiring(t, time.Now().Add(-time.Hour)),
			RefreshToken: "keep-me", ClientID: "client",
		})

		_, err := garmin.NewRefreshingTokenSource(store, redirectingClient(server.URL)).Token(context.Background())
		require.NoError(t, err)

		stored, err := store.Load(context.Background())
		require.NoError(t, err)
		require.Equal(t, "keep-me", stored.RefreshToken)
	})

	t.Run("reports ErrNoToken when nothing is stored", func(t *testing.T) {
		source := garmin.NewRefreshingTokenSource(garmin.NewMemoryTokenStore(garmin.Token{}), nil)

		_, err := source.Token(context.Background())

		require.ErrorIs(t, err, garmin.ErrNoToken)
	})
}

// --- helpers ---

// jwtExpiring builds an unsigned JWT carrying only an exp claim. The signature is never verified.
func jwtExpiring(t *testing.T, expiry time.Time) string {
	t.Helper()
	claims, err := json.Marshal(map[string]int64{"exp": expiry.Unix()})
	require.NoError(t, err)
	encode := base64.RawURLEncoding.EncodeToString
	return encode([]byte(`{"alg":"none"}`)) + "." + encode(claims) + ".signature"
}

func writeFile(path, contents string) error {
	return os.WriteFile(path, []byte(contents), 0o600)
}

func parseURL(raw string) (*url.URL, error) { return url.Parse(raw) }

// refuseAllRequests fails the test if any HTTP call is made.
func refuseAllRequests(t *testing.T) *http.Client {
	t.Helper()
	return &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		t.Errorf("unexpected HTTP request to %s", r.URL)
		return nil, fmt.Errorf("unexpected request")
	})}
}

// redirectingClient sends every request to the test server, whatever URL the code asks for. The
// token endpoint host is a constant in the package, so this is how it gets intercepted.
func redirectingClient(target string) *http.Client {
	return &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		redirected := *r
		parsed, err := parseURL(target)
		if err != nil {
			return nil, err
		}
		redirected.URL.Scheme, redirected.URL.Host = parsed.Scheme, parsed.Host
		return http.DefaultTransport.RoundTrip(&redirected)
	})}
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
