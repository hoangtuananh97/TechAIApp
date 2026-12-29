package idcard

import (
	"cmp"
	"slices"
	"strings"
	"unicode/utf8"

	"localai/internal/parsers"
)

// Field is one thing a card says about its owner.
type Field string

const (
	Number  Field = "number"
	Name    Field = "name"
	Born    Field = "born"
	Sex     Field = "sex"
	Nation  Field = "nation"
	Origin  Field = "origin"
	Home    Field = "home"
	Issued  Field = "issued"
	Expires Field = "expires"
)

// free says whether any text can be a value of the field.
func (f Field) free() bool { return f == Name || f == Nation || f == Origin || f == Home }

// Fields are all of them, in the order of a card.
var Fields = []Field{Number, Name, Born, Sex, Nation, Origin, Home, Issued, Expires}

// Forever is what Expires says on a card without a last day.
const Forever = "Không thời hạn"

// Why a picture gives no values.
const (
	NotACard  = "not_a_card"
	ManyCards = "many_cards"
)

// Side is what one picture says. A picture may show both sides of a card.
type Side struct {
	Front   bool             `json:"front"`
	Back    bool             `json:"back"`
	New     bool             `json:"new"`    // the card in use since 1/7/2024
	Values  map[Field]string `json:"values"` // only what was found; days as 2006-01-02
	Zone    *Zone            `json:"zone"`
	Trouble string           `json:"trouble"` // "", NotACard or ManyCards; then Values is empty
}

// Known says whether a label of a card or its machine lines were seen. If not, the picture may have to be turned.
func (s Side) Known() bool { return s.Trouble != NotACard }

const (
	longestLine  = 1000 // letters; no line of a card comes near
	longestValue = 300
)

type line struct {
	parsers.Spot
	marks []mark
}

// page is the lines of a picture in the order one reads them, without the machine lines.
type page []line

// Read finds the fields of a card in the lines of one picture. What cannot be read for sure is left out.
func Read(lines []parsers.Spot) Side {
	s := Side{Values: map[Field]string{}}
	var p page
	var texts []string
	for _, l := range ordered(lines) {
		texts = append(texts, l.Text)
		if !inZone(l.Text) {
			l.Text = first(l.Text, longestLine)
			p = append(p, line{Spot: l})
		}
	}
	if z, ok := ReadZone(texts); ok {
		s.Zone, s.Back = &z, true
	}
	seen := s.Back
	for i := range p {
		p[i].marks = p.find(i)
	}
	unsure := map[Field]bool{}
	for i, l := range p {
		for k, m := range l.marks {
			seen = true
			s.Front = s.Front || m.field == Name
			s.New = s.New || m.has(newNumber) || m.has(newHome) || m.has(newOrigin)
			s.Back = s.Back || m.field == Issued || m.field == "" || m.has(newHome)
			v := p.value(i, k)
			if old := s.Values[m.field]; v != "" && old != "" && old != v {
				unsure[m.field] = true
			} else if v != "" {
				s.Values[m.field] = v
			}
		}
	}
	switch {
	case !seen:
		s.Trouble = NotACard
	case unsure[Number]:
		s.Trouble = ManyCards
		clear(s.Values)
	}
	for f := range unsure { // two different answers, and nothing tells which is right
		delete(s.Values, f)
	}
	return s
}

// ordered puts lines in the order one reads them: row by row, and each row from the left.
func ordered(lines []parsers.Spot) []parsers.Spot {
	out := slices.Clone(lines)
	slices.SortStableFunc(out, func(a, b parsers.Spot) int { return cmp.Compare(a.Top+a.Bottom, b.Top+b.Bottom) })
	for i := range out {
		for j := i; j > 0 && sameRow(out[j-1], out[j]) && out[j].Left < out[j-1].Left; j-- {
			out[j-1], out[j] = out[j], out[j-1]
		}
	}
	return out
}

func sameRow(a, b parsers.Spot) bool { return share(a.Top, a.Bottom, b.Top, b.Bottom) }

func sameColumn(a, b parsers.Spot) bool { return share(a.Left, a.Right, b.Left, b.Right) }

// share says whether two stretches have at least half of the shorter one in common.
func share(from, to, from2, to2 float64) bool {
	return min(to, to2)-max(from, from2) >= min(to-from, to2-from2)/2
}

// value is what the k-th label of a line stands for; "" when it is not there or does not have the right form.
func (p page) value(i, k int) string {
	l, m := p[i], p[i].marks[k]
	if m.field == "" {
		return ""
	}
	end := len(l.Text)
	if k+1 < len(l.marks) {
		end = l.marks[k+1].at.from
	}
	text, ok := p.behind(i, m, end)
	if !ok {
		return ""
	}
	several := m.field.free() && m.field != Nation
	if several || trimmed(text) == "" {
		column := l.column(k)
		for _, below := range p[i+1:] {
			if sameRow(below.Spot, column) || !sameColumn(below.Spot, column) {
				continue
			}
			if len(below.marks) > 0 {
				break
			}
			text += " " + below.Text
			if !several || len(text) > longestValue*utf8.UTFMax {
				break
			}
		}
	}
	return formed(m.field, trimmed(text))
}

// behind is the text behind a label in its row: in the same line up to a byte, or else in the next line to the right.
// It is not ok when the value belongs to the other half of the label, or cannot be told from it.
func (p page) behind(i int, m mark, end int) (text string, ok bool) {
	text = p[i].Text[m.at.to:end]
	if end == len(p[i].Text) && trimmed(m.withoutHalf(text)) == "" {
		if r := p.right(i); r != nil {
			stop := len(r.Text)
			if len(r.marks) > 0 {
				stop = r.marks[0].at.from
				if r.marks[0].field == m.field && trimmed(r.Text[:stop]) == "" {
					return "", false
				}
			}
			text += " " + r.Text[:stop]
		}
	}
	text = m.withoutHalf(text)
	return text, !m.field.free() || !m.halfIn(text) || trimmed(text) == ""
}

// halfIn says whether a text goes on with the other half of the label, read too badly to be found: "Họ và tên" + "/ Fu11 name:".
func (m mark) halfIn(text string) bool {
	return len(m.texts) == 1 && strings.HasPrefix(strings.TrimSpace(text), "/")
}

// withoutHalf takes that half away. Without a ":" nobody knows where it ends, and the text stays.
func (m mark) withoutHalf(text string) string {
	if _, rest, found := strings.Cut(text, ":"); found && m.halfIn(text) {
		return rest
	}
	return text
}

// right is the nearest line to the right in the same row.
func (p page) right(i int) (out *line) {
	for j := range p {
		if j != i && sameRow(p[i].Spot, p[j].Spot) && p[j].Left > (p[i].Left+p[i].Right)/2 && (out == nil || p[j].Left < out.Left) {
			out = &p[j]
		}
	}
	return out
}

// column is the place of the k-th label with its value. In a line with several labels it goes by the share of the letters.
func (l line) column(k int) parsers.Spot {
	place := func(at int) float64 {
		return l.Left + (l.Right-l.Left)*float64(utf8.RuneCountInString(l.Text[:at]))/float64(utf8.RuneCountInString(l.Text))
	}
	out := l.Spot
	if k > 0 {
		out.Left = place(l.marks[k].at.from)
	}
	if k+1 < len(l.marks) {
		out.Right = place(l.marks[k+1].at.from)
	}
	return out
}

// formed is a text as the value of a field; "" when it does not have the form of one.
func formed(f Field, text string) string {
	switch f {
	case Number:
		if text = strings.ReplaceAll(text, " ", ""); len(text) == 12 && strings.Trim(text, "0123456789") == "" {
			return text
		}
	case Born, Issued, Expires:
		// A card prints every digit of a day. With fewer some were not read, and the rest is another day.
		if d, ok := parsers.Day(text, false); ok && len(text) == len("15/01/1990") {
			return d
		}
		if f == Expires && parsers.Fold(text) == parsers.Fold(Forever) {
			return Forever
		}
	case Sex:
		for _, sex := range []string{"Nam", "Nữ"} {
			if parsers.Fold(text) == parsers.Fold(sex) {
				return sex
			}
		}
	default:
		return trimmed(first(text, longestValue))
	}
	return ""
}

// trimmed puts one space between words and takes away what separates a value from its label.
func trimmed(text string) string {
	return strings.Trim(strings.Join(strings.Fields(text), " "), " :/.,")
}

// first is the beginning of a text, at most so many letters.
func first(text string, most int) string {
	for i := range text {
		if most--; most < 0 {
			return text[:i]
		}
	}
	return text
}
