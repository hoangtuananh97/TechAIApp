package translate

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

const (
	mostKept    = 200
	keptExcerpt = 200 // letters of a text in the list
)

// KeptText is a pasted text that was translated. In a list Text is only its beginning.
type KeptText struct {
	ID        string     `json:"id"`
	Asked     string     `json:"asked"` // the language that was chosen for it; empty: found out from the text
	Source    string     `json:"source"`
	Target    string     `json:"target"`
	Text      string     `json:"text"`
	Result    TextResult `json:"result"`
	CreatedAt time.Time  `json:"created_at"`
}

// keepText stores a translation in place of an older one of the same text into the same language.
func (t *Translator) keepText(ctx context.Context, id, text string, o Options, r TextResult) error {
	raw, err := json.Marshal(r)
	if err != nil {
		return err
	}
	tx, err := t.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM translation WHERE text = ? AND target = ? AND asked = ?`, text, o.Target, o.Source); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO translation (id, asked, source, target, text, result_json, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`, id, o.Source, r.Source, o.Target, text, string(raw), time.Now().UnixMilli()); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM translation WHERE id NOT IN (SELECT id FROM translation ORDER BY created_at DESC, rowid DESC LIMIT ?)`, mostKept); err != nil {
		return err
	}
	return tx.Commit()
}

// Texts lists the pasted texts that were translated, the newest first and without their translations.
func (t *Translator) Texts(ctx context.Context) ([]KeptText, error) {
	rows, err := t.db.QueryContext(ctx, `SELECT id, asked, source, target, substr(ltrim(text, char(9, 10, 13, 32)), 1, ?), created_at FROM translation ORDER BY created_at DESC, rowid DESC`, keptExcerpt)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []KeptText{}
	for rows.Next() {
		k := KeptText{Result: TextResult{Failed: []Issue{}}}
		var at int64
		if err := rows.Scan(&k.ID, &k.Asked, &k.Source, &k.Target, &k.Text, &at); err != nil {
			return nil, err
		}
		k.CreatedAt = time.UnixMilli(at)
		out = append(out, k)
	}
	return out, rows.Err()
}

// KeptText returns a whole text with its translation.
func (t *Translator) KeptText(ctx context.Context, id string) (KeptText, error) {
	k := KeptText{ID: id}
	var raw string
	var at int64
	err := t.db.QueryRowContext(ctx, `SELECT asked, source, target, text, result_json, created_at FROM translation WHERE id = ?`, id).Scan(&k.Asked, &k.Source, &k.Target, &k.Text, &raw, &at)
	if errors.Is(err, sql.ErrNoRows) {
		return k, ErrNoRun
	}
	if err != nil {
		return k, err
	}
	k.CreatedAt = time.UnixMilli(at)
	return k, json.Unmarshal([]byte(raw), &k.Result)
}

// RemoveText deletes a text and its translation.
func (t *Translator) RemoveText(ctx context.Context, id string) error {
	_, err := t.db.ExecContext(ctx, `DELETE FROM translation WHERE id = ?`, id)
	return err
}
