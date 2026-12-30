package knowledge

import (
	"context"
	"encoding/json"
	"time"
)

// MostAnswers are kept for one set. The oldest go first.
const MostAnswers = 200

// Answer is a question that was answered, with the words of the pieces the answer rests on.
type Answer struct {
	ID        int64     `json:"id"`
	Question  string    `json:"question"`
	Reply     Reply     `json:"reply"`
	CreatedAt time.Time `json:"created_at"`
}

// Keep stores an answer. What it rests on is stored with it, so that it can still be checked when a document has left the set.
func (l *Library) Keep(ctx context.Context, set, question string, r Reply) (int64, error) {
	raw, err := json.Marshal(r)
	if err != nil {
		return 0, err
	}
	tx, err := l.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	made, err := tx.ExecContext(ctx, `INSERT INTO knowledge_answer (set_id, question, reply_json, created_at) VALUES (?, ?, ?, ?)`, set, question, string(raw), time.Now().UnixMilli())
	if err != nil {
		return 0, err
	}
	id, err := made.LastInsertId()
	if err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM knowledge_answer WHERE set_id = ?1 AND id NOT IN (SELECT id FROM knowledge_answer WHERE set_id = ?1 ORDER BY id DESC LIMIT ?2)`, set, MostAnswers); err != nil {
		return 0, err
	}
	return id, tx.Commit()
}

// Answers returns what was asked in a set, the newest first.
func (l *Library) Answers(ctx context.Context, set string) ([]Answer, error) {
	rows, err := l.db.QueryContext(ctx, `SELECT id, question, reply_json, created_at FROM knowledge_answer WHERE set_id = ? ORDER BY id DESC`, set)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Answer{}
	for rows.Next() {
		var a Answer
		var raw string
		var at int64
		if err := rows.Scan(&a.ID, &a.Question, &raw, &at); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(raw), &a.Reply); err != nil {
			return nil, err
		}
		a.CreatedAt = time.UnixMilli(at)
		out = append(out, a)
	}
	return out, rows.Err()
}

// Forget deletes one answer.
func (l *Library) Forget(ctx context.Context, id int64) error {
	_, err := l.db.ExecContext(ctx, `DELETE FROM knowledge_answer WHERE id = ?`, id)
	return err
}

// ForgetAll deletes every answer of a set. The set and its documents stay.
func (l *Library) ForgetAll(ctx context.Context, set string) error {
	_, err := l.db.ExecContext(ctx, `DELETE FROM knowledge_answer WHERE set_id = ?`, set)
	return err
}
