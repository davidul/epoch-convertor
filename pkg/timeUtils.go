package pkg

import (
	"epc/models"
	"fmt"
	"io"
	"time"

	"github.com/spf13/cobra"
)

// formatSpec pairs a human readable label with the Go time layout it
// represents. Both PrintFormats and PrintReference render from this single
// source of truth, so the two listings can never drift apart again.
type formatSpec struct {
	name   string
	layout string
}

var timeFormats = []formatSpec{
	{"Reference", time.Layout},
	{"ANSIC", time.ANSIC},
	{"Kitchen", time.Kitchen},
	{"RFC822", time.RFC822},
	{"RFC822Z", time.RFC822Z},
	{"RFC850", time.RFC850},
	{"RFC1123", time.RFC1123},
	{"RFC1123Z", time.RFC1123Z},
	{"RFC3339", time.RFC3339},
	{"RFC3339Nano", time.RFC3339Nano},
	{"UnixDate", time.UnixDate},
	{"RubyDate", time.RubyDate},
	{"Stamp", time.Stamp},
	{"Stamp Milli", time.StampMilli},
	{"Stamp Micro", time.StampMicro},
	{"Stamp Nano", time.StampNano},
	{"DateOnly", time.DateOnly},
	{"DateTime", time.DateTime},
	{"TimeOnly", time.TimeOnly},
}

// formatLabelWidth is the length of the longest label, so the value column
// always lines up regardless of which formats are added later.
var formatLabelWidth int

func init() {
	for _, f := range timeFormats {
		if len(f.name) > formatLabelWidth {
			formatLabelWidth = len(f.name)
		}
	}
}

// renderFormatTable writes one "label value" line per format. The value for
// each row is produced by render; PrintFormats renders the time itself,
// PrintReference renders the layout pattern.
func renderFormatTable(w io.Writer, render func(layout string) string) {
	for _, f := range timeFormats {
		fmt.Fprintf(w, "%-*s %s \n", formatLabelWidth, f.name, render(f.layout))
	}
}

// PrintFormats writes the given time rendered with every predefined format.
func PrintFormats(t time.Time, cmd *cobra.Command) {
	renderFormatTable(cmd.OutOrStdout(), func(layout string) string {
		return t.Format(layout)
	})
}

// PrintReference writes every predefined format along with its layout pattern.
func PrintReference(cmd *cobra.Command) {
	renderFormatTable(cmd.OutOrStdout(), func(layout string) string {
		return layout
	})
}

func PrintNow() {
	now := time.Now()
	fmt.Printf("Now is %s \n", now.Format(time.RFC3339))
	fmt.Printf("Unix seconds %d \n", now.UnixMilli())
}

func PrintDate(t time.Time) {
	fmt.Printf("Date is %s \n", t.Format(time.RFC3339))
	fmt.Printf("Unix seconds %d \n", t.UnixMilli())
}

func PrintUnix(t time.Time, millis bool, seconds bool) {
	if millis {
		fmt.Printf("Unix Millis = %d \n", t.UnixMilli())
	}
	if seconds {
		fmt.Printf("Unix seconds = %d \n", t.Unix())
	}
}

func PrintTimeFormatted(t time.Time, format string) string {
	s := t.Format(format)
	return s
}

func TimeInfo() *models.TimeInfo {
	now := time.Now()
	name, offset := now.Zone()
	return &models.TimeInfo{
		Now:    now,
		Format: time.RFC850,
		TimeZoneInfo: &models.TimeZoneInfo{
			ZoneInfo: nil,
			Name:     name,
			Offset:   offset,
		},
	}
}

func Week() {
	for i := -1; i < 7; i++ {
		now := time.Now()
		now = now.AddDate(0, 0, i)
		fmt.Println(now)
	}

	now := time.Now()
	weekday := now.Weekday()
	switch weekday {
	case time.Sunday:
		now.AddDate(0, 0, -7)
	case time.Tuesday:
		now = now.AddDate(0, 0, -1)
	case time.Wednesday:
		now.AddDate(0, 0, -2)
	}

	fmt.Println(now)
}
