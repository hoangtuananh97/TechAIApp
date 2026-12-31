package news

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

var (
	withZone = []string{
		"Mon, 2 Jan 2006 15:04:05 -0700", "Mon, 2 Jan 06 15:04:05 -0700", "2 Jan 2006 15:04:05 -0700", "Mon, 2 Jan 2006 15:04 -0700", time.RFC3339,
		"2006-01-02T15:04:05-0700", "2006-01-02 15:04:05 -0700",
	}
	withName = []string{"Mon, 2 Jan 2006 15:04:05 MST", "Mon, 2 Jan 06 15:04:05 MST", "2 Jan 2006 15:04:05 MST"} // GMT, and others that Go does not know
	bare     = []string{
		"Mon, 2 Jan 2006 15:04:05", "2 Jan 2006 15:04:05", "2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02 15:04", "2006-01-02",
		"1/2/2006 3:04:05 PM", "1/2/2006 3:04 PM", // only with AM and PM is the month in front
		"2/1/2006 15:04:05", "2/1/2006 15:04", "2/1/2006",
	}
)

// apartFrom is a zone as many websites write it: GMT+7. Go reads it, but gives another moment.
var apartFrom = regexp.MustCompile(`(?:GMT|UTC) ?([+-])(\d{1,2})(?::?(\d{2}))?$`)

// when reads the time of an article as a website writes it. zone is meant where none is written.
func when(text string, zone *time.Location) (time.Time, bool) {
	text = strings.Join(strings.Fields(text), " ") // also narrow spaces, which some write in front of PM
	if m := apartFrom.FindStringSubmatch(text); m != nil {
		text = strings.TrimSuffix(text, m[0]) + fmt.Sprintf("%s%02s%02s", m[1], m[2], m[3])
	}
	for _, form := range withZone {
		if at, err := time.Parse(form, text); err == nil {
			return at, true
		}
	}
	for _, form := range withName {
		at, err := time.ParseInLocation(form, text, zone)
		if err != nil {
			continue
		}
		if name, offset := at.Zone(); offset == 0 && name != "GMT" && name != "UTC" { // a name that Go only repeats
			at = time.Date(at.Year(), at.Month(), at.Day(), at.Hour(), at.Minute(), at.Second(), 0, zone)
		}
		return at, true
	}
	for _, form := range bare {
		if at, err := time.ParseInLocation(form, text, zone); err == nil {
			return at, true
		}
	}
	return time.Time{}, false
}
