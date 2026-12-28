// Command garmin-settings inspects and updates Garmin Connect device settings.
//
// Authentication uses a cached OAuth token; see README.md for how to obtain one. The token is
// refreshed automatically and written back, so ordinary use needs no credentials and no MFA.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/twindebank/garmin-settings/connect"
	"github.com/twindebank/garmin-settings/garmin"
	"github.com/twindebank/garmin-settings/settings"
)

const usage = `garmin-settings — manage Garmin Connect device settings

Usage:
  garmin-settings login                         sign in and cache a token (prompts for MFA)
  garmin-settings devices                       list registered devices
  garmin-settings get <device-id> [filter]      show current settings, filtered by substring
  garmin-settings set <device-id> <setting> <value>
                                                write any setting, e.g. TIME_FORMAT time_twenty_four_hr
  garmin-settings search [term]                 find setting names and their value types

  garmin-settings screens <device-id>           show activity data screens
  garmin-settings set-screen <device-id> <sport> <page> <field,field,...>
                                                write one data screen
  garmin-settings remove-screen <device-id> <sport> <page>
                                                remove one data screen
  garmin-settings fields                        list known data field names

  garmin-settings endpoints [term]              list the Garmin Connect endpoints 'call' takes
  garmin-settings call <endpoint> [name=value ...] [-body <json>]
                                                call one endpoint and print its JSON

Flags:
  -token <path>    token file (default $GARMIN_TOKEN or ~/.config/garmin-settings/token.json)
  -sport <name>    scope a per-activity setting to a sport (for 'set')
`

func main() {
	if err := run(); err != nil {
		// The only unchecked write in the program, deliberately: if stderr itself cannot be written
		// to there is nowhere left to report that, and the non-zero exit status still signals the
		// failure. Everywhere else uses output, which keeps its first write error.
		fmt.Fprintf(os.Stderr, "error: %v\n", err) //nolint:errcheck // nowhere to report a stderr failure
		os.Exit(1)
	}
}

func run() error {
	tokenPath := flag.String("token", defaultTokenPath(), "path to the token file")
	sportName := flag.String("sport", "", "scope a per-activity setting to this sport")
	flag.Usage = func() { fmt.Fprint(os.Stderr, usage) }
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		flag.Usage()
		return errors.New("no command given")
	}

	// Ctrl-C should abort in-flight requests rather than leave a half-applied write.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// `fields` and `search` are pure local data, so they must not require a token.
	switch args[0] {
	case "fields":
		stdout := newOutput(os.Stdout)
		for _, field := range settings.KnownFields() {
			stdout.println(field)
		}
		return stdout.Err()
	case "search":
		term := ""
		if len(args) > 1 {
			term = args[1]
		}
		return searchSettings(term)
	case "endpoints":
		term := ""
		if len(args) > 1 {
			term = args[1]
		}
		return listEndpoints(term)
	}

	store := garmin.NewFileTokenStore(*tokenPath)

	// login writes the token rather than consuming one, so it runs before the client is built.
	if args[0] == "login" {
		return login(ctx, store, *tokenPath)
	}

	api, err := garmin.New(garmin.Options{TokenSource: garmin.NewRefreshingTokenSource(store, nil)})
	if err != nil {
		return fmt.Errorf("build client: %w", err)
	}
	client := settings.NewClient(api)

	switch args[0] {
	case "devices":
		return listDevices(ctx, api)
	case "get":
		return getSettings(ctx, client, args[1:])
	case "set":
		return setSetting(ctx, api, client, args[1:], *sportName)
	case "screens":
		return listScreens(ctx, client, args[1:])
	case "set-screen":
		return setScreen(ctx, api, client, args[1:])
	case "remove-screen":
		return removeScreen(ctx, api, client, args[1:])
	case "call":
		return callEndpoint(ctx, connect.New(api), args[1:])
	default:
		flag.Usage()
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func listDevices(ctx context.Context, api *garmin.Client) error {
	devices, err := api.Devices(ctx)
	if err != nil {
		return err
	}
	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "DEVICE ID\tAPPLICATION KEY\tNAME\tFIRMWARE")
	for _, device := range devices {
		fmt.Fprintf(writer, "%d\t%s\t%s\t%s\n",
			device.DeviceID, device.ApplicationKey, device.ProductName, device.FirmwareVersion)
	}
	return writer.Flush()
}

func getSettings(ctx context.Context, client *settings.Client, args []string) error {
	if len(args) < 1 {
		return errors.New("get: need a device id")
	}
	deviceID, err := parseDeviceID(args[0])
	if err != nil {
		return err
	}
	filter := ""
	if len(args) > 1 {
		filter = strings.ToUpper(args[1])
	}

	document, err := client.Get(ctx, deviceID)
	if err != nil {
		return err
	}

	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "SETTING\tVALUE")
	for _, value := range document.Values {
		if filter != "" && !strings.Contains(strings.ToUpper(string(value.ID)), filter) {
			continue
		}
		fmt.Fprintf(writer, "%s\t%s\n", value.ID, describe(value))
	}
	return writer.Flush()
}

// login signs in and caches a token. Credentials come from the environment so they never appear in
// shell history or the process list.
func login(ctx context.Context, store garmin.TokenStore, tokenPath string) error {
	email, password := os.Getenv("GARMIN_EMAIL"), os.Getenv("GARMIN_PASSWORD")
	if email == "" || password == "" {
		return errors.New("login: set GARMIN_EMAIL and GARMIN_PASSWORD")
	}

	stderr, stdout := newOutput(os.Stderr), newOutput(os.Stdout)
	stderr.println("signing in...")
	result, err := garmin.Login(ctx, garmin.LoginOptions{
		Credentials: garmin.Credentials{Email: email, Password: password},
	})
	if err != nil {
		return err
	}

	token := result.Token
	if result.MFARequired() {
		// The challenge lives on this pending value, so the code has to be read here in-process.
		destination := result.Pending.SentTo
		if destination == "" {
			destination = string(result.Pending.Method)
		}
		stderr.printf("MFA required (%s). Enter the code: ", destination)

		code, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			return fmt.Errorf("read MFA code: %w", err)
		}
		token, err = result.Pending.Complete(ctx, strings.TrimSpace(code))
		if err != nil {
			return err
		}
	}

	if err := store.Save(ctx, token); err != nil {
		return fmt.Errorf("save token: %w", err)
	}
	expiry, err := token.Expiry()
	if err != nil {
		return fmt.Errorf("signed in but the token looks malformed: %w", err)
	}
	stdout.printf("signed in; token cached to %s (expires %s)\n", tokenPath, expiry.Format(time.RFC3339))
	return errors.Join(stderr.Err(), stdout.Err())
}

func searchSettings(term string) error {
	matches := settings.Search(term)
	if len(matches) == 0 {
		return fmt.Errorf("no known setting matches %q", term)
	}
	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "SETTING\tTYPE\tNOTES")
	for _, definition := range matches {
		var notes []string
		if definition.Scoped {
			notes = append(notes, "per-activity (needs -sport)")
		}
		if definition.ReadOnly {
			notes = append(notes, "read-only")
		}
		fmt.Fprintf(writer, "%s\t%s\t%s\n", definition.ID, definition.Kind, strings.Join(notes, ", "))
	}
	return writer.Flush()
}

func setSetting(
	ctx context.Context,
	api *garmin.Client,
	client *settings.Client,
	args []string,
	sportName string,
) error {
	if len(args) < 3 {
		return errors.New("set: need <device-id> <setting> <value>")
	}
	deviceID, err := parseDeviceID(args[0])
	if err != nil {
		return err
	}
	definition, err := settings.Resolve(args[1])
	if err != nil {
		return err
	}
	value, err := settings.ParseValue(definition, args[2])
	if err != nil {
		return err
	}

	if definition.Scoped {
		if sportName == "" {
			return fmt.Errorf("%s is a per-activity setting; pass -sport", definition.ID)
		}
		sport, err := settings.ParseSport(sportName)
		if err != nil {
			return err
		}
		value = settings.ScopeToActivity(value, settings.Activity{Sport: sport})
	} else if sportName != "" {
		return fmt.Errorf("%s is not a per-activity setting; drop -sport", definition.ID)
	}

	device, err := api.Device(ctx, deviceID)
	if err != nil {
		return err
	}

	before, err := client.Get(ctx, deviceID)
	if err != nil {
		return err
	}
	warnings := newOutput(os.Stderr)
	if _, exists := before.Find(definition.ID); !exists {
		// Writing a setting that has never been set cannot be undone: Garmin has no way to return
		// it to unset. Worth saying out loud before it happens.
		warnings.printf(
			"warning: %s is currently unset on this device; writing it cannot be undone\n", definition.ID)
	}

	result, err := client.Set(ctx, settings.SetParams{
		DeviceID:       deviceID,
		ApplicationKey: device.ApplicationKey,
		Values:         []settings.Value{value},
	})
	if err != nil {
		return err
	}

	written, ok := result.Find(definition.ID)
	if !ok {
		return fmt.Errorf("wrote %s but the server did not echo it back", definition.ID)
	}
	stdout := newOutput(os.Stdout)
	stdout.printf("%s = %s\n", definition.ID, describe(written))
	stdout.println("note: the change reaches the watch on its next sync; there is no way to force one")
	return errors.Join(warnings.Err(), stdout.Err())
}

func listScreens(ctx context.Context, client *settings.Client, args []string) error {
	if len(args) < 1 {
		return errors.New("screens: need a device id")
	}
	deviceID, err := parseDeviceID(args[0])
	if err != nil {
		return err
	}

	document, err := client.Get(ctx, deviceID)
	if err != nil {
		return err
	}
	screens := settings.DataScreens(document)
	if len(screens) == 0 {
		stdout := newOutput(os.Stdout)
		stdout.println("no data screens configured on this device")
		return stdout.Err()
	}
	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "ACTIVITY\tPAGE\tZONES\tFIELDS")
	for _, screen := range screens {
		fields := make([]string, 0, len(screen.Fields))
		for _, field := range screen.Fields {
			fields = append(fields, string(field))
		}
		fmt.Fprintf(writer, "%s\t%d\t%d\t%s\n",
			screen.Activity, screen.Page, screen.Zones, strings.Join(fields, ", "))
	}
	return writer.Flush()
}

func setScreen(ctx context.Context, api *garmin.Client, client *settings.Client, args []string) error {
	if len(args) < 4 {
		return errors.New("set-screen: need <device-id> <sport> <page> <field,field,...>")
	}
	deviceID, err := parseDeviceID(args[0])
	if err != nil {
		return err
	}
	sport, err := settings.ParseSport(args[1])
	if err != nil {
		return err
	}
	page, err := strconv.Atoi(args[2])
	if err != nil {
		return fmt.Errorf("parse page %q: %w", args[2], err)
	}

	var fields []settings.Field
	for _, name := range strings.Split(args[3], ",") {
		fields = append(fields, settings.Field(strings.ToUpper(strings.TrimSpace(name))))
	}

	// The application key must match the device, so look it up rather than making the caller supply it.
	device, err := api.Device(ctx, deviceID)
	if err != nil {
		return err
	}

	screen := settings.DataScreen{
		Activity: settings.Activity{Sport: sport},
		Page:     page,
		Fields:   fields,
		Zones:    len(fields),
	}
	warnings := newOutput(os.Stderr)
	for _, unknown := range screen.UnknownFields() {
		warnings.printf("warning: %q is not a known field name; the server may reject it\n", unknown)
	}

	written, err := client.SetDataScreen(ctx, settings.SetDataScreenParams{
		DeviceID:       deviceID,
		ApplicationKey: device.ApplicationKey,
		Screen:         screen,
	})
	if err != nil {
		return err
	}
	stdout := newOutput(os.Stdout)
	stdout.printf("wrote %s\n", written)
	stdout.println("note: the change reaches the watch on its next sync; there is no way to force one")
	return errors.Join(warnings.Err(), stdout.Err())
}

func removeScreen(ctx context.Context, api *garmin.Client, client *settings.Client, args []string) error {
	if len(args) < 3 {
		return errors.New("remove-screen: need <device-id> <sport> <page>")
	}
	deviceID, err := parseDeviceID(args[0])
	if err != nil {
		return err
	}
	sport, err := settings.ParseSport(args[1])
	if err != nil {
		return err
	}
	page, err := strconv.Atoi(args[2])
	if err != nil {
		return fmt.Errorf("parse page %q: %w", args[2], err)
	}
	device, err := api.Device(ctx, deviceID)
	if err != nil {
		return err
	}
	removed, err := client.RemoveDataScreen(ctx, settings.RemoveDataScreenParams{
		DeviceID:       deviceID,
		ApplicationKey: device.ApplicationKey,
		Activity:       settings.Activity{Sport: sport},
		Page:           page,
	})
	if err != nil {
		return err
	}
	stdout := newOutput(os.Stdout)
	stdout.printf("removed %s\n", removed)
	stdout.println("note: the change reaches the watch on its next sync; there is no way to force one")
	return stdout.Err()
}

func listEndpoints(term string) error {
	stdout := newOutput(os.Stdout)
	for _, endpoint := range connect.Endpoints() {
		if !strings.Contains(string(endpoint.Name)+" "+endpoint.Description, term) {
			continue
		}
		var parameters []string
		for _, parameter := range endpoint.Parameters() {
			name := parameter.Name
			if !parameter.Required {
				name = "[" + name + "]"
			}
			parameters = append(parameters, name)
		}
		stdout.printf("%s (%s) %s\n    %s\n", endpoint.Name, endpoint.Effect, strings.Join(parameters, " "), endpoint.Description)
		if endpoint.Body != "" {
			stdout.printf("    body: %s\n", endpoint.Body)
		}
	}
	return stdout.Err()
}

func callEndpoint(ctx context.Context, client *connect.Client, args []string) error {
	if len(args) < 1 {
		return errors.New("call: need an endpoint name; 'endpoints' lists them")
	}
	params := connect.CallParams{Endpoint: connect.EndpointName(args[0]), Values: map[string]string{}}
	for i := 1; i < len(args); i++ {
		if args[i] == "-body" {
			if i+1 == len(args) {
				return errors.New("call: -body needs a JSON value")
			}
			i++
			params.Body = json.RawMessage(args[i])
			continue
		}
		name, value, found := strings.Cut(args[i], "=")
		if !found {
			return fmt.Errorf("call: %q is not name=value", args[i])
		}
		params.Values[name] = value
	}
	rsp, err := client.Call(ctx, params)
	if err != nil {
		return err
	}
	if len(rsp) == 0 {
		// On stderr, so a script reading the JSON gets none.
		fmt.Fprintln(os.Stderr, "Garmin returned no data")
		return nil
	}
	stdout := newOutput(os.Stdout)
	stdout.println(string(rsp))
	return stdout.Err()
}

// --- helpers ---

func parseDeviceID(raw string) (garmin.DeviceID, error) {
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse device id %q: %w", raw, err)
	}
	return garmin.DeviceID(value), nil
}

// describe renders whichever value slot is populated.
func describe(value settings.Value) string {
	if text, ok := value.String(); ok {
		return text
	}
	if number, ok := value.Int(); ok {
		return strconv.Itoa(number)
	}
	if flag, ok := value.Bool(); ok {
		return strconv.FormatBool(flag)
	}
	if number, ok := value.Float(); ok {
		return strconv.FormatFloat(number, 'g', -1, 64)
	}
	if value.PageDTO != nil {
		return fmt.Sprintf("%v", value.PageDTO.DisplayFields)
	}
	if len(value.StringMap) > 0 {
		return fmt.Sprintf("%v", value.StringMap)
	}
	return "(empty)"
}

func defaultTokenPath() string {
	if path := os.Getenv("GARMIN_TOKEN"); path != "" {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		// Fall back to the working directory rather than failing before flag parsing; an unusable
		// path surfaces as a clear "no token" error later.
		return "token.json"
	}
	return filepath.Join(home, ".config", "garmin-settings", "token.json")
}
