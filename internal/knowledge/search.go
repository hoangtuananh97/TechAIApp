package knowledge

import (
	"context"
	"slices"
	"strings"
	"unicode"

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

// common words say nothing about what is looked for. They are written as Fold leaves them.
var common = strings.Fields("la va cua co cho cac nhung mot nay do thi ma o tai voi ve tu den duoc bi se da dang khong gi nao ai bao nhieu the sao nhu hay hoac toi ban em anh chi minh cua hoi xin hay the of and is are what how who when a an to in on for")

// folded is a text as its words are kept and looked for: without accents, and Chinese and Japanese, which have no spaces, as pairs of neighbouring signs.
func folded(text string) string {
	var b strings.Builder
	var run []rune
	end := func() {
		for i := range max(len(run)-1, min(len(run), 1)) {
			b.WriteString(" " + string(run[i:min(i+2, len(run))]))
		}
		if len(run) > 0 {
			b.WriteByte(' ')
		}
		run = run[:0]
	}
	for _, r := range parsers.Fold(text) {
		if r == 'ー' || unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana) {
			run = append(run, r)
			continue
		}
		end()
		b.WriteRune(r)
	}
	end()
	return b.String()
}

// isEnding is true for the ending of a verb or a small word between others, as Japanese writes them. They stand in every sentence.
func isEnding(word string) bool {
	return !strings.ContainsFunc(word, func(r rune) bool { return !unicode.Is(unicode.Hiragana, r) })
}

// question makes the search for the words of a person. A pair of neighbours counts by itself, because one syllable of Vietnamese says little.
func question(text string) string {
	words := strings.FieldsFunc(folded(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	words = words[:min(len(words), mostWords)]
	saysLittle := func(w string) bool { return slices.Contains(common, w) || isEnding(w) }
	if !slices.ContainsFunc(words, func(w string) bool { return !isEnding(w) }) { // nothing else to go by
		saysLittle = func(string) bool { return false }
	}
	var out []string
	add := func(s string) {
		if s = `"` + s + `"`; !slices.Contains(out, s) {
			out = append(out, s)
		}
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
