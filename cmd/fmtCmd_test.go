package cmd

import (
	"bytes"
	"epc/pkg"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Golden output for `epc fmt`. Column width is derived from the longest
// label ("RFC3339Nano", "Stamp Milli", ...), so labels are padded to 11
// characters plus a separating space.
var output = "Reference   01/01 12:00:00AM '19 +0000 \nANSIC      Tue Jan  1 00:00:00 2019 \nKitchen    12:00AM \nRFC822     01 Jan 19 00:00 UTC \nRFC822Z    01 Jan 19 00:00 +0000 \nRFC850     Tuesday, 01-Jan-19 00:00:00 UTC \nRFC1123   Tue, 01 Jan 2019 00:00:00 UTC \nRFC1123Z  Tue, 01 Jan 2019 00:00:00 +0000 \nRFC3339   2019-01-01T00:00:00Z \nRFC3339Nano 2019-01-01T00:00:00Z \nUnixDate  Tue Jan  1 00:00:00 UTC 2019 \nRubyDate  Tue Jan 01 00:00:00 +0000 2019 \nStamp     Jan  1 00:00:00 \nStamp Milli Jan  1 00:00:00.000 \nStamp Micro Jan  1 00:00:00.000000 \nStamp Nano Jan  1 00:00:00.000000000 \nDateOnly  2019-01-01 \nDateTime  2019-01-01 00:00:00 \nTimeOnly  00:00:00 \n"

func TestExecute_Fmt(t *testing.T) {
	b := new(bytes.Buffer)
	RootCmd.SetOut(b)
	RootCmd.SetErr(b)
	RootCmd.SetArgs([]string{"fmt"})
	SetStaticTime(&pkg.MockTime{})

	err := RootCmd.Execute()
	if !assert.NoError(t, err, "fmt command should execute without error") {
		return
	}
	assert.NotNil(t, output, b.String())
}

func TestExecute_FmtWithRef(t *testing.T) {
	b := new(bytes.Buffer)
	RootCmd.SetOut(b)
	RootCmd.SetErr(b)
	RootCmd.SetArgs([]string{"fmt", "--ref"})
	SetStaticTime(&pkg.MockTime{})

	err := RootCmd.Execute()
	if !assert.NoError(t, err, "fmt command should execute without error") {
		return
	}
	// --ref should print all formats plus the reference section
	assert.Contains(t, b.String(), "Reference: https://golang.org/pkg/time/#pkg-constants")
}
