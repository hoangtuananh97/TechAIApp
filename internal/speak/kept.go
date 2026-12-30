package speak

import (
	"context"
	"time"
)

const (
	mostKept = 200
	// codeCleared is told of a stopped reading whose sound had to go. Its words are there, so it can be read again.
	codeCleared = "cleared"
	bytesPerMS  = rate * 2 / 1000
)

// Kept is a reading in the list.
type Kept struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Voice     string    `json:"voice"`
	State     string    `json:"state"`
	Code      string    `json:"code"` // why it failed, or "cleared"
	Saved     bool      `json:"saved"`
	Passing   bool      `json:"passing"` // it goes when the next one comes
	Lines     int       `json:"lines"`
	Read      int       `json:"read"` // sentences that can be heard
	MS        int       `json:"ms"`   // how long they are at the chosen speed
	CreatedAt time.Time `json:"created_at"`
}

// List returns all readings, the newest first.
func (d *Desk) List(ctx context.Context) ([]Kept, error) {
	rows, err := d.o.Store.DB.QueryContext(ctx, `SELECT id, title, voice, r.state, error_code, saved, passing, created_at, count(l.seq), coalesce(sum(l.state IN ('read', 'heard')), 0), CAST(coalesce(sum(ms), 0) / speed AS INTEGER)
		FROM reading r LEFT JOIN reading_line l ON l.reading = r.id GROUP BY r.id ORDER BY created_at DESC, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Kept{}
	for rows.Next() {
		var k Kept
		var at int64
		if err := rows.Scan(&k.ID, &k.Title, &k.Voice, &k.State, &k.Code, &k.Saved, &k.Passing, &at, &k.Lines, &k.Read, &k.MS); err != nil {
			return nil, err
		}
		k.CreatedAt = time.UnixMicro(at)
		out = append(out, k)
	}
	return out, rows.Err()
}

// Open brings a reading back to the page. Work on another one goes on.
func (d *Desk) Open(ctx context.Context, id string) error {
	d.change.Lock()
	defer d.change.Unlock()
	// Later than every other one, whatever the clock says.
	n, err := d.o.Store.DB.ExecContext(ctx, `UPDATE reading SET opened_at = max(?, (SELECT max(opened_at) + 1 FROM reading)) WHERE id = ?`, time.Now().UnixMicro(), id)
	if err != nil {
		return err
	}
	if n, err := n.RowsAffected(); err != nil || n == 0 {
		return ErrGone
	}
	d.changed()
	return nil
}

// makeRoom deletes what goes when a new reading comes: the one that was not to be kept, and the oldest when there are too many. The caller holds change.
func (d *Desk) makeRoom(ctx context.Context, keep bool) error {
	if keep { // the person wants to keep things now, so the last one stays too
		if _, err := d.o.Store.DB.ExecContext(ctx, `UPDATE reading SET passing = 0`); err != nil {
			return err
		}
	}
	list, err := d.ids(ctx, `SELECT id FROM reading WHERE passing = 1 OR id NOT IN (SELECT id FROM reading ORDER BY opened_at DESC LIMIT ?)`, mostKept-1)
	for _, id := range list {
		if err := d.clear(ctx, id); err != nil {
			return err
		}
	}
	return err
}

func (d *Desk) ids(ctx context.Context, query string, args ...any) (out []string, _ error) {
	rows, err := d.o.Store.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// trim throws away the sound of the readings that were not opened for longest until the rest has room. Their words stay.
// The one on the page and the one in work are never touched.
func (d *Desk) trim(ctx context.Context) {
	d.change.Lock()
	defer d.change.Unlock()
	if d.o.Room == nil || ctx.Err() != nil {
		return
	}
	var all int64
	if d.o.Store.DB.QueryRowContext(ctx, `SELECT coalesce(sum(ms), 0) FROM reading_line`).Scan(&all) != nil {
		return // it is tried again after the next reading
	}
	over := all*bytesPerMS - d.o.Room()
	if over <= 0 {
		return
	}
	list, _ := d.ids(ctx, `SELECT id FROM reading WHERE state <> 'running' AND opened_at < (SELECT max(opened_at) FROM reading) ORDER BY opened_at`)
	for _, id := range list {
		if over <= 0 {
			return
		}
		r, err := d.get(ctx, id)
		if err != nil || r == nil {
			return
		}
		freed, err := d.silence(ctx, r)
		if err != nil {
			return
		}
		over -= freed
	}
}

// silence throws the sound of a reading away and tells how many bytes that was.
func (d *Desk) silence(ctx context.Context, r *Reading) (int64, error) {
	var ms int64
	if err := d.o.Store.DB.QueryRowContext(ctx, `SELECT coalesce(sum(ms), 0) FROM reading_line WHERE reading = ?`, r.ID).Scan(&ms); err != nil || ms == 0 {
		return 0, err
	}
	tx, err := d.o.Store.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `UPDATE reading_line SET state = 'waiting', doubt = 0, ms = 0, take = take + 1 WHERE reading = ? AND state <> 'waiting'`, r.ID); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE reading SET state = 'stopped', error_code = ? WHERE id = ?`, codeCleared, r.ID); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	for _, l := range r.Lines {
		if l.there() {
			d.forget(fileName(r.ID, l.Seq, l.Take))
		}
	}
	return ms * bytesPerMS, nil
}
