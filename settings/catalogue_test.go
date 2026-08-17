package settings_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/twindebank/garmin-settings/settings"
)

func TestResolve(t *testing.T) {
	t.Run("accepts a fully-qualified id", func(t *testing.T) {
		definition, err := settings.Resolve("DeviceSettingId.TIME_FORMAT")

		require.NoError(t, err)
		require.Equal(t, settings.TimeFormat, definition.ID)
		require.Equal(t, settings.KindString, definition.Kind)
	})

	t.Run("accepts a bare name", func(t *testing.T) {
		definition, err := settings.Resolve("BACKLIGHT_MODE")

		require.NoError(t, err)
		require.Equal(t, settings.BacklightMode, definition.ID)
	})

	t.Run("is case-insensitive", func(t *testing.T) {
		definition, err := settings.Resolve("backlight_mode")

		require.NoError(t, err)
		require.Equal(t, settings.BacklightMode, definition.ID)
	})

	t.Run("reports an unknown name", func(t *testing.T) {
		_, err := settings.Resolve("NOT_A_SETTING")

		require.Error(t, err)
		require.ErrorAs(t, err, new(*settings.UnknownSettingError))
	})

	t.Run("refuses an ambiguous bare name", func(t *testing.T) {
		// START_OF_WEEK exists in both the device and user namespaces; guessing would silently
		// write the wrong one.
		_, err := settings.Resolve("START_OF_WEEK")

		require.Error(t, err)
		var ambiguous *settings.AmbiguousSettingError
		require.ErrorAs(t, err, &ambiguous)
		require.ElementsMatch(t,
			[]string{"DeviceSettingId.START_OF_WEEK", "UserSettingId.START_OF_WEEK"},
			ambiguous.Candidates)
	})
}

func TestParseValue(t *testing.T) {
	tests := []struct {
		name   string
		id     string
		raw    string
		verify func(*testing.T, settings.Value)
	}{
		{"string", "DeviceSettingId.TIME_FORMAT", "time_twenty_four_hr", func(t *testing.T, v settings.Value) {
			got, ok := v.String()
			require.True(t, ok)
			require.Equal(t, "time_twenty_four_hr", got)
		}},
		{"int", "DeviceSettingId.AUTO_SYNC_STEPS_BEFORE_SYNC", "2500", func(t *testing.T, v settings.Value) {
			got, ok := v.Int()
			require.True(t, ok)
			require.Equal(t, 2500, got)
		}},
		{"bool", "DeviceSettingId.DND_ENABLED", "true", func(t *testing.T, v settings.Value) {
			got, ok := v.Bool()
			require.True(t, ok)
			require.True(t, got)
		}},
		{"double", "UserSettingId.WEIGHT", "72.5", func(t *testing.T, v settings.Value) {
			got, ok := v.Float()
			require.True(t, ok)
			require.InDelta(t, 72.5, got, 0.001)
		}},
	}
	for _, test := range tests {
		t.Run("parses a "+test.name, func(t *testing.T) {
			definition, err := settings.Resolve(test.id)
			require.NoError(t, err)

			value, err := settings.ParseValue(definition, test.raw)

			require.NoError(t, err)
			require.Equal(t, settings.ClassScalar, value.Class, "class must be set or the server rejects the write")
			test.verify(t, value)
		})
	}

	t.Run("rejects a value of the wrong type", func(t *testing.T) {
		definition, err := settings.Resolve("DeviceSettingId.AUTO_SYNC_STEPS_BEFORE_SYNC")
		require.NoError(t, err)

		_, err = settings.ParseValue(definition, "not-a-number")

		require.Error(t, err)
		require.Contains(t, err.Error(), "wants an integer")
	})

	t.Run("refuses to write a derived setting", func(t *testing.T) {
		definition, err := settings.Resolve("DerivedSettingId.AGE")
		require.NoError(t, err)

		_, err = settings.ParseValue(definition, "40")

		require.Error(t, err)
		require.Contains(t, err.Error(), "derived by Garmin")
	})

	t.Run("refuses a structured kind", func(t *testing.T) {
		definition, err := settings.Resolve("AlarmSettingId.ALARMS")
		require.NoError(t, err)

		_, err = settings.ParseValue(definition, "anything")

		require.ErrorAs(t, err, new(*settings.UnsupportedKindError))
	})
}

func TestScopeToActivity(t *testing.T) {
	t.Run("attaches sport attributes", func(t *testing.T) {
		definition, err := settings.Resolve("SportSettingId.HR_ZONE1_FLOOR")
		require.NoError(t, err)
		require.True(t, definition.Scoped, "zone floors are per-activity")

		value, err := settings.ParseValue(definition, "95")
		require.NoError(t, err)

		scoped := settings.ScopeToActivity(value, settings.Activity{
			Sport: settings.SportRunning, SubSport: settings.SubSportTrail,
		})

		sport, ok := scoped.Attribute(settings.AttributeSport)
		require.True(t, ok)
		gotSport, ok := sport.Int()
		require.True(t, ok)
		require.Equal(t, int(settings.SportRunning), gotSport)

		subSport, ok := scoped.Attribute(settings.AttributeSubSport)
		require.True(t, ok)
		gotSubSport, ok := subSport.Int()
		require.True(t, ok)
		require.Equal(t, int(settings.SubSportTrail), gotSubSport)
	})
}

func TestCatalogue(t *testing.T) {
	t.Run("covers every namespace seen on real devices", func(t *testing.T) {
		namespaces := map[settings.Namespace]int{}
		for _, definition := range settings.Catalogue() {
			namespaces[definition.ID.Namespace()]++
		}

		for _, namespace := range []settings.Namespace{
			settings.NamespaceDevice, settings.NamespaceSport, settings.NamespaceUser,
			settings.NamespaceAlarm, settings.NamespaceDerived, settings.NamespaceExecution,
		} {
			require.NotZero(t, namespaces[namespace], "no settings catalogued for %s", namespace)
		}
	})

	t.Run("marks per-activity settings as scoped", func(t *testing.T) {
		for _, definition := range settings.Catalogue() {
			if definition.ID.Namespace() == settings.NamespaceSport {
				require.True(t, definition.Scoped, "%s should be scoped", definition.ID)
			}
		}
	})

	t.Run("search narrows by substring", func(t *testing.T) {
		matches := settings.Search("BACKLIGHT")

		require.Len(t, matches, 1)
		require.Equal(t, settings.BacklightMode, matches[0].ID)
	})
}
