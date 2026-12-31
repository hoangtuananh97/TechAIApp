// Package knowledge keeps sets of documents and answers questions about them. The documents stay on this computer and are never changed.
package knowledge

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"localai/internal/parsers"
)

const (
	mostName  = 200  // letters
	mostAbout = 1000 // letters
)

// CodeSetFull is the reason of a document that has more pieces than its set has room for.
const CodeSetFull = "set_full"

// Limits keep the sets at a size that every computer can search quickly. Sets that are larger already stay as they are.
type Limits struct {
	File      int64 // bytes of a document
	Sources   int   // documents in a set
	Pieces    int   // pieces of a document
	SetPieces int   // pieces in a set
	Vectors   int   // pieces of all sets that can be found by what they mean; the rest is only found by its words
}

// DefaultLimits apply when New is given none.
var DefaultLimits = Limits{File: 20 << 20, Sources: 100, Pieces: 2000, SetPieces: 10_000, Vectors: 20_000}

var (
	ErrName  = errors.New("a set needs a name that is not too long")
	ErrGone  = errors.New("this set or document is not there any more")
	ErrFull  = errors.New("the set has too many documents")
	ErrTwice = errors.New("this document is already in the set")
)

// Set is a number of documents about one thing.
type Set struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	About     string    `json:"about"`
	Sources   int       `json:"sources"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Asked     int       `json:"asked"`              // how many answers are kept
	Question  string    `json:"question,omitempty"` // the last one
	AskedAt   time.Time `json:"asked_at,omitzero"`  // when that was
}

// Source is a document in a set.
type Source struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Size      int64     `json:"size"`
	Pieces    int       `json:"pieces"`
	Error     string    `json:"error"`     // the code of why it could not be read; empty when it could
	Reason    string    `json:"reason_vi"` // the same in words, filled in by who shows it
	CreatedAt time.Time `json:"created_at"`
	Old       bool      `json:"old"` // an earlier version of the app read it and its original is gone: adding it again finds more
	// Only Add tells the next two.
	Replaced bool     `json:"replaced,omitempty"` // it took the place of what was read from the same path before
	Alike    []string `json:"alike,omitempty"`    // documents with the same name from other folders; the person says whether they are older ones of it
}

// Reader reads files. A parsers.Worker does it in a process of its own.
type Reader interface {
	Plain(ctx context.Context, f parsers.Format, file []byte) (string, error)
}

// Library holds the sets.
type Library struct {
	db     *sql.DB
	reader Reader
	// Limits is asked each time, so that a changed setting counts at once.
	Limits func() Limits
	// Near returns the vectors of some sets whose meaning is nearest to a text, the nearest first, or none. It may be nil. A Preparer has one.
	Near func(ctx context.Context, sets []string, text string, most int) []int64
}

func New(db *sql.DB, r Reader) *Library {
	return &Library{db: db, reader: r, Limits: func() Limits { return DefaultLimits }}
}

func checked(name, about string) (string, string, error) {
	name, about = strings.Join(strings.Fields(name), " "), strings.TrimSpace(about)
	if name == "" || utf8.RuneCountInString(name) > mostName || utf8.RuneCountInString(about) > mostAbout {
		return "", "", ErrName
	}
	return name, about, nil
}

func (l *Library) Create(ctx context.Context, name, about string) (Set, error) {
	name, about, err := checked(name, about)
	if err != nil {
		return Set{}, err
	}
	now := time.Now().Truncate(time.Second)
	s := Set{ID: rand.Text(), Name: name, About: about, CreatedAt: now, UpdatedAt: now}
	_, err = l.db.ExecContext(ctx, `INSERT INTO knowledge_set (id, name, about, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`, s.ID, name, about, now.Unix(), now.Unix())
	return s, err
}

func (l *Library) Rename(ctx context.Context, id, name, about string) error {
	name, about, err := checked(name, about)
	if err != nil {
		return err
	}
	return one(l.db.ExecContext(ctx, `UPDATE knowledge_set SET name = ?, about = ?, updated_at = ? WHERE id = ?`, name, about, time.Now().Unix(), id))
}

// Delete forgets a set and what was read. The documents themselves stay where they are.
func (l *Library) Delete(ctx context.Context, id string) error {
	return one(l.db.ExecContext(ctx, `DELETE FROM knowledge_set WHERE id = ?`, id))
}

// List returns the sets, the one changed last first.
func (l *Library) List(ctx context.Context) ([]Set, error) {
	rows, err := l.db.QueryContext(ctx, `SELECT s.id, name, about, (SELECT count(*) FROM knowledge_source WHERE set_id = s.id), s.created_at, updated_at,
		(SELECT count(*) FROM knowledge_answer WHERE set_id = s.id), coalesce(a.question, ''), coalesce(a.created_at, 0)
		FROM knowledge_set s LEFT JOIN knowledge_answer a ON a.id = (SELECT max(id) FROM knowledge_answer WHERE set_id = s.id) ORDER BY updated_at DESC, s.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Set{}
	for rows.Next() {
		var s Set
		var made, changed, asked int64
		if err := rows.Scan(&s.ID, &s.Name, &s.About, &s.Sources, &made, &changed, &s.Asked, &s.Question, &asked); err != nil {
			return nil, err
		}
		s.CreatedAt, s.UpdatedAt = time.Unix(made, 0), time.Unix(changed, 0)
		if s.Asked > 0 {
			s.AskedAt = time.UnixMilli(asked)
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// Sources returns the documents of a set, the newest first.
func (l *Library) Sources(ctx context.Context, set string) ([]Source, error) {
	rows, err := l.db.QueryContext(ctx, `SELECT id, name, size, (SELECT count(*) FROM knowledge_piece WHERE source_id = s.id), error_code, created_at, stale = ? FROM knowledge_source s WHERE set_id = ? ORDER BY created_at DESC, rowid DESC`, leftSoft, set)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Source{}
	for rows.Next() {
		var s Source
		var made int64
		if err := rows.Scan(&s.ID, &s.Name, &s.Size, &s.Pieces, &s.Error, &made, &s.Old); err != nil {
			return nil, err
		}
		s.CreatedAt = time.Unix(made, 0)
		out = append(out, s)
	}
	return out, rows.Err()
}

// Path returns where a document was when the person chose it.
func (l *Library) Path(ctx context.Context, source string) (string, error) {
	var p string
	err := l.db.QueryRowContext(ctx, `SELECT path FROM knowledge_source WHERE id = ?`, source).Scan(&p)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrGone
	}
	return p, err
}

// Drop takes a document out of its set.
func (l *Library) Drop(ctx context.Context, source string) error {
	tx, err := l.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := one(tx.ExecContext(ctx, `UPDATE knowledge_set SET updated_at = ? WHERE id = (SELECT set_id FROM knowledge_source WHERE id = ?)`, time.Now().Unix(), source)); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM knowledge_source WHERE id = ?`, source); err != nil {
		return err
	}
	return tx.Commit()
}

// held is a document that is in a set already.
type held struct {
	id, name, path, sum string
	good, stale         bool // it could be read; an earlier version of the app did it
	pieces              int
}

func (l *Library) held(ctx context.Context, set string) ([]held, error) {
	rows, err := l.db.QueryContext(ctx, `SELECT id, name, path, sum, error_code = '', stale > 0, (SELECT count(*) FROM knowledge_piece WHERE source_id = s.id) FROM knowledge_source s
		WHERE set_id = ? ORDER BY created_at DESC, rowid DESC`, set)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []held
	for rows.Next() {
		var h held
		if err := rows.Scan(&h.id, &h.name, &h.path, &h.sum, &h.good, &h.stale, &h.pieces); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// Add reads a document into a set. One that comes from the same path as another takes its place: it is the same document after a change. When it cannot be
// read, the old one stays, and the new one is in the list with the reason, so that the person sees what is missing.
func (l *Library) Add(ctx context.Context, set, name, path string, file []byte) (Source, error) {
	limits := l.Limits()
	raw := sha256.Sum256(file)
	sum := hex.EncodeToString(raw[:])
	s := Source{ID: rand.Text(), Name: name, Size: int64(len(file)), CreatedAt: time.Now().Truncate(time.Second)}
	all, err := l.held(ctx, set)
	if err != nil {
		return s, err
	}
	var old, good []held // old ones make room for it
	known, count, there := false, 0, 0
	for _, h := range all {
		switch {
		case h.sum == sum || path != "" && h.path == path:
			old = append(old, h)
			if h.good {
				good, known = append(good, h), known || h.sum == sum
			}
		case h.good:
			count, there = count+1, there+h.pieces
			if strings.EqualFold(norm.NFC.String(h.name), norm.NFC.String(name)) { // macOS and Windows write the same name in their own way
				s.Alike = append(s.Alike, h.id)
			}
		}
	}
	switch {
	case known && len(good) == 1 && !good[0].stale:
		for _, h := range old {
			if !h.good { // a try that failed meanwhile
				if err := l.Drop(ctx, h.id); err != nil {
					return s, err
				}
			}
		}
		return s, ErrTwice
	case count >= limits.Sources:
		return s, ErrFull
	}
	pieces, err := l.read(ctx, name, file, limits)
	if ctx.Err() != nil {
		return s, ctx.Err()
	}
	if err == nil && there+len(pieces) > limits.SetPieces {
		pieces, err = nil, &parsers.Error{Code: CodeSetFull}
	}
	if p := (*parsers.Error)(nil); errors.As(err, &p) {
		if known {
			return s, ErrTwice // it could be read before, and that is still there
		}
		s.Error, s.Alike = p.Code, nil
		old = slices.DeleteFunc(old, func(h held) bool { return h.good })
	} else if err != nil {
		return s, err
	} else if len(good) > 0 {
		s.ID, s.Replaced = good[0].id, true // so that earlier answers can still open it
	}
	s.Pieces = len(pieces)
	tx, err := l.db.BeginTx(ctx, nil)
	if err != nil {
		return s, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := one(tx.ExecContext(ctx, `UPDATE knowledge_set SET updated_at = ? WHERE id = ?`, s.CreatedAt.Unix(), set)); err != nil {
		return s, err
	}
	for _, h := range old {
		if _, err := tx.ExecContext(ctx, `DELETE FROM knowledge_source WHERE id = ?`, h.id); err != nil {
			return s, err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO knowledge_source (id, set_id, name, path, size, sum, error_code, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		s.ID, set, name, path, s.Size, sum, s.Error, s.CreatedAt.Unix()); err != nil {
		return s, err
	}
	if err := fill(ctx, tx, s.ID, name, pieces); err != nil {
		return s, err
	}
	return s, tx.Commit()
}

// fill gives a document its pieces.
func fill(ctx context.Context, tx *sql.Tx, source, name string, pieces []piece) error {
	for i, p := range pieces {
		r, err := tx.ExecContext(ctx, `INSERT INTO knowledge_piece (source_id, seq, place, text) VALUES (?, ?, ?, ?)`, source, i, p.place, p.text)
		if err != nil {
			return err
		}
		id, err := r.LastInsertId()
		if err != nil {
			return err
		}
		if err := index(ctx, tx, id, name, p); err != nil {
			return err
		}
	}
	return nil
}

// index lets a piece be found by its words.
func index(ctx context.Context, tx *sql.Tx, id int64, name string, p piece) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO knowledge_words (rowid, words) VALUES (?, ?)`, id, indexed(name, p))
	return err
}

func (l *Library) read(ctx context.Context, name string, file []byte, limits Limits) ([]piece, error) {
	if int64(len(file)) > limits.File {
		return nil, &parsers.Error{Code: parsers.CodeTooBig, Value: limits.File}
	}
	format, err := parsers.ReadableFormat(name)
	if err != nil {
		return nil, err
	}
	var text string
	if format == parsers.CSVTable { // others get only the first rows of a long one
		text, err = parsers.CSVText(file)
	} else {
		text, err = l.reader.Plain(ctx, format, file)
	}
	if err != nil {
		return nil, err
	}
	pieces := cut(text, limits.Pieces)
	switch {
	case len(pieces) == 0:
		return nil, &parsers.Error{Code: parsers.CodeEmpty}
	case len(pieces) > limits.Pieces:
		return nil, &parsers.Error{Code: parsers.CodeBlocks}
	}
	return pieces, nil
}

func one(r sql.Result, err error) error {
	if err != nil {
		return err
	}
	if n, err := r.RowsAffected(); err != nil || n > 0 {
		return err
	}
	return ErrGone
}
