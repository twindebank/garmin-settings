package connect

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"

	"github.com/twindebank/garmin-settings/garmin"
)

// ErrUnknownEndpoint is returned for a name that is not in the catalogue.
var ErrUnknownEndpoint = errors.New("no such Garmin endpoint")

// Client calls the endpoints in the catalogue. It is safe for concurrent use.
type Client struct {
	api *garmin.Client

	mu          sync.Mutex
	displayName string
}

// New returns a Client that sends its requests through api.
func New(api *garmin.Client) *Client {
	return &Client{api: api}
}

// Endpoints returns the whole catalogue: the reads, then the writes.
func Endpoints() []Endpoint {
	return slices.Concat(reads, writes)
}

// Find looks an endpoint up by name.
func Find(name EndpointName) (Endpoint, error) {
	for _, endpoint := range Endpoints() {
		if endpoint.Name == name {
			return endpoint, nil
		}
	}
	return Endpoint{}, fmt.Errorf("%w: %q", ErrUnknownEndpoint, name)
}

// CallParams is the input to Call.
type CallParams struct {
	Endpoint EndpointName
	Values   map[string]string
	Body     json.RawMessage
}

// Call sends one request and returns Garmin's JSON. It returns nothing when Garmin has no data or sends no body.
func (c *Client) Call(ctx context.Context, params CallParams) (json.RawMessage, error) {
	endpoint, err := Find(params.Endpoint)
	if err != nil {
		return nil, err
	}
	if endpoint.Body == "" && len(params.Body) > 0 {
		return nil, fmt.Errorf("%s takes no body", endpoint.Name)
	}
	if endpoint.Body != "" && len(params.Body) == 0 {
		return nil, fmt.Errorf("%s needs a body: %s", endpoint.Name, endpoint.Body)
	}
	if len(params.Body) > 0 && !json.Valid(params.Body) {
		return nil, fmt.Errorf("the body for %s is not valid JSON", endpoint.Name)
	}

	// The route is checked before any request, so a bad value never costs a read of the current object.
	target, err := c.resolve(ctx, resolveParams{Endpoint: endpoint, Values: params.Values})
	if err != nil {
		return nil, err
	}

	body := params.Body
	if endpoint.EditsFrom != "" {
		current, err := c.Call(ctx, CallParams{Endpoint: endpoint.EditsFrom, Values: params.Values})
		if err != nil {
			return nil, fmt.Errorf("read the current values: %w", err)
		}
		if len(current) == 0 {
			return nil, fmt.Errorf("%s returned nothing to change", endpoint.EditsFrom)
		}
		body, err = mergeJSON(current, params.Body)
		if err != nil {
			return nil, fmt.Errorf("merge the changes for %s: %w", endpoint.Name, err)
		}
	}

	req := garmin.Request{Method: endpoint.Method, Path: target.Path, Query: target.Query}
	if len(body) > 0 {
		req.Body = body
	}
	rsp, err := c.api.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	if len(rsp) == 0 {
		return nil, nil
	}
	return rsp, nil
}

// --- helpers ---

type resolveParams struct {
	Endpoint Endpoint
	Values   map[string]string
}

func (c *Client) resolve(ctx context.Context, params resolveParams) (Target, error) {
	if err := params.Endpoint.check(params.Values); err != nil {
		return Target{}, err
	}
	var displayName string
	if strings.Contains(params.Endpoint.Path, "{"+displayNameParameter+"}") {
		name, err := c.readDisplayName(ctx)
		if err != nil {
			return Target{}, err
		}
		displayName = name
	}
	return params.Endpoint.Resolve(ResolveParams{Values: params.Values, DisplayName: displayName})
}

func (c *Client) readDisplayName(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.displayName != "" {
		return c.displayName, nil
	}
	var profile struct {
		DisplayName string `json:"displayName"`
	}
	req := garmin.Request{Method: http.MethodGet, Path: "/userprofile-service/socialProfile"}
	if err := c.api.DoJSON(ctx, req, &profile); err != nil {
		return "", fmt.Errorf("read the account's display name: %w", err)
	}
	if profile.DisplayName == "" {
		return "", errors.New("the Garmin account has no display name")
	}
	c.displayName = profile.DisplayName
	return c.displayName, nil
}

// mergeJSON lays changes over current. Objects merge field by field, and any other value replaces the old one.
func mergeJSON(current, changes json.RawMessage) (json.RawMessage, error) {
	var currentFields, changedFields map[string]json.RawMessage
	if err := json.Unmarshal(changes, &changedFields); err != nil {
		return nil, fmt.Errorf("the changes must be a JSON object: %w", err)
	}
	if err := json.Unmarshal(current, &currentFields); err != nil {
		return nil, fmt.Errorf("the current value is not a JSON object: %w", err)
	}
	for name, changed := range changedFields {
		if isObject(changed) && isObject(currentFields[name]) {
			merged, err := mergeJSON(currentFields[name], changed)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
			changed = merged
		}
		currentFields[name] = changed
	}
	return json.Marshal(currentFields)
}

func isObject(value json.RawMessage) bool {
	return strings.HasPrefix(strings.TrimSpace(string(value)), "{")
}
