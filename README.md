# garmin-settings

A Go library and CLI for **Garmin Connect**. It reads and writes device settings, such as units, alerts, alarms and
activity data screens. It also reads activities, sleep, health and fitness data, and manages workouts, courses, the
training calendar, gear and goals.

131 settings are catalogued with their value types, so any of them can be set generically. No cable,
no phone, no `mitmproxy`.

```go
client := settings.NewClient(api)

// Any setting, by name.
definition, _ := settings.Resolve("TIME_FORMAT")
value, _ := settings.ParseValue(definition, "time_twenty_four_hr")
client.Set(ctx, settings.SetParams{
    DeviceID: deviceID, ApplicationKey: "fenix8Pro51mm",
    Values: []settings.Value{value},
})

// Activity data screens get a typed helper, since they span two setting values.
client.SetDataScreen(ctx, settings.SetDataScreenParams{
    DeviceID: deviceID, ApplicationKey: "fenix8Pro51mm",
    Screen: settings.DataScreen{
        Activity: settings.Activity{Sport: settings.SportRunning},
        Page:     1,
        Fields:   []settings.Field{settings.FieldPace, settings.FieldHeartRate, settings.FieldDistance},
        Zones:    3,
    },
})
```

## Layout

| Package | Responsibility |
|---|---|
| `garmin` | authentication, token refresh and persistence, request plumbing, device listing |
| `settings` | the typed settings model: catalogue, values, sports, fields, data screens |
| `connect` | everything that is not a device setting: the endpoint list, workouts, courses and files |
| `cmd/garmin-settings` | CLI over the library |

The split is deliberate: `garmin` knows about HTTP and OAuth and nothing about what a setting means;
`settings` knows the domain and nothing about transport. A consumer needing only raw API access can
import `garmin` alone.

## CLI

```
garmin-settings login                       sign in and cache a token (prompts for MFA)
garmin-settings devices                     list registered devices
garmin-settings get <device-id> [filter]    show current settings, filtered by substring
garmin-settings set <device-id> <setting> <value>
                                            write any setting
garmin-settings search [term]               find setting names and their value types

garmin-settings screens <device-id>         show activity data screens
garmin-settings set-screen <device-id> <sport> <page> <field,field,...>
garmin-settings remove-screen <device-id> <sport> <page>
garmin-settings fields                      list known data field names

garmin-settings endpoints [term]            list the endpoints 'call' takes
garmin-settings call <endpoint> [name=value ...] [-body <json>]
```

```console
$ garmin-settings set 1234567890 AUTO_SYNC_STEPS_BEFORE_SYNC 2500
DeviceSettingId.AUTO_SYNC_STEPS_BEFORE_SYNC = 2500

$ garmin-settings set 1234567890 HR_ZONE1_FLOOR 95 -sport running
```

A bare name that exists in more than one namespace is rejected with the candidates rather than
guessed at — `START_OF_WEEK` is both a device and a user setting.

```console
$ garmin-settings call sleep.day date=2026-01-31
$ garmin-settings call workouts.schedule workout_id=123 -body '{"date":"2026-02-01"}'
```

## Garmin Connect endpoints

`connect.Endpoints()` lists the routes `Client.Call` can use, each with its parameters, a description and an
`Effect`: `read`, `change` or `erase`. An `erase` deletes or overwrites something Garmin keeps no copy of.
`Endpoint.CallEffect` also reads the body, since replacing a workout's steps is an erase and renaming it is a change.

```go
client := connect.New(api)

night, err := client.Call(ctx, connect.CallParams{
    Endpoint: "sleep.day", Values: map[string]string{"date": "2026-01-31"},
})

workout, err := client.CreateWorkout(ctx, connect.Workout{
    Name: "3 x 1 km", Sport: connect.WorkoutRunning,
    Steps: []connect.Step{
        {Kind: connect.StepWarmup, Seconds: 600},
        {Kind: connect.StepRepeat, Times: 3, Steps: []connect.Step{
            {Kind: connect.StepInterval, Metres: 1000, Pace: &connect.PaceRange{Fast: "4:20", Slow: "4:40"}},
            {Kind: connect.StepRecovery, Seconds: 120},
        }},
        {Kind: connect.StepCooldown},
    },
})
```

- Some routes only take a whole object. `Call` reads the current one and merges in the fields it was given.
- `ImportCourse` saves a GPX, TCX or FIT route as a private course.
- `Download` fetches an activity, course or workout as a file.
- Garmin accepts a strength exercise name that does not exist. `CheckExercises` finds those before saving.
- Garmin answers HTTP 429 to deleting a course that was only just saved.

## The settings catalogue

Every setting carries its value `Kind` (`int`, `string`, `bool`, `double`, …), whether it is
**scoped** to an activity, and whether it is **read-only** (Garmin derives it). That metadata is
what makes a generic `set` possible: `ParseValue` uses the kind to populate the right slot.

`Catalogue()`, `Search()` and `Resolve()` expose it. The 131 entries were observed across a fenix 8
Pro, fenix 6X Pro and Edge 1040 — a lower bound on what Garmin defines, not the closed set, which is
why unknown IDs still pass through.

## Authentication

Garmin uses OAuth with a short-lived access token (~26h) and a long-lived refresh token. The library
refreshes automatically and writes the rotated token back, so ordinary use needs **no credentials and
no MFA**.

Tokens are read from `$GARMIN_TOKEN`, or `~/.config/garmin-settings/token.json`, in the same JSON
format `python-garminconnect` writes — so a token bootstrapped there works unchanged.

`TokenStore` and `TokenSource` are interfaces. `FileTokenStore` persists to disk; `MemoryTokenStore`
suits a host that keeps the token in its own encrypted store.

### Signing in

```console
$ export GARMIN_EMAIL=... GARMIN_PASSWORD=...
$ garmin-settings login
signing in...
MFA required (a***@example.com). Enter the code: 123456
signed in; token cached to ~/.config/garmin-settings/token.json
```

`Login` drives Garmin's SSO widget flow: embed page, CSRF, credential POST, then a CAS service
ticket redeemed for an OAuth token. Credentials come from the environment so they never reach shell
history.

**MFA is a two-step API by necessity.** `Login` returns a `LoginResult`; if `MFARequired()` is true,
its `Pending` field holds a live SSO session — cookies plus the challenge page — which **cannot be
serialised or handed to another process**. Whoever collects the code must call `Complete` on that
same value:

```go
result, err := garmin.Login(ctx, garmin.LoginOptions{Credentials: creds})
if result.MFARequired() {
    fmt.Println("code sent to", result.Pending.SentTo) // masked destination
    token, err = result.Pending.Complete(ctx, code)
}
```

A long-lived host — an MCP server, a CLI blocked on stdin — can hold the pending login across turns
and pass a code through whenever the user supplies it. A process that exits between the two steps
cannot resume the login and must start again.

Two details worth keeping if this is ever rewritten: there is a deliberate delay between loading the
sign-in form and posting to it (Garmin's WAF blocks an instant POST), and Garmin does not always send
an email/SMS code during the credential POST, so delivery is explicitly requested when the challenge
page does not report one already sent.

## Things the API does that will surprise you

- **Writes are deltas.** Sending one `SettingValue` leaves the others untouched. No read-modify-write
  of the whole document.
- **Writing an unset setting is a one-way door.** A setting that starts null can never be returned to
  null. The CLI warns before doing it.
- **String settings are not validated.** `TIME_FORMAT` will happily accept `"0"`. Data screen fields
  *are* validated — a bad name fails the whole request with HTTP 500.
- **`Accept` matters.** Several routes return 406 rather than 404 for the wrong content type. The
  settings FIT file is only served as `application/octet-stream`.
- **Zones and field count can differ.** Garmin stores more fields than the layout renders; the extras
  are ignored. `DataScreen.Validate` only rejects the impossible direction.
- **There is no way to force a sync.** The cloud cannot push to the watch — the watch collects changes
  when it next syncs via the phone. `synchronizer-service` is read-only.
- **A data screen can be removed, other settings cannot.** `RemoveDataScreen` writes an empty field list and a zone
  count of 0, which is how Garmin stores a screen removed on the watch. Any other setting can only be overwritten.

## Provenance

The API is undocumented and was mapped by systematic discovery — the device message queue, four
client libraries, service-root enumeration, `OPTIONS` verb probing, and response-code differences.
Full notes, including the endpoint map and the FIT settings channel, live in the `fenix-data-screens`
project of the personal knowledge vault.

Garmin can change any of this without notice.
