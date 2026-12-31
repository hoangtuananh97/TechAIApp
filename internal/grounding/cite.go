package grounding

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Pieces are the numbered parts of the material that an answer refers to as [1], each with its texts: where it comes from and what stands in it.
type Pieces map[int][]string

// Claim is one sentence of an answer with the pieces named for it. A row of a table is one sentence.
type Claim struct {
	From, To int // where it stands in the answer, with its numbers
	Line     int
	Text     string // without its numbers
	// Named are the numbers that exist, in the order they were written. Nil: it names nothing. Empty: only such that do not exist.
	Named []int
	Lent  bool // the pieces were named by the sentence after it
}

var (
	mark     = regexp.MustCompile(`\s*\[(\d{1,3}(?:\s*[,;]\s*\d{1,3})*)\]`)
	sentence = regexp.MustCompile(`[.!?…:;](?:\s*\[[\d\s,;]+\])*(?:\s+|$)`)
)

// Claims reads the sentences of an answer. Models often write a paragraph and name the piece only at its end, so a sentence without a number takes that of
// the next one. Such a sentence has more to prove, see Rests.
func Claims(answer string, known func(n int) bool) []Claim {
	var out []Claim
	at := 0
	for n, line := range strings.Split(answer, "\n") {
		inside := strings.TrimSpace(line)
		from := at + strings.Index(line, inside)
		at += len(line) + 1
		for _, s := range spans(inside) {
			text := inside[s[0]:s[1]]
			said := strings.TrimSpace(mark.ReplaceAllString(text, ""))
			if !strings.ContainsFunc(said, unicode.IsLetter) && !strings.ContainsFunc(said, unicode.IsDigit) {
				continue
			}
			var named []int
			for _, m := range mark.FindAllStringSubmatch(text, -1) {
				for _, x := range strings.FieldsFunc(m[1], func(r rune) bool { return !unicode.IsDigit(r) }) {
					if n, _ := strconv.Atoi(x); known(n) && !slices.Contains(named, n) {
						named = append(named, n)
					}
				}
			}
			if mark.MatchString(text) && named == nil {
				named = []int{} // it names something that is not there, which the next sentence does not mend
			}
			out = append(out, Claim{From: from + s[0], To: from + s[0] + len(strings.TrimRight(text, " \t")), Line: n, Text: said, Named: named})
		}
	}
	for i := len(out) - 2; i >= 0; i-- {
		if out[i].Named == nil {
			out[i].Named, out[i].Lent = out[i+1].Named, true
		}
	}
	return out
}

// spans divides a line into sentences and returns where each one begins and ends. A point inside a figure or an abbreviation without a space behind it ends nothing.
func spans(line string) (out [][2]int) {
	from := 0
	if !strings.HasPrefix(line, "|") {
		for _, at := range sentence.FindAllStringIndex(line, -1) {
			s := line[from:at[1]]
			if c := strings.TrimSpace(s); !mark.MatchString(s) && (strings.HasSuffix(c, ":") || strings.HasSuffix(c, ";") || utf8.RuneCountInString(c) < 5) {
				continue // the part behind it says what it rests on
			}
			out = append(out, [2]int{from, at[1]})
			from = at[1]
		}
	}
	if strings.TrimSpace(line[from:]) != "" {
		out = append(out, [2]int{from, len(line)})
	}
	return out
}

// Rests is true when a sentence can come from the pieces it names: every figure and day of it stands in one of them or in the question. A model that invents a
// sum must not look as if it had read it. A sentence without figures whose number stands behind the next one also has to use mostly the same words.
func (c Claim) Rests(asked string, pieces Pieces) bool {
	given := []string{asked}
	for _, n := range c.Named {
		given = append(given, pieces[n]...)
	}
	if len(c.Named) == 0 || len(New(given...).Missing(c.Text)) > 0 {
		return false
	}
	return !c.Lent || strings.ContainsFunc(c.Text, unicode.IsDigit) || sameWords(c.Text, given)
}

// sameWords is true when most words of a sentence stand in the texts.
func sameWords(said string, given []string) bool {
	words := func(s string) []string {
		return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsMark(r) })
	}
	known := map[string]bool{}
	for _, text := range given {
		for _, w := range words(text) {
			known[w] = true
		}
	}
	all, found := words(said), 0
	for _, w := range all {
		if known[w] {
			found++
		}
	}
	return found*3 >= len(all)*2
}
