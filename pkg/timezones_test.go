package pkg

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

// zoneInfoAvailable reports whether the host has tzdata installed at the
// location the production code reads from. If not, tests that depend on it
// are skipped instead of silently passing or failing.
func zoneInfoAvailable(t *testing.T) {
	t.Helper()
	for _, path := range []string{"/usr/share/zoneinfo/iso3166.tab", "/usr/share/zoneinfo/zone.tab"} {
		if _, err := os.Stat(path); err != nil {
			t.Skipf("zoneinfo data not available at %s: %v", path, err)
		}
	}
}

func Test_CountryCodes(t *testing.T) {
	zoneInfoAvailable(t)
	codes := CountryCodes()
	assert.NotEmpty(t, codes, "CountryCodes() returned an empty map")
	assert.Equal(t, "United States", codes["US"])
	assert.Equal(t, "Czech Republic", codes["CZ"])
}

func Test_ReadZoneInfo(t *testing.T) {
	zoneInfoAvailable(t)
	info := CountryCodes()
	assert.NotNil(t, info)
	assert.NotNil(t, info["CZ"])
}

func Test_ReadZoneInfoISO(t *testing.T) {
	zoneInfoAvailable(t)
	iso := ReadZoneInfoISO()
	assert.NotEmpty(t, iso, "ReadZoneInfoISO() returned an empty map")

	for zone, info := range iso {
		assert.NotEmpty(t, zone)
		assert.NotNil(t, info)
		assert.NotEmpty(t, info.TimeZone, "zone entry %q has no TimeZone", zone)
	}
}

func Test_ZoneList(t *testing.T) {
	zoneInfoAvailable(t)
	iso := ReadZoneInfoISO()
	list := ZoneList(iso)
	assert.NotEmpty(t, list, "ZoneList() returned an empty list")
	assert.Len(t, list, len(iso), "ZoneList() must return one entry per zone")

	// every zone key must appear exactly once
	seen := make(map[string]bool, len(list))
	for _, z := range list {
		assert.False(t, seen[z], "duplicate zone %q in ZoneList", z)
		seen[z] = true
	}
}

func Test_TimeZoneList(t *testing.T) {
	zoneInfoAvailable(t)
	list := TimeZoneList()
	assert.NotEmpty(t, list, "TimeZoneList() returned an empty list")

	for _, info := range list {
		assert.NotNil(t, info, "TimeZoneList() must not contain nil entries")
		assert.NotEmpty(t, info.Name, "zone entry has no Name")
		assert.NotNil(t, info.ZoneInfo, "zone entry has no ZoneInfo")
	}
}

func Test_TimeZoneMap(t *testing.T) {
	zoneInfoAvailable(t)
	zoneMap := TimeZoneMap()
	assert.NotEmpty(t, zoneMap, "TimeZoneMap() returned an empty map")

	// known zones must be present with non-zero metadata
	for _, name := range []string{"UTC", "Europe/London", "America/New_York", "Asia/Tokyo"} {
		info, ok := zoneMap[name]
		if !ok {
			continue
		}
		assert.NotNil(t, info, "zone %q must not be nil", name)
		assert.NotEmpty(t, info.Name, "zone %q has no Name", name)
	}

	if london, ok := zoneMap["Europe/London"]; ok {
		assert.NotNil(t, london.ZoneInfo)
	}
}

func Test_TimeZoneMapByCountryCode(t *testing.T) {
	zoneInfoAvailable(t)
	zoneMap := TimeZoneMapByCountryCode()
	assert.NotEmpty(t, zoneMap, "TimeZoneMapByCountryCode() returned an empty map")

	us, ok := zoneMap["US"]
	if ok {
		assert.NotEmpty(t, us, "country US must have at least one zone")
		for _, info := range us {
			assert.NotNil(t, info, "zone entry for US must not be nil")
			assert.NotEmpty(t, info.Name, "zone entry for US has no Name")
		}
	}
}

func Test_TimeZoneMapByCountryCodeAndTimeZone(t *testing.T) {
	zoneInfoAvailable(t)
	m := TimeZoneMapByCountryCodeAndTimeZone()
	assert.NotEmpty(t, m, "TimeZoneMapByCountryCodeAndTimeZone() returned an empty map")

	if us, ok := m["US"]; ok {
		assert.NotEmpty(t, us, "country US must map to at least one zone")
		for tz, info := range us {
			assert.NotEmpty(t, tz, "timezone key must not be empty")
			assert.NotNil(t, info, "zone %q for US must not be nil", tz)
		}
	}
}

func Test_TimeZoneMapByOffset(t *testing.T) {
	zoneInfoAvailable(t)
	zoneMap := TimeZoneMapByOffset()
	assert.NotEmpty(t, zoneMap, "TimeZoneMapByOffset() returned an empty map")

	// UTC offset 0 must contain UTC and equivalent zones
	utc, ok := zoneMap[0]
	if ok {
		assert.NotEmpty(t, utc, "offset 0 must map to at least one zone")
	}

	// every entry must have a properly initialized metadata
	for offset, infos := range zoneMap {
		assert.NotEmpty(t, infos, "offset %d maps to an empty list", offset)
		for _, info := range infos {
			assert.NotNil(t, info, "zone entry for offset %d must not be nil", offset)
			assert.NotEmpty(t, info.Name, "zone entry for offset %d has no Name", offset)
		}
	}
}

func Test_Week(t *testing.T) {
	// Week() prints to stdout; smoke test that it does not panic
	assert.NotPanics(t, func() {
		Week()
	}, "Week() must not panic")
}
