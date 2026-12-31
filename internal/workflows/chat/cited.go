package chat

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"localai/internal/agent"
	"localai/internal/grounding"
)

func fromKnowledge(s agent.Step) bool { return s.Tool == agent.SearchKnowledge }

// cite leaves only the numbers of sources that hold, and finds the sentences that rest on nothing. Of the pieces of documents only those stay that are named.
func (m *Message) cite(asked string, sources []agent.Source) {
	m.Text = references(strings.ToValidUTF8(m.Text, "\ufffd"), sources)
	pieces, pages := grounding.Pieces{}, map[int]bool{}
	for _, s := range sources {
		if s.Piece != nil {
			pieces[s.N] = []string{s.Piece.Name, s.Piece.Place, s.Piece.Text}
		} else {
			pages[s.N] = true
		}
	}
	m.Text, m.Loose = checked(m.Text, asked, pieces, pages)
	m.Sources = []agent.Source{}
	cited := false
	named := map[string]bool{}
	for _, at := range reference.FindAllString(plainWords(m.Text), -1) {
		for _, n := range numeral.FindAllString(at, -1) {
			named[n] = true
		}
	}
	for _, s := range sources {
		if s.Piece == nil || named[strconv.Itoa(s.N)] {
			m.Sources = append(m.Sources, s)
			cited = cited || s.Piece != nil
		}
	}
	if !cited && m.State != Cut && m.Code == "" && slices.ContainsFunc(m.Steps, fromKnowledge) {
		m.Code = NotCited
	}
}

// checked takes away the numbers of documents from sentences whose figures do not stand there, and returns the sentences without any source.
// It says nothing about them when no document is named at all: then it is the whole answer that does not come from the documents.
func checked(text, asked string, pieces grounding.Pieces, pages map[int]bool) (string, []string) {
	if len(pieces) == 0 {
		return text, []string{}
	}
	claims := grounding.Claims(plainWords(text), func(n int) bool { return pieces[n] != nil || pages[n] })
	rests := make([]bool, len(claims))
	cited := false
	for i := len(claims) - 1; i >= 0; i-- { // from the end: a sentence that borrows needs the one behind it to hold
		// What a page says is not kept, so there is nothing to compare with.
		holds := onPages(claims[i], pages) || claims[i].Rests(asked, pieces)
		rests[i] = holds && (!claims[i].Lent || rests[i+1])
		cited = cited || rests[i] && !claims[i].Lent && !onPages(claims[i], pages)
	}
	var b strings.Builder
	loose, last := []string{}, 0
	for i, c := range claims {
		said := text[c.From:c.To]
		if !rests[i] {
			said = references(said, nil)
			if one := bare(said, text[c.To:]); one != "" {
				loose = append(loose, one)
			}
		}
		b.WriteString(text[last:c.From] + said)
		last = c.To
	}
	if !cited {
		loose = []string{}
	}
	return b.String() + text[last:], loose
}

func onPages(c grounding.Claim, pages map[int]bool) bool {
	return slices.ContainsFunc(c.Named, func(n int) bool { return pages[n] })
}

const fewestWords = 5 // of a sentence that is worth a mark

var (
	lineStart = regexp.MustCompile(`^(?:\s*(?:>|[-*+]\s|\d{1,3}[.)]\s|\|))*\s*(?:\[[ xX]\]\s)?`)
	divider   = regexp.MustCompile(`^\s*\|?\s*:?-+:?\s*(?:\|\s*:?-+:?\s*)*\|?\s*$`)
	webLink   = regexp.MustCompile(`https?://\S*$`)
)

// bare is a sentence as it is marked on the page, without what makes it an item of a list. It is empty for what states nothing: headings, questions,
// a line that leads to a list, the head of a table and very short sentences.
func bare(said, after string) string {
	plain := plainWords(said)
	end := strings.TrimRight(plain, " *_")
	_, below, _ := strings.Cut(after, "\n")
	next, _, _ := strings.Cut(below, "\n")
	switch {
	case strings.HasPrefix(said, "#"), strings.HasSuffix(end, "?"), strings.HasSuffix(end, ":"), webLink.MatchString(end),
		strings.HasPrefix(said, "|") && divider.MatchString(next),
		len(strings.FieldsFunc(plain, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })) < fewestWords:
		return ""
	}
	if strings.HasPrefix(said, "|") {
		said = strings.TrimRight(said, " |")
	}
	return said[len(lineStart.FindString(said)):]
}

var linked = regexp.MustCompile(`\[(\d{1,2}(?:\s*,\s*\d{1,2})*)\]\(`)

// plainWords hides what is no sentence: code, and links that look like a number of a source. Everything keeps its place.
func plainWords(text string) string {
	hide := func(s string) string {
		return strings.Map(func(r rune) rune {
			if strings.ContainsRune(".!?:;[]|#", r) {
				return '_'
			}
			return r
		}, s)
	}
	text = codePart.ReplaceAllStringFunc(text, func(s string) string {
		if !strings.HasPrefix(s, "```") {
			return hide(s)
		}
		blank := []byte(s)
		for i, b := range blank {
			if b != '\n' {
				blank[i] = ' '
			}
		}
		return string(blank)
	})
	return linked.ReplaceAllStringFunc(text, hide)
}
