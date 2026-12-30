package reports

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"maps"
	"path/filepath"
	"slices"
	"time"
)

const mostSeen = 200

// Origin is where the tables of a file came from. Sum stands for its content. The page never sees either.
type Origin struct {
	Path string `json:"path"`
	Sum  string `json:"sum"`
}

// Loaded is a file that was read again.
type Loaded struct {
	Origin
	Sheets []Sheet
}

// Seen is a report that was looked at. Gone: its template was deleted.
type Seen struct {
	ID       string    `json:"id"`
	Template string    `json:"template"` // its name
	File     string    `json:"file"`
	Gone     bool      `json:"gone"`
	SeenAt   time.Time `json:"seen_at"`
}

// Reopened is a report as it was, on the files as they are now.
type Reopened struct {
	Opened  Opened   `json:"opened"`
	Query   Query    `json:"query"`
	Changed bool     `json:"changed"` // a file has another content now
	Lost    []string `json:"lost"`    // second tables whose files are not there any more
}

// choice is what the person chose for a report. It has no cells of the tables but the values of a filter.
type choice struct {
	Query  Query                        `json:"query"`
	Said   map[string]map[string]string `json:"said"`
	Tables []string                     `json:"tables"` // those that were filled
	More   map[string]Origin            `json:"more"`   // by second table
}

// CameFrom notes where a table of an open report was read, so that the report can be opened again. An empty table is the main one.
func (d *Desk) CameFrom(id, table string, o Origin) error {
	s, err := d.session(id)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.from == nil {
		s.from = map[string]Origin{}
	}
	s.from[table] = o
	return nil
}

// note stores what is looked at, in place of the last look at the same file with the same template. The caller holds the session.
func (d *Desk) note(ctx context.Context, s *session, q Query) error {
	main, ok := s.from[""]
	if !ok || s.sample || q.Draft != "" || d.o.Keep == nil || !d.o.Keep() {
		return nil
	}
	q.Dark = false
	more := maps.Clone(s.from)
	delete(more, "")
	raw, err := json.Marshal(choice{Query: q, Said: s.said, Tables: slices.Sorted(maps.Keys(s.at)), More: more})
	if err != nil {
		return err
	}
	if _, err := d.o.DB.ExecContext(ctx, `INSERT INTO report_seen (id, template, name, path, sum, choice_json, seen_at) VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (template, path) DO UPDATE SET name = excluded.name, sum = excluded.sum, choice_json = excluded.choice_json, seen_at = excluded.seen_at`,
		rand.Text(), s.tpl.ID, s.tpl.Name, main.Path, main.Sum, string(raw), d.o.Now().UnixMilli()); err != nil {
		return err
	}
	_, err = d.o.DB.ExecContext(ctx, `DELETE FROM report_seen WHERE id NOT IN (SELECT id FROM report_seen ORDER BY seen_at DESC, rowid DESC LIMIT ?)`, mostSeen)
	return err
}

// Seen lists the reports that were looked at, the last one first.
func (d *Desk) Seen(ctx context.Context) ([]Seen, error) {
	rows, err := d.o.DB.QueryContext(ctx, `SELECT id, template, name, path, seen_at FROM report_seen ORDER BY seen_at DESC, rowid DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out, templates := []Seen{}, []string{}
	for rows.Next() {
		var x Seen
		var template, path string
		var at int64
		if err := rows.Scan(&x.ID, &template, &x.Template, &path, &at); err != nil {
			return nil, err
		}
		x.File, x.SeenAt = filepath.Base(path), time.UnixMilli(at)
		out, templates = append(out, x), append(templates, template)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	for i := range out {
		k, err := d.find(ctx, templates[i])
		if errors.Is(err, ErrGone) {
			out[i].Gone = true
		} else if err != nil {
			return nil, err
		} else {
			out[i].Template = k.Name // it may have another name or language now
		}
	}
	return out, nil
}

// SeenFiles returns where the files of a report were: the main one, and those of second tables.
func (d *Desk) SeenFiles(ctx context.Context, id string) (string, map[string]Origin, error) {
	_, path, _, c, err := d.seen(ctx, id)
	return path, c.More, err
}

func (d *Desk) seen(ctx context.Context, id string) (template, path, sum string, c choice, err error) {
	var raw string
	err = d.o.DB.QueryRowContext(ctx, `SELECT template, path, sum, choice_json FROM report_seen WHERE id = ?`, id).Scan(&template, &path, &sum, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", "", c, ErrClosed
	}
	if err == nil {
		err = json.Unmarshal([]byte(raw), &c)
	}
	return template, path, sum, c, err
}

// Reopen shows a report again: the same template, columns, tables and choice, on files that were read just now. A second table without a file is left out.
func (d *Desk) Reopen(ctx context.Context, id string, main Loaded, more map[string]Loaded) (Reopened, error) {
	template, path, sum, c, err := d.seen(ctx, id)
	if err != nil {
		return Reopened{}, err
	}
	o, err := d.Open(ctx, template, filepath.Base(main.Path), main.Sheets)
	if err != nil {
		return Reopened{}, err
	}
	if err := d.CameFrom(o.Session, "", main.Origin); err != nil {
		return Reopened{}, err
	}
	out := Reopened{Query: c.Query, Changed: main.Sum != sum, Lost: []string{}}
	for _, table := range slices.Sorted(maps.Keys(c.More)) {
		file, ok := more[table]
		if !ok {
			if i := slices.IndexFunc(o.Tables, func(t TableNeed) bool { return t.ID == table }); i >= 0 {
				out.Lost = append(out.Lost, o.Tables[i].Name)
			}
			continue
		}
		if _, err := d.Add(ctx, o.Session, table, filepath.Base(file.Path), file.Sheets); errors.Is(err, ErrTable) { // the template was changed meanwhile
			continue
		} else if err != nil {
			return Reopened{}, err
		}
		if err := d.CameFrom(o.Session, table, file.Origin); err != nil {
			return Reopened{}, err
		}
		out.Changed = out.Changed || file.Sum != c.More[table].Sum
	}
	s, err := d.session(o.Session)
	if err != nil {
		return Reopened{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, spec := range s.tpl.Tables {
		from, extra := c.More[spec.ID]
		if _, filled := s.at[spec.ID]; i > 0 && filled && !extra && !slices.Contains(c.Tables, spec.ID) {
			s.remove(spec.ID) // the person left it out
		}
		if extra && more[spec.ID].Sheets == nil {
			s.remove(spec.ID)
			s.from[spec.ID] = from // looked for again the next time: its disk may only be unplugged
		}
	}
	for table, n := range s.at {
		said := maps.Clone(c.Said[table])
		maps.DeleteFunc(said, func(_, column string) bool { return column != "" && !slices.Contains(s.sheets[n].Columns, column) })
		if len(said) > 0 {
			s.said[table] = said
		}
	}
	if out.Opened, err = d.opened(ctx, s); err != nil {
		return Reopened{}, err
	}
	if main.Path != path { // the person showed where it is now
		_, err = d.o.DB.ExecContext(ctx, `UPDATE OR REPLACE report_seen SET path = ? WHERE id = ?`, main.Path, id)
	}
	return out, err
}

// ForgetSeen takes a report off the list. The files stay as they are.
func (d *Desk) ForgetSeen(ctx context.Context, id string) error {
	_, err := d.o.DB.ExecContext(ctx, `DELETE FROM report_seen WHERE id = ?`, id)
	return err
}
