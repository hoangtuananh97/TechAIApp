package knowledge

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"slices"
	"strings"

	"localai/internal/parsers"
)

// What a document that an earlier version of the app read still waits for.
const (
	toRenew  = 1
	leftSoft = 2 // its original is needed and was not there; adding it again helps
)

// aged is a document that an earlier version of the app read.
type aged struct {
	id, set, name, path, sum string
	size                     int64
	stale                    int
}

// Renew brings documents up to date that an earlier version of the app read: their pieces name all headings above them, and can be found by words in Chinese
// and Japanese. Only headings need the original, and only one that is still the same is read, because that is what the person gave. told gets the set of
// each document that changed. What fails for a document is tried again the next time.
func (l *Library) Renew(ctx context.Context, open func(path string, most int64) ([]byte, error), told func(set string)) error {
	rows, err := l.db.QueryContext(ctx, `SELECT id, set_id, name, path, sum, size, stale FROM knowledge_source WHERE stale > 0 ORDER BY rowid`)
	if err != nil {
		return err
	}
	defer rows.Close()
	var all []aged
	for rows.Next() {
		var a aged
		if err := rows.Scan(&a.id, &a.set, &a.name, &a.path, &a.sum, &a.size, &a.stale); err != nil {
			return err
		}
		all = append(all, a)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, a := range all {
		changed, err := l.renew(ctx, a, open)
		if err != nil {
			return err
		}
		if changed {
			told(a.set)
		}
	}
	return nil
}

func (l *Library) renew(ctx context.Context, a aged, open func(string, int64) ([]byte, error)) (changed bool, err error) {
	ids, pieces, err := l.pieces(ctx, a.id)
	if err != nil {
		return false, err
	}
	stale := 0
	fresh := pieces
	if saysMore(a.name, pieces) {
		again, err := l.again(ctx, a, open, max(l.Limits().Pieces, 2*len(pieces)))
		unreadable := (*parsers.Error)(nil)
		switch {
		case ctx.Err() != nil:
			return false, ctx.Err()
		case err == nil:
			fresh = again
		case errors.As(err, &unreadable): // adding it again would not help
		case a.stale == leftSoft:
			return false, nil
		default:
			stale = leftSoft
		}
	}
	tx, err := l.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()
	err = one(tx.ExecContext(ctx, `UPDATE knowledge_source SET stale = ? WHERE id = ? AND sum = ? AND stale = ?`, stale, a.id, a.sum, a.stale))
	if errors.Is(err, ErrGone) {
		return false, nil // the person was faster
	} else if err != nil {
		return false, err
	}
	if slices.Equal(fresh, pieces) { // their vectors stay
		err = reindex(ctx, tx, a.name, ids, pieces)
	} else if _, err = tx.ExecContext(ctx, `DELETE FROM knowledge_piece WHERE source_id = ?`, a.id); err == nil {
		err = fill(ctx, tx, a.id, a.name, fresh)
	}
	if err != nil {
		return false, err
	}
	return true, tx.Commit()
}

// again reads the original once more. most is the number of pieces it may have: it was let in before, perhaps under other limits.
func (l *Library) again(ctx context.Context, a aged, open func(string, int64) ([]byte, error), most int) ([]piece, error) {
	file, err := open(a.path, a.size)
	if err != nil {
		return nil, err
	}
	if sum := sha256.Sum256(file); hex.EncodeToString(sum[:]) != a.sum {
		return nil, ErrGone
	}
	return l.read(ctx, a.name, file, Limits{File: a.size, Pieces: most})
}

// saysMore says whether the original may tell more than was kept. Word files lost the levels of their headings, or all of them when Word spoke another
// language, others only what stands above, and tables the names of their columns behind the first piece. Of a long CSV file or web page only the beginning
// was read.
func saysMore(name string, pieces []piece) bool {
	switch format, _ := parsers.ReadableFormat(name); format {
	case parsers.DOCX, parsers.HTML:
		return true
	case parsers.MD, parsers.TXT:
		return slices.ContainsFunc(pieces, func(p piece) bool { return strings.HasPrefix(p.text, "##") })
	case parsers.XLSX, parsers.CSVTable:
		return len(pieces) > 1
	default:
		return false
	}
}

func (l *Library) pieces(ctx context.Context, source string) (ids []int64, out []piece, err error) {
	rows, err := l.db.QueryContext(ctx, `SELECT id, place, text FROM knowledge_piece WHERE source_id = ? ORDER BY seq`, source)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var p piece
		if err := rows.Scan(&id, &p.place, &p.text); err != nil {
			return nil, nil, err
		}
		ids, out = append(ids, id), append(out, p)
	}
	return ids, out, rows.Err()
}

// reindex makes the words anew of pieces that are kept in another way now.
func reindex(ctx context.Context, tx *sql.Tx, name string, ids []int64, pieces []piece) error {
	for i, p := range pieces {
		if indexed(name, p) == parsers.Fold(name+"\n"+p.place+"\n"+p.text)+"\n" { // no such signs in it
			continue
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM knowledge_words WHERE rowid = ?`, ids[i]); err != nil {
			return err
		}
		if err := index(ctx, tx, ids[i], name, p); err != nil {
			return err
		}
	}
	return nil
}
