// Changed for TechAIApp. Original: Emree - Local AI, see NOTICE.

package knowledge

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"localai/internal/lang"
)

const (
	pieceSize = 900 // letters, about 300 tokens: small enough that eight of them fit in a small window
	mostTitle = 100 // letters of a heading in a place
	mostAbove = 60  // letters of each heading above that one
	mostLevel = 6   // as in Markdown and Word; without an end, a hostile document makes places that are longer than itself
	overlap   = 150 // most letters of the end that the next piece begins with, so that a thought cut in two is found
)

// piece is a stretch of a document with the place where it stands.
type piece struct{ place, text string }

var (
	pageLine = regexp.MustCompile(`^\[(?:Trang|Page) (\d+)/\d+\]$`)
	numbered = regexp.MustCompile(`^\d+ \| `)                    // a row of a sheet or a CSV file
	letters  = regexp.MustCompile(`^[^|]+ \| A(?: \| [A-Z]+)*$`) // above the rows of a sheet, which has the names of its columns in a row
	stop     = regexp.MustCompile(`[.!?] |[。！？]`)
)

// cut divides a document at its lines. A new page or heading begins a new piece, and each piece of a table begins with the names of its columns.
// Only a heading ends a thought: every other piece begins with the end of the one before it. With more than most pieces it stops at the next one.
func cut(text string, most int) []piece {
	var out []piece
	var lines []string
	var above headings
	page, heading, columns := "", "", ""
	isTable, isNamed, isCode := false, false, false // isNamed: columns are the names and not only letters
	size := 0
	fresh := false // something stands there that is in no other piece
	flush := func(goesOn bool) {
		if body := strings.TrimSpace(strings.Join(lines, "\n")); fresh && !(goesOn && body == columns) {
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
		case isRow(last): // it says nothing without its columns
			return
		default:
			last = ending(last)
		}
		lines, size = []string{last}, utf8.RuneCountInString(last)
	}
	for raw := range strings.Lines(text) {
		if len(out) > most {
			return out
		}
		line := strings.TrimSpace(raw)
		if m := pageLine.FindStringSubmatch(line); m != nil {
			columns, isTable = "", false
			flush(true)
			page = lang.T("trang %s", m[1])
			continue
		}
		if strings.HasPrefix(line, "```") {
			isCode = !isCode
		}
		if title := strings.TrimLeft(line, "#"); !isCode && title != line && strings.HasPrefix(title, " ") && len(line)-len(title) <= mostLevel {
			if above.isNamedBelow(strings.TrimSpace(strings.Join(lines, "\n")), len(line)-len(title)) {
				fresh = false
			}
			flush(false)
			heading, columns = above.under(len(line)-len(title), strings.TrimSpace(title)), ""
		}
		first := false
		switch {
		case !isRow(line):
			columns, isTable = "", false
		case !isTable:
			first, isTable, isNamed = true, true, !letters.MatchString(line)
		case !isNamed && fills(line, columns):
			first, isNamed = true, true
		}
		for _, part := range parts(line) {
			n := utf8.RuneCountInString(part)
			if fresh && size+n > pieceSize {
				flush(true)
			}
			lines, size, fresh = append(lines, part), size+n, fresh || part != ""
		}
		if first { // from the next piece on
			columns = names(line)
		}
	}
	flush(false)
	return out
}

// headings are the ones a place in a document stands under, the highest first.
type headings []struct {
	level int
	title string
}

// under goes on to the next heading and names it with all above it: "Đà Nẵng › Giờ mở cửa". The same words often stand under several of them.
func (h *headings) under(level int, title string) string {
	for len(*h) > 0 && (*h)[len(*h)-1].level >= level {
		*h = (*h)[:len(*h)-1]
	}
	var names strings.Builder
	for _, x := range *h {
		names.WriteString(short(x.title, mostAbove) + " › ")
	}
	*h = append(*h, struct {
		level int
		title string
	}{level, short(title, mostTitle)})
	return names.String() + short(title, mostTitle)
}

// isNamedBelow is true for a heading with nothing under it but the next one: every piece there names it, and alone it would only crowd them out.
func (h headings) isNamedBelow(text string, next int) bool {
	if len(h) == 0 || h[len(h)-1].level >= next {
		return false
	}
	last := h[len(h)-1]
	return text == strings.Repeat("#", last.level)+" "+last.title && utf8.RuneCountInString(last.title) <= mostAbove
}

// isRow is true for a row of a table, however its file writes it.
func isRow(line string) bool {
	return strings.HasPrefix(line, "|") || numbered.MatchString(line) || strings.HasPrefix(line, lang.As("table", "dòng")+" | ")
}

// fills is true for a row that has something in most of the columns. A title above the names of the columns stands in one cell.
func fills(line, columns string) bool {
	some := 0
	for _, cell := range strings.Split(line, " | ") {
		if strings.TrimSpace(cell) != "" {
			some++
		}
	}
	return some*2 > len(strings.Split(columns, " | "))
}

// names is the first row of a table as it stands above each piece of it. Those of a wide table are shortened, and left out when nothing would remain.
func names(line string) string {
	const most, least = pieceSize / 3, 6
	if utf8.RuneCountInString(line) < most {
		return line
	}
	cells := strings.Split(line, " | ")
	each := most/len(cells) - len(" | ")
	if each < least {
		return ""
	}
	for i, cell := range cells {
		cells[i] = short(cell, each)
	}
	return strings.Join(cells, " | ")
}

// parts divides a line that is too long for a piece with the end of another one in front, at the end of a sentence or at least between two words.
func parts(line string) (out []string) {
	const most = pieceSize - overlap
	for {
		end, n := len(line), 0
		for i := range line { // only as far as needed: a file may be one line of many megabytes
			if n++; n > most {
				end = i
				break
			}
		}
		if end == len(line) {
			return append(out, line)
		}
		head, at := line[:end], 0
		if all := stop.FindAllStringIndex(head, -1); len(all) > 0 {
			at = all[len(all)-1][1]
		}
		if at < end/2 {
			at = afterLast(head, " 、")
		}
		if at < end/2 {
			at = end
		}
		out = append(out, strings.TrimSpace(line[:at]))
		line = strings.TrimLeftFunc(line[at:], unicode.IsSpace)
	}
}

// afterLast is the place behind the last of some signs, or 0.
func afterLast(s, signs string) int {
	i := strings.LastIndexAny(s, signs)
	if i < 0 {
		return 0
	}
	_, n := utf8.DecodeRuneInString(s[i:])
	return i + n
}

// ending is a short line, the last sentences of a longer one, or the last words of a sentence that is long itself.
func ending(line string) string {
	r := []rune(line)
	if len(r) <= overlap {
		return line
	}
	tail := string(r[len(r)-overlap:])
	if at := stop.FindStringIndex(tail); at != nil && at[1] < len(tail) {
		return strings.TrimSpace(tail[at[1]:])
	}
	if i := strings.IndexAny(tail, " 、"); i >= 0 {
		_, n := utf8.DecodeRuneInString(tail[i:])
		return strings.TrimSpace(tail[i+n:])
	}
	return ""
}

func short(s string, most int) string {
	if r := []rune(s); len(r) > most {
		return strings.TrimSpace(string(r[:most])) + "…"
	}
	return s
}
