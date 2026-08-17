# garmin-settings

A Go library and CLI for reading and writing **Garmin Connect device settings** over the cloud —
units, alerts, sync behaviour, training zones, alarms, and activity data screens.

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
| `garmin/settings` | the typed settings model: catalogue, values, sports, fields, data screens |
| `cmd/garmin-settings` | CLI over the library |

The split is deliberate: `garmin` knows about HTTP and OAuth and nothing about what a setting means;
`settings` knows the domain and nothing about transport. A consumer needing only raw API access can
import `garmin` alone.

## CLI

```
garmin-settings devices                     list registered devices
garmin-settings get <device-id> [filter]    show current settings, filtered by substring
garmin-settings set <device-id> <setting> <value>
                                            write any setting
garmin-settings search [term]               find setting names and their value types

garmin-settings screens <device-id>         show activity data screens
garmin-settings set-screen <device-id> <sport> <page> <field,field,...>
garmin-settings fields                      list known data field names
```

```console
$ garmin-settings set 1234567890 AUTO_SYNC_STEPS_BEFORE_SYNC 2500
DeviceSettingId.AUTO_SYNC_STEPS_BEFORE_SYNC = 2500

$ garmin-settings set 1234567890 HR_ZONE1_FLOOR 95 -sport running
```

A bare name that exists in more than one namespace is rejected with the candidates rather than
guessed at — `START_OF_WEEK` is both a device and a user setting.

## The catalogue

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

**Initial login is not yet implemented here.** An account with MFA cannot log in headlessly, and the
SSO challenge state cannot be serialised across a process boundary — login and MFA completion must
happen in one process. The intended shape is `Login` returning a `PendingLogin` held in memory, which
a long-lived host completes with a code from the user. For now, obtain the first token with
`python-garminconnect` and copy the file.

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
- **Deleting a setting is unsolved.** It needs a `StatefulenessSettingId.DELETED` tombstone against a
  *numeric* setting id, and that mapping is not yet known. Settings can be overwritten, not removed.

## Provenance

The API is undocumented and was mapped by systematic discovery — the device message queue, four
client libraries, service-root enumeration, `OPTIONS` verb probing, and response-code differences.
Full notes, including the endpoint map and the FIT settings channel, live in the `fenix-data-screens`
project of the personal knowledge vault.

Garmin can change any of this without notice.
