package knowledge

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"path"
	"slices"
	"strings"
)

const (
	mostEach = 30 // hits of each way to find
	rankBase = 60 // the usual value for joining lists by rank
)

// find joins what fits by its words with what fits by its meaning. A piece that both ways put high comes first. Codes, names and sums are found by
// their words, and other words for the same thing by their meaning. When the second way fails, the first one does alone.
func (l *Library) find(ctx context.Context, set, text string) ([]Hit, error) {
	words, err := l.Search(ctx, set, text, mostEach)
	if err != nil {
		return nil, err
	}
	var near []Hit
	if l.Near != nil {
		if ids := l.Near(ctx, set, text, mostEach); len(ids) > 0 {
			if near, err = l.hits(ctx, set, ids); err != nil {
				return nil, err
			}
		}
	}
	out := joined(words, near)
	return out[:min(len(out), mostHits)], ctx.Err()
}

func joined(lists ...[]Hit) []Hit {
	score := map[int64]float64{}
	out := []Hit{}
	for _, list := range lists {
		for rank, h := range list {
			if _, known := score[h.Piece]; !known {
				out = append(out, h)
			}
			score[h.Piece] += 1 / float64(rankBase+rank+1)
		}
	}
	slices.SortStableFunc(out, func(a, b Hit) int { return cmp.Compare(score[b.Piece], score[a.Piece]) })
	return out
}

func list(ids []int64) string {
	b, _ := json.Marshal(ids)
	return string(b)
}

// hits looks up the pieces of some vectors in their order. What has left the set meanwhile is left out.
func (l *Library) hits(ctx context.Context, set string, vectors []int64) ([]Hit, error) {
	rows, err := l.db.QueryContext(ctx, `SELECT p.id, s.id, s.name, p.place, p.text
		FROM json_each(?) j JOIN knowledge_vector v ON v.id = j.value JOIN knowledge_piece p ON p.id = v.piece_id JOIN knowledge_source s ON s.id = p.source_id
		WHERE s.set_id = ? ORDER BY j.key`, list(vectors), set)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Hit
	for rows.Next() {
		var h Hit
		if err := rows.Scan(&h.Piece, &h.Source, &h.Name, &h.Place, &h.Text); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// unread is a piece without a vector.
type unread struct {
	id     int64
	source string
	about  string // the document and the place, which the piece itself may not say
	text   string
}

// unprepared returns the next pieces that need a vector, as long as there is room for more.
func (l *Library) unprepared(ctx context.Context, most int) ([]unread, error) {
	rows, err := l.db.QueryContext(ctx, `SELECT p.id, p.source_id, s.name, p.place, p.text FROM knowledge_piece p JOIN knowledge_source s ON s.id = p.source_id
		WHERE NOT EXISTS (SELECT 1 FROM knowledge_vector WHERE piece_id = p.id)
		ORDER BY p.id LIMIT max(0, min(?, ? - (SELECT count(*) FROM knowledge_vector)))`, most, l.Limits().Vectors)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []unread
	for rows.Next() {
		var u unread
		var name, place string
		if err := rows.Scan(&u.id, &u.source, &name, &place, &u.text); err != nil {
			return nil, err
		}
		u.about = strings.TrimSuffix(name, path.Ext(name)) + "\n"
		if place != "" {
			u.about += place + "\n"
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// only forgets the vectors of every other model: they cannot be compared with those of this one.
func (l *Library) only(ctx context.Context, model string) error {
	_, err := l.db.ExecContext(ctx, `DELETE FROM knowledge_vector WHERE model <> ?`, model)
	return err
}

// save keeps the vectors of some pieces. A piece whose document was taken out meanwhile gets none, also when another one has its number now.
func (l *Library) save(ctx context.Context, model string, pieces []unread, vectors [][]byte) error {
	tx, err := l.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for i, p := range pieces {
		if _, err := tx.ExecContext(ctx, `INSERT INTO knowledge_vector (piece_id, model, vector) SELECT id, ?, ? FROM knowledge_piece WHERE id = ? AND source_id = ?
			ON CONFLICT DO NOTHING`, model, vectors[i], p.id, p.source); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// prepared returns the vectors of a set that a model can compare a question with.
func (l *Library) prepared(ctx context.Context, set, model string) (ids []int64, err error) {
	var all string
	err = l.db.QueryRowContext(ctx, `SELECT json_group_array(id) FROM (SELECT v.id FROM knowledge_source s JOIN knowledge_piece p ON p.source_id = s.id JOIN knowledge_vector v ON v.piece_id = p.id
		WHERE s.set_id = ? AND v.model = ? AND length(v.vector) > 0 ORDER BY v.id)`, set, model).Scan(&all)
	if err == nil {
		err = json.Unmarshal([]byte(all), &ids)
	}
	return ids, err
}

// packed returns the vectors for ids that rise, one after the other. All of them have to be there.
func (l *Library) packed(ctx context.Context, ids []int64) ([]byte, error) {
	rows, err := l.db.QueryContext(ctx, `SELECT v.vector FROM json_each(?) j JOIN knowledge_vector v ON v.id = j.value ORDER BY j.key`, list(ids))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []byte
	n := 0
	for ; rows.Next(); n++ {
		var b sql.RawBytes
		if err := rows.Scan(&b); err != nil {
			return nil, err
		}
		out = append(out, b...)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if n != len(ids) {
		return nil, ErrGone
	}
	return out, nil
}

// Prepared says how much of a set can be found by its meaning.
type Prepared struct {
	Set    string `json:"set"`
	Pieces int    `json:"pieces"`
	Ready  int    `json:"ready"` // also those that the model could not read, because nothing more will come of them
}

// Prepared returns this for every set that has text, and how many vectors there are in all.
func (l *Library) Prepared(ctx context.Context, model string) (sets []Prepared, vectors int, err error) {
	rows, err := l.db.QueryContext(ctx, `SELECT s.set_id, count(*), count(v.id) FROM knowledge_source s JOIN knowledge_piece p ON p.source_id = s.id
		LEFT JOIN knowledge_vector v ON v.piece_id = p.id AND v.model = ? GROUP BY s.set_id ORDER BY s.set_id`, model)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	sets = []Prepared{}
	for rows.Next() {
		var p Prepared
		if err := rows.Scan(&p.Set, &p.Pieces, &p.Ready); err != nil {
			return nil, 0, err
		}
		sets, vectors = append(sets, p), vectors+p.Ready
	}
	return sets, vectors, rows.Err()
}
