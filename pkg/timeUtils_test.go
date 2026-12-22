package pkg

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func Test_PrintTimeFormatted(t *testing.T) {
	date := time.Date(2019, 1, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name   string
		format string
		want   string
	}{
		{
			name:   "RFC3339 layout",
			format: time.RFC3339,
			want:   "2019-01-01T00:00:00Z",
		},
		{
			name:   "date only",
			format: time.DateOnly,
			want:   "2019-01-01",
		},
		{
			name:   "time only",
			format: time.TimeOnly,
			want:   "00:00:00",
		},
		{
			name:   "unix date",
			format: time.UnixDate,
			want:   "Tue Jan  1 00:00:00 UTC 2019",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, PrintTimeFormatted(date, tt.format))
		})
	}
}

// PrintUnix, PrintNow and PrintDate write directly to stdout, so we can only
// smoke-test them (must not panic). Redirecting os.Stdout would make these
// tests brittle; capturing output in the cmd package tests covers the
// user-visible formatting via cmd.OutOrStdout().
func Test_PrintUnix(t *testing.T) {
	date := time.Date(2019, 1, 1, 0, 0, 0, 0, time.UTC)
	assert.NotPanics(t, func() {
		PrintUnix(date, true, true)
	}, "PrintUnix() must not panic")
	assert.NotPanics(t, func() {
		PrintUnix(date, false, false)
	}, "PrintUnix() with all flags off must not panic")
}

func Test_PrintNow(t *testing.T) {
	assert.NotPanics(t, func() {
		PrintNow()
	}, "PrintNow() must not panic")
}

func Test_PrintDate(t *testing.T) {
	assert.NotPanics(t, func() {
		PrintDate(time.Now())
	}, "PrintDate() must not panic")
}

func Test_TimeInfo(t *testing.T) {
	info := TimeInfo()
	assert.NotNil(t, info)
	assert.NotNil(t, info.Now, "TimeInfo() must define Now")
	assert.NotEmpty(t, info.Format, "TimeInfo() must define a Format")
	assert.NotNil(t, info.TimeZoneInfo, "TimeInfo() must define TimeZoneInfo")
	assert.NotEmpty(t, info.TimeZoneInfo.Name, "zone info must have a Name")
}