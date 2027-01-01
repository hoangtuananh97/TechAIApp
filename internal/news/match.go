package news

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"localai/internal/parsers"
)

const (
	mostPhrases = 20
	longName    = 60  // letters
	longWords   = 500 // letters
)

// marks brings the two ways to write the tone of oa, oe and uy at the end of a word to one: hóa and hoá.
var marks = strings.NewReplacer("óa", "oá", "òa", "oà", "ỏa", "oả", "õa", "oã", "ọa", "oạ", "óe", "oé", "òe", "oè", "ỏe", "oẻ", "õe", "oẽ", "ọe", "oẹ",
	"úy", "uý", "ùy", "uỳ", "ủy", "uỷ", "ũy", "uỹ", "ụy", "uỵ")

// text is what topics are looked for in, in three ways to write it: words with one space around each.
type text struct{ typed, small, bare string }

func textOf(s string) text {
	s = norm.NFC.String(s)
	words := strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	typed := " " + strings.Join(words, " ") + " "
	return text{typed, marks.Replace(strings.ToLower(typed)), parsers.Fold(typed)}
}

// wordsOf gives the different words of a text, without numbers and single letters.
func wordsOf(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.Fields(textOf(s).small) {
		if utf8.RuneCountInString(w) > 1 && strings.IndexFunc(w, unicode.IsLetter) >= 0 {
			out[w] = true
		}
	}
	return out
}

// phrases reads the words of a topic. Without any its name counts.
func phrases(name, words string) []text {
	var out []text
	for _, p := range strings.FieldsFunc(words, func(r rune) bool { return r == ',' || r == ';' || r == '\n' }) {
		if t := textOf(p); strings.TrimSpace(t.typed) != "" && len(out) < mostPhrases {
			out = append(out, t)
		}
	}
	if len(out) == 0 && strings.TrimSpace(textOf(name).typed) != "" {
		out = append(out, textOf(name))
	}
	return out
}

// in says whether the words stand in t in this order. Typed with marks they have to have the same ones: thuế is not thuê. Without marks any will do.
// Two capitals are an abbreviation, which would be another word in small letters: AI is not ai.
func (p text) in(t text) bool {
	switch word := strings.TrimSpace(p.typed); {
	case utf8.RuneCountInString(word) == 2 && strings.ToUpper(word) == word && strings.ToLower(word) != word:
		return strings.Contains(t.typed, p.typed)
	case p.small != p.bare:
		return strings.Contains(t.small, p.small)
	}
	return strings.Contains(t.bare, p.bare)
}

// isAbout looks at the title and the introduction apart: no phrase reaches from one into the other.
func isAbout(list []text, title, about string) bool {
	head, body := textOf(title), textOf(about)
	return slices.ContainsFunc(list, func(p text) bool { return p.in(head) || p.in(body) })
}

// SaveTopic writes a topic, a new one when id is 0, and finds the articles about it that are already here.
func (d *Desk) SaveTopic(ctx context.Context, id int64, name, words string) (int64, error) {
	name, words = strings.Join(strings.Fields(name), " "), strings.TrimSpace(words)
	list := phrases(name, words)
	if strings.TrimSpace(textOf(name).typed) == "" || len(list) == 0 || utf8.RuneCountInString(name) > longName || utf8.RuneCountInString(words) > longWords {
		return 0, ErrTopic
	}
	err := d.change(ctx, func(tx *sql.Tx) error {
		if id == 0 {
			var n int
			if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM news_topic`).Scan(&n); err != nil {
				return err
			}
			if n >= mostTopics {
				return ErrTooMany
			}
			res, err := tx.ExecContext(ctx, `INSERT INTO news_topic (name, words) VALUES (?, ?)`, name, words)
			if err != nil {
				return err
			}
			if id, err = res.LastInsertId(); err != nil {
				return err
			}
		} else if err := one(tx.ExecContext(ctx, `UPDATE news_topic SET name = ?, words = ? WHERE id = ?`, name, words, id)); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM news_item_topic WHERE topic = ?`, id); err != nil {
			return err
		}
		found, err := matching(ctx, tx, list)
		if err != nil {
			return err
		}
		for _, item := range found {
			if _, err := tx.ExecContext(ctx, `INSERT INTO news_item_topic (topic, item) VALUES (?, ?)`, id, item); err != nil {
				return err
			}
		}
		return nil
	})
	return id, err
}

func matching(ctx context.Context, tx *sql.Tx, list []text) ([]int64, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id, title, about FROM news_item`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		var title, about string
		if err := rows.Scan(&id, &title, &about); err != nil {
			return nil, err
		}
		if isAbout(list, title, about) {
			out = append(out, id)
		}
	}
	return out, rows.Err()
}

// DropTopic forgets a topic. The articles stay.
func (d *Desk) DropTopic(ctx context.Context, id int64) error {
	return one(d.db.ExecContext(ctx, `DELETE FROM news_topic WHERE id = ?`, id))
}

// change runs f as one step: all of it is kept, or nothing.
func (d *Desk) change(ctx context.Context, f func(*sql.Tx) error) error {
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := f(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// one is for changes of a single row that has to be there.
func one(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return errors.Join(err, ErrGone)
	}
	return nil
}
