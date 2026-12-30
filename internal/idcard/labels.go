package idcard

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"localai/internal/parsers"
)

// Labels that tell more than where a field is.
const (
	short     = "so"
	shortBoth = "so / no"
	newNumber = "so dinh danh ca nhan"
	newHome   = "noi cu tru"
	newOrigin = "noi dang ky khai sinh"
)

// newOnly are printed on the card in use since 1/7/2024 and on no older one. Either half of a label may be the one that is read.
// "Personal identification number" is not here: the back of a chip card says "Personal identification" in front of a scar or a mole.
var newOnly = []string{newNumber, "ho, chu dem va ten khai sinh", newHome, newOrigin, "place of birth"}

// label is a printed text that a field stands behind. A label without a field only ends the value above it.
type label struct {
	field   Field
	text    string
	english bool
	letters []rune
	slack   int // how many letters may be read wrong
}

var labels = slices.Concat(
	labelled(Number, []string{shortBoth, short, newNumber}, "personal identification number"),
	labelled(Name, []string{"ho va ten", "ho, chu dem va ten khai sinh"}, "full name"),
	labelled(Born, []string{"ngay sinh", "ngay, thang, nam sinh"}, "date of birth"),
	labelled(Sex, []string{"gioi tinh"}, "sex"),
	labelled(Nation, []string{"quoc tich"}, "nationality"),
	labelled(Origin, []string{"que quan", newOrigin}, "place of origin", "place of birth"),
	labelled(Home, []string{"noi thuong tru", newHome}, "place of residence"),
	labelled(Issued, []string{"ngay, thang, nam cap", "ngay, thang, nam / date, month, year"}, "date of issue"),
	labelled(Expires, []string{"co gia tri den", "ngay, thang, nam het han"}, "date of expiry"),
	labelled("", []string{"dac diem nhan dang"}),
)

func labelled(f Field, vietnamese []string, english ...string) (out []label) {
	for i, text := range slices.Concat(vietnamese, english) {
		letters, words := split(text)
		out = append(out, label{f, text, i >= len(vietnamese), letters, (len(letters) - len(words) + 1) / 6})
	}
	return out
}

// word is a run of letters and digits: its place among the folded letters, and its bytes in the text.
type word struct{ letters, bytes span }

// split folds a text and puts one space between its words, whatever stood there.
func split(text string) (letters []rune, words []word) {
	inside := false
	for i, r := range text {
		folded := []rune(parsers.Fold(string(r)))
		switch {
		case len(folded) == 0: // a mark typed apart belongs to the letter before it
			if !inside {
				continue
			}
		case !unicode.IsLetter(folded[0]) && !unicode.IsDigit(folded[0]):
			inside = false
			continue
		case !inside:
			if inside = true; len(words) > 0 {
				letters = append(letters, ' ')
			}
			words = append(words, word{span{len(letters), 0}, span{i, 0}})
		}
		letters = append(letters, folded...)
		w := &words[len(words)-1]
		w.letters.to, w.bytes.to = len(letters), i+utf8.RuneLen(r)
	}
	return letters, words
}

// mark is a label, or its Vietnamese and its English half together, found in a line. at is its bytes in the text.
type mark struct {
	field Field
	texts []string
	at    span
}

func (m mark) has(text string) bool { return slices.Contains(m.texts, text) }

// find returns the labels of a line from left to right.
func (p page) find(i int) (out []mark) {
	type match struct {
		label
		words span
		wrong int
	}
	text := p[i].Text
	letters, words := split(text)
	var all []match
	for a := range words {
		for _, l := range labels {
			best := match{l, span{}, l.slack + 1}
			for b := a; b < len(words); b++ {
				piece := letters[words[a].letters.from:words[b].letters.to]
				if len(piece) > len(l.letters)+l.slack {
					break
				}
				if len(piece) < len(l.letters)-l.slack || a > 0 && !l.english && !printed(text[:words[a].bytes.from], text[words[b].bytes.to:]) {
					continue
				}
				if wrong := parsers.Distance(l.letters, piece); wrong < best.wrong {
					best.words, best.wrong = span{a, b + 1}, wrong
				}
			}
			if best.wrong > l.slack || (l.text == short || l.text == shortBoth) && !p.numbered(i, words[best.words.to-1].bytes.to) {
				continue
			}
			all = append(all, best)
		}
	}
	slices.SortStableFunc(all, func(a, b match) int {
		return cmp.Or(a.wrong-b.wrong, len(b.letters)-len(a.letters))
	})
	taken := make([]bool, len(words))
	for _, m := range all {
		if mine := taken[m.words.from:m.words.to]; !slices.Contains(mine, true) {
			for j := range mine {
				mine[j] = true
			}
			out = append(out, mark{m.field, []string{m.text}, span{words[m.words.from].bytes.from, words[m.words.to-1].bytes.to}})
		}
	}
	slices.SortFunc(out, func(a, b mark) int { return a.at.from - b.at.from })
	if len(out) == 0 {
		return p.glued(i)
	}
	return joined(text, out)
}

var gluedNumber = regexp.MustCompile(`^so ?[il]? ?n.?$`)

// glued finds "Số / No" where its parts were read as one word, such as "SốIN".
func (p page) glued(i int) []mark {
	text := p[i].Text
	end := len(text)
	if at := strings.IndexAny(text, "0123456789"); at >= 0 {
		end = at
	}
	if letters, _ := split(text[:end]); !gluedNumber.MatchString(string(letters)) || !p.numbered(i, end) {
		return nil
	}
	return []mark{{Number, []string{shortBoth}, span{0, end}}}
}

// printed says whether a "/" or ":" stands next to a Vietnamese label inside a line.
// Without one it is part of a value: "TRẦN QUỐC BÍCH" is one letter away from "quốc tịch".
func printed(before, after string) bool {
	after = strings.TrimSpace(after)
	return strings.HasPrefix(after, "/") || strings.HasPrefix(after, ":") || strings.HasSuffix(strings.TrimSpace(before), "/")
}

// joined makes one mark of the two halves of a label. The "/" between them may be read as a letter.
func joined(text string, marks []mark) (out []mark) {
	for _, m := range marks {
		if n := len(out) - 1; n >= 0 && out[n].field == m.field && utf8.RuneCountInString(trimmed(text[out[n].at.to:m.at.from])) <= 1 {
			out[n].texts, out[n].at.to = append(out[n].texts, m.texts...), m.at.to
		} else {
			out = append(out, m)
		}
	}
	return out
}

var manyDigits = regexp.MustCompile(`^\d(\s*\d){8}`)

// numbered says whether a number stands right behind this byte of a line. Addresses begin with "Số" too, but go on with fewer digits.
func (p page) numbered(i, from int) bool {
	text, _ := p.behind(i, mark{Number, []string{short}, span{0, from}}, len(p[i].Text))
	return manyDigits.MatchString(trimmed(text))
}
