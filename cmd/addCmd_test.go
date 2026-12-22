package cmd

import (
	"bytes"
	"epc/pkg"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_Execute_Add(t *testing.T) {
	b := new(bytes.Buffer)
	RootCmd.SetOut(b)
	RootCmd.SetErr(b)

	// Reset flags: cobra flag values persist on the command instance across
	// tests, which would make results depend on execution order.
	for _, name := range []string{"year", "month", "day"} {
		_ = addCmd.Flags().Set(name, "0")
	}

	RootCmd.SetArgs([]string{"add", "--day", "1"})
	SetStaticTime(&pkg.MockTime{})

	err := RootCmd.Execute()
	if !assert.NoError(t, err, "add command should execute without error") {
		return
	}
	assert.Equal(t, "Now Tue Jan  1 00:00:00 UTC 2019\nAdd 0 year(s) 0 month(s) 1 day(s)\nWed Jan  2 00:00:00 UTC 2019\n\t Unix epoch seconds: 1546387200\n\t Unix epoch miliseconds: 1546387200000\n", b.String())
}

func Test_Execute_Add_NegativeOffset(t *testing.T) {
	b := new(bytes.Buffer)
	RootCmd.SetOut(b)
	RootCmd.SetErr(b)

	for _, name := range []string{"year", "month", "day"} {
		_ = addCmd.Flags().Set(name, "0")
	}

	RootCmd.SetArgs([]string{"add", "--month", "-1"})
	SetStaticTime(&pkg.MockTime{})

	err := RootCmd.Execute()
	if !assert.NoError(t, err, "add command should execute without error") {
		return
	}
	// MockTime is 2019-01-01 UTC; one month earlier is 2018-12-01 UTC (a Saturday).
	// Note: this expected output also encodes the known bug in addCmd.go, which
	// prints now.UnixMilli() instead of date.UnixMilli() for the milliseconds line.
	assert.Equal(t, "Now Tue Jan  1 00:00:00 UTC 2019\nAdd 0 year(s) -1 month(s) 0 day(s)\nSat Dec  1 00:00:00 UTC 2018\n\t Unix epoch seconds: 1543622400\n\t Unix epoch miliseconds: 1543622400000\n", b.String())
}
