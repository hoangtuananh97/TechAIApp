// Changed for TechAIApp. Original: Emree - Local AI, see NOTICE.

package knowledge

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"localai/internal/parsers"
)

// Hit is a piece of a document that fits a question.
type Hit struct {
	Piece  int64  `json:"piece"`
	Source string `json:"source"`
	Name   string `json:"name"`
	Place  string `json:"place"`
	Text   string `json:"text"`
}

const mostWords = 40 // of a question; the rest is left out

// common words say nothing about what is looked for. Folded they are what somebody types who leaves the accents out.
var (
	common       = strings.Fields("là và của có cho các những một này đó do thì mà ở tại với về từ đến được bị sẽ đã đang không gì nào ai bao nhiêu thế sao như hay hãy hoặc tôi bạn em anh chị chỉ mình hỏi xin the of and is are what how who when where which why a an to in on for at by from with or if it its this that these those we you your our do does did can could will would should have has had was were been be get")
	commonFolded = strings.Fields(folded(strings.Join(common, " ")))
)

// eachRun gives the stretches of Chinese and Japanese in a folded text to signs and all other letters to rest.
func eachRun(text string, signs func(run []rune), rest func(r rune)) {
	var run []rune
	end := func() {
		if len(run) > 0 {
			signs(run)
		}
		run = run[:0]
	}
	for _, r := range text {
		if isSign(r) {
			run = append(run, r)
			continue
		}
		end()
		rest(r)
	}
	end()
}

func isSign(r rune) bool {
	return r == 'ー' || unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana)
}

var (
	inWord  = regexp.MustCompile(`(\pL)['’](\pL)`)            // "don't"
	grouped = regexp.MustCompile(`\b\d{1,3}(?:[.,]\d{3})+\b`) // "1.250.000"
)

func apart(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }

// folded gives the words of a text as they are kept and looked for: without accents and English endings, wide and narrow letters as the usual ones, and
// Chinese and Japanese, which have no spaces, as pairs of neighbouring signs.
func folded(text string) string {
	var b strings.Builder
	eachRun(parsers.Fold(norm.NFKC.String(inWord.ReplaceAllString(text, "$1$2"))), func(run []rune) {
		for i := range max(len(run)-1, 1) {
			b.WriteString(" " + string(run[i:min(i+2, len(run))]))
		}
		b.WriteByte(' ')
	}, func(r rune) { b.WriteRune(r) })
	words := strings.FieldsFunc(b.String(), apart)
	for i, w := range words {
		words[i] = root(w)
	}
	return strings.Join(words, " ")
}

// whole gives the grouped numbers of a text in one piece: "1.250.000" and "1,250,000" are 1250000.
func whole(text string) []string {
	all := grouped.FindAllString(norm.NFKC.String(text), mostWords*100)
	for i, n := range all {
		all[i] = strings.NewReplacer(".", "", ",", "").Replace(n)
	}
	slices.Sort(all)
	return slices.Compact(all)
}

// indexed is what a piece is found by. The last sign of each stretch stands once more at the end: every sign begins a word then, and one alone can be found.
func indexed(name string, p piece) string {
	words := folded(name + "\n" + p.place + "\n" + p.text)
	var last []string
	eachRun(words, func(run []rune) { last = append(last, string(run[len(run)-1:])) }, func(rune) {})
	slices.Sort(last)
	return strings.Join(slices.Concat([]string{words}, slices.Compact(last), whole(p.text)), " ")
}

// isEnding is true for the ending of a verb or a small word between others, as Japanese writes them. They stand in every sentence.
func isEnding(word string) bool {
	return !strings.ContainsFunc(word, func(r rune) bool { return !unicode.Is(unicode.Hiragana, r) })
}

// question makes the search for the words of a person. A pair of neighbours counts by itself, because one syllable of Vietnamese says little.
func question(text string) string {
	words := strings.Fields(folded(text))
	words = words[:min(len(words), mostWords)]
	var meant []string // "bán" is not "bạn", but only the accents tell
	for _, w := range strings.FieldsFunc(strings.ToLower(norm.NFC.String(text)), apart) {
		if f := parsers.Fold(w); f != w && !slices.Contains(common, w) {
			meant = append(meant, f)
		}
	}
	saysLittle := func(w string) bool {
		return slices.Contains(commonFolded, w) && !slices.Contains(meant, w) || isEnding(w)
	}
	if len(words) == 1 || !slices.ContainsFunc(words, func(w string) bool { return !isEnding(w) }) { // nothing else to go by
		saysLittle = func(string) bool { return false }
	}
	var out []string
	add := func(s string) {
		last, n := utf8.DecodeLastRuneInString(s)
		alone := isSign(last) && (n == len(s) || s[len(s)-n-1] == ' ')
		if s = `"` + s + `"`; alone { // it is the first of a pair in the text
			s += "*"
		}
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	for _, n := range whole(text) {
		add(n)
	}
	for i, w := range words {
		plain := saysLittle(w)
		if !plain {
			add(w)
		}
		if i > 0 && !(plain && saysLittle(words[i-1])) {
			add(words[i-1] + " " + w)
		}
	}
	return strings.Join(out, " OR ")
}

// Search returns the pieces of a set that fit best, the best first. Accents do not have to be typed.
func (l *Library) Search(ctx context.Context, set, text string, most int) ([]Hit, error) {
	return l.words(ctx, []string{set}, text, most)
}

// words looks through several sets at once, so that their pieces are compared with each other.
func (l *Library) words(ctx context.Context, sets []string, text string, most int) ([]Hit, error) {
	q := question(text)
	out := []Hit{}
	if q == "" {
		return out, nil
	}
	rows, err := l.db.QueryContext(ctx, `SELECT p.id, s.id, s.name, p.place, p.text
		FROM knowledge_words w JOIN knowledge_piece p ON p.id = w.rowid JOIN knowledge_source s ON s.id = p.source_id
		WHERE knowledge_words MATCH ? AND s.set_id IN (SELECT value FROM json_each(?)) ORDER BY bm25(knowledge_words), p.id LIMIT ?`, q, list(sets), most)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var h Hit
		if err := rows.Scan(&h.Piece, &h.Source, &h.Name, &h.Place, &h.Text); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}
