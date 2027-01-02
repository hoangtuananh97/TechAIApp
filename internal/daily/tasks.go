package daily

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// Add keeps what the person said or typed, one task or many, before any model reads it.
func (d *Desk) Add(ctx context.Context, text string) (int64, error) {
	text = strings.TrimSpace(norm.NFC.String(text))
	switch {
	case text == "":
		return 0, ErrEmpty
	case utf8.RuneCountInString(text) > mostLetters:
		return 0, ErrTooLong
	case len(lines(text)) > mostTasks:
		return 0, ErrTooMany
	}
	var id int64
	err := d.db.QueryRowContext(ctx, `INSERT INTO daily_note (text, state, created_at) VALUES (?, ?, ?) RETURNING id`, text, waiting, d.o.Now().UnixMilli()).Scan(&id)
	return id, err
}

// Create adds one task just as the person filled it in.
func (d *Desk) Create(ctx context.Context, e Edit) (int64, error) {
	e, err := checked(e)
	if err != nil {
		return 0, err
	}
	var id int64
	err = d.db.QueryRowContext(ctx, `INSERT INTO daily_task (title, kind, level, day, time, due_by, touched, created_at) VALUES (?, ?, ?, ?, ?, ?, 1, ?) RETURNING id`,
		e.Title, e.Kind, e.Level, e.Day, e.Time, byPerson(e.Day), d.o.Now().UnixMilli()).Scan(&id)
	return id, err
}

// Save changes a task. A day that stays as it was is still an idea of the model, when it was one.
func (d *Desk) Save(ctx context.Context, e Edit) error {
	e, err := checked(e)
	if err != nil {
		return err
	}
	return one(d.db.ExecContext(ctx, `UPDATE daily_task SET title = ?1, kind = ?2, level = ?3, due_by = iif(day = ?4 AND time = ?5, due_by, ?6), day = ?4, time = ?5, touched = 1 WHERE id = ?7`,
		e.Title, e.Kind, e.Level, e.Day, e.Time, byPerson(e.Day), e.ID))
}

func byPerson(day string) string {
	if day == "" {
		return ""
	}
	return person
}

func checked(e Edit) (Edit, error) {
	e.Title = strings.Join(strings.Fields(norm.NFC.String(e.Title)), " ")
	e.Kind, e.Level = cmp.Or(e.Kind, "other"), cmp.Or(e.Level, Normal)
	switch {
	case e.Title == "":
		return e, ErrEmpty
	case utf8.RuneCountInString(e.Title) > longTitle:
		return e, ErrTooLong
	case !slices.Contains(kinds, e.Kind):
		return e, ErrKind
	case !slices.Contains(levels, e.Level):
		return e, ErrLevel
	case !isForm(dayForm, e.Day), !isForm(hourForm, e.Time), e.Day == "" && e.Time != "":
		return e, ErrDay
	}
	return e, nil
}

// isForm says whether a text is empty or written just like the form.
func isForm(form, s string) bool {
	at, err := time.Parse(form, s)
	return s == "" || err == nil && at.Format(form) == s
}

// Accept makes the day that the model had an idea of the one of the person.
func (d *Desk) Accept(ctx context.Context, task int64) error {
	return one(d.db.ExecContext(ctx, `UPDATE daily_task SET due_by = iif(due_by = 'ai', 'person', due_by), touched = 1 WHERE id = ?`, task))
}

// Rank changes the priority of a task and nothing else.
func (d *Desk) Rank(ctx context.Context, task int64, level string) error {
	if !slices.Contains(levels, level) {
		return ErrLevel
	}
	return one(d.db.ExecContext(ctx, `UPDATE daily_task SET level = ?, touched = 1 WHERE id = ?`, level, task))
}

// Move puts a task into another state. When it was begun and done is only noted the first time.
func (d *Desk) Move(ctx context.Context, task int64, state string) error {
	if !slices.Contains(states, state) {
		return ErrState
	}
	return one(d.db.ExecContext(ctx, `UPDATE daily_task SET state = ?1, touched = 1,
		started_at = CASE ?1 WHEN 'todo' THEN NULL WHEN 'doing' THEN ifnull(started_at, ?2) ELSE started_at END,
		done_at = iif(?1 = 'done', ifnull(done_at, ?2), NULL) WHERE id = ?3`, state, d.o.Now().UnixMilli(), task))
}

// Drop deletes a task, and the words it came from when nothing else came from them.
func (d *Desk) Drop(ctx context.Context, task int64) error {
	return d.change(ctx, func(tx *sql.Tx) error {
		var note sql.NullInt64
		err := tx.QueryRowContext(ctx, `DELETE FROM daily_task WHERE id = ? RETURNING note`, task).Scan(&note)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrGone
		}
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM daily_note WHERE id = ? AND state <> 'waiting' AND NOT EXISTS (SELECT 1 FROM daily_task t WHERE t.note = daily_note.id)`, note)
		return err
	})
}

// View returns what is not done, and what was done today.
func (d *Desk) View(ctx context.Context) (View, error) {
	at := d.o.Now()
	v := View{Notes: []Note{}}
	tasks, err := d.tasks(ctx, `t.done_at IS NULL OR t.done_at >= ?`, midnight(at).UnixMilli())
	if err != nil {
		return v, err
	}
	v.Tasks = Order(tasks, at)
	err = d.db.QueryRowContext(ctx, `SELECT ifnull(max(day), '') FROM daily_report WHERE NOT seen`).Scan(&v.ReportDay)
	if err != nil {
		return v, err
	}
	rows, err := d.db.QueryContext(ctx, `SELECT id, text, state FROM daily_note n WHERE state = 'waiting' OR state = 'plain' AND EXISTS (SELECT 1 FROM daily_task t WHERE t.note = n.id AND `+open+`) ORDER BY id`)
	if err != nil {
		return v, err
	}
	defer rows.Close()
	for rows.Next() {
		var n Note
		if err := rows.Scan(&n.ID, &n.Text, &n.State); err != nil {
			return v, err
		}
		v.Notes = append(v.Notes, n)
	}
	return v, rows.Err()
}

// open is the condition for tasks that a model may still change.
const open = `t.state = 'todo' AND NOT t.touched`

// tasks returns the tasks that meet a condition, in no order that means anything.
func (d *Desk) tasks(ctx context.Context, where string, args ...any) ([]Task, error) {
	rows, err := d.db.QueryContext(ctx, `SELECT t.id, ifnull(t.note, 0), t.title, t.kind, t.level, t.state, t.day, t.time, t.due_by, ifnull(n.text, ''), t.created_at, t.started_at, t.done_at
		FROM daily_task t LEFT JOIN daily_note n ON n.id = t.note WHERE `+where+` ORDER BY t.id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	zone := d.o.Now().Location()
	out := []Task{}
	for rows.Next() {
		var t Task
		var created int64
		var started, done sql.NullInt64
		if err := rows.Scan(&t.ID, &t.Note, &t.Title, &t.Kind, &t.Level, &t.State, &t.Day, &t.Time, &t.DueBy, &t.Said, &created, &started, &done); err != nil {
			return nil, err
		}
		t.CreatedAt, t.StartedAt, t.DoneAt = time.UnixMilli(created).In(zone), moment(started, zone), moment(done, zone)
		out = append(out, t)
	}
	return out, rows.Err()
}

func moment(ms sql.NullInt64, zone *time.Location) *time.Time {
	if !ms.Valid {
		return nil
	}
	at := time.UnixMilli(ms.Int64).In(zone)
	return &at
}

func midnight(at time.Time) time.Time {
	y, m, d := at.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, at.Location())
}

// lines are those of a text with words in them.
func lines(text string) (out []string) {
	for l := range strings.Lines(text) {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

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
