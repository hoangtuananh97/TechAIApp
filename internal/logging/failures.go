package logging

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"time"
)

// Entry is a failure in the log.
type Entry struct {
	At     time.Time
	Event  string
	Fields map[string]string
}

var failed = []byte(`"level":"ERROR"`)

// Failures returns the last things that went wrong, the newest first. Ordinary events are left out.
func (l *Log) Failures(most int) []Entry {
	l.out.mu.Lock() // so that no file is renamed meanwhile
	defer l.out.mu.Unlock()
	out := []Entry{}
	for n := 0; n <= keep && len(out) < most; n++ {
		b, err := os.ReadFile(l.out.path(n))
		if err != nil {
			break
		}
		lines := bytes.Split(b, []byte("\n"))
		for _, line := range slices.Backward(lines) {
			if len(out) == most {
				break
			}
			if !bytes.Contains(line, failed) {
				continue
			}
			if e, ok := read(line); ok {
				out = append(out, e)
			}
		}
	}
	return out
}

func read(line []byte) (Entry, bool) {
	d := json.NewDecoder(bytes.NewReader(line))
	d.UseNumber()
	var in map[string]any
	if d.Decode(&in) != nil {
		return Entry{}, false
	}
	e := Entry{Fields: map[string]string{}}
	for k, v := range in {
		switch s := fmt.Sprint(v); k {
		case "time":
			e.At, _ = time.Parse(time.RFC3339Nano, s)
		case "level":
		case "msg":
			e.Event = s
		default:
			e.Fields[k] = s
		}
	}
	return e, true
}

// Line writes a failure for somebody who looks for a mistake.
func (e Entry) Line() string {
	var b strings.Builder
	b.WriteString(e.At.Format("2006-01-02 15:04:05") + " " + e.Event)
	for _, k := range slices.Sorted(maps.Keys(e.Fields)) {
		b.WriteString(" " + k + "=" + e.Fields[k])
	}
	return b.String()
}
