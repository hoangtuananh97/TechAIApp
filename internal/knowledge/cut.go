// Changed for TechAIApp. Original: Emree - Local AI, see NOTICE.

package knowledge

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"localai/internal/lang"
)

const (
	pieceSize = 900 // letters, about 300 tokens: small enough that eight of them fit in a small window
	overlap   = 150 // most letters of the end that the next piece begins with, so that a thought cut in two is found
)

// piece is a stretch of a document with the place where it stands.
type piece struct{ place, text string }

var pageLine = regexp.MustCompile(`^\[(?:Trang|Page) (\d+)/\d+\]$`)

// cut divides a document at its lines. A new page or heading begins a new piece, and each piece of a table begins with the names of its columns.
// Only a heading ends a thought: every other piece begins with the end of the one before it.
func cut(text string) []piece {
	var out []piece
	var lines []string
	page, heading, columns := "", "", ""
	size := 0
	fresh := false // something stands there that is in no other piece
	flush := func(goesOn bool) {
		if body := strings.TrimSpace(strings.Join(lines, "\n")); fresh && body != columns {
			place := page
			if heading != "" {
				place = strings.TrimPrefix(place+", "+heading, ", ")
			}
			out = append(out, piece{place, body})
		}
		last := ""
		for _, l := range lines {
			if l != "" {
				last = l
			}
		}
		lines, size, fresh = nil, 0, false
		switch {
		case !goesOn:
			return
		case columns != "":
			last = columns
		case strings.HasPrefix(last, "|"): // a row says nothing without its columns
			return
		default:
			last = ending(last)
		}
		lines, size = []string{last}, utf8.RuneCountInString(last)
	}
	for raw := range strings.Lines(text) {
		line := strings.TrimSpace(raw)
		if m := pageLine.FindStringSubmatch(line); m != nil {
			columns = ""
			flush(true)
			page = lang.T("trang %s", m[1])
			continue
		}
		if title := strings.TrimLeft(line, "#"); title != line && strings.HasPrefix(title, " ") {
			flush(false)
			heading, columns = short(strings.TrimSpace(title), 100), ""
		}
		isRow := strings.HasPrefix(line, "|")
		if isRow && columns == "" && utf8.RuneCountInString(line) < pieceSize/3 {
			columns = line
		} else if !isRow {
			columns = ""
		}
		for _, part := range parts(line) {
			n := utf8.RuneCountInString(part)
			if fresh && size+n > pieceSize {
				flush(true)
			}
			lines, size, fresh = append(lines, part), size+n, fresh || part != ""
		}
	}
	flush(false)
	return out
}

// parts divides a line that is too long for a piece with the end of another one in front, at the end of a sentence or at least between two words.
func parts(line string) (out []string) {
	const most = pieceSize - overlap
	for utf8.RuneCountInString(line) > most {
		end := len(string([]rune(line)[:most]))
		at := strings.LastIndex(line[:end], ". ") + 1
		if at < end/2 {
			at = strings.LastIndex(line[:end], " ")
		}
		if at <= 0 {
			at = end
		}
		out = append(out, strings.TrimSpace(line[:at]))
		line = strings.TrimSpace(line[at:])
	}
	return append(out, line)
}

// ending is a short line, the last sentence of a longer one, or the last words of a sentence that is long itself.
func ending(line string) string {
	r := []rune(line)
	if len(r) <= overlap {
		return line
	}
	tail := string(r[len(r)-overlap:])
	for i := range len(tail) - 1 {
		if strings.IndexByte(".!?", tail[i]) >= 0 && tail[i+1] == ' ' {
			return strings.TrimSpace(tail[i+1:])
		}
	}
	_, words, _ := strings.Cut(tail, " ")
	return words
}

func short(s string, most int) string {
	if r := []rune(s); len(r) > most {
		return string(r[:most]) + "…"
	}
	return s
}
