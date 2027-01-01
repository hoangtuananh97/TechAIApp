package news

import (
	"cmp"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"errors"
	"slices"
	"sync"
	"time"

	"localai/internal/netgate"
	"localai/internal/web"
)

const (
	atOnce   = 4 // websites
	mostNews = 300
)

// Working says whether an update runs.
func (d *Desk) Working() bool { return d.working.Load() }

// Due says whether a website was not looked at for this long. One that stands still until the person decides does not count.
func (d *Desk) Due(ctx context.Context, every time.Duration) (bool, error) {
	var n int
	err := d.db.QueryRowContext(ctx, `SELECT count(*) FROM news_site WHERE moved = '' AND tried_at <= ?`, d.o.Now().Add(-every).UnixMilli()).Scan(&n)
	return n > 0, err
}

// Update looks at every website. The trouble of one is kept with it and keeps nobody else from being read. An error means that nothing could be read
// for a reason that has nothing to do with the websites: no network, offline mode, or it was stopped.
func (d *Desk) Update(ctx context.Context) error {
	if !d.one.TryLock() {
		return ErrBusy
	}
	defer d.one.Unlock()
	d.working.Store(true)
	defer d.working.Store(false)
	if err := d.Clean(ctx); err != nil {
		return err
	}
	if d.web.Offline() {
		return netgate.ErrOffline
	}
	sites, err := d.sites(ctx)
	if err != nil {
		return err
	}
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	places := make(chan struct{}, atOnce)
	var all sync.WaitGroup
	for _, s := range sites {
		if s.Moved != "" {
			continue
		}
		places <- struct{}{}
		all.Go(func() {
			defer func() { <-places }()
			if err := d.refresh(ctx, s); err != nil {
				stop(err)
			}
		})
	}
	all.Wait()
	return context.Cause(ctx)
}

func (d *Desk) refresh(ctx context.Context, s Site) error {
	if ctx.Err() != nil {
		return nil
	}
	list, err := d.look(ctx, &s)
	if ctx.Err() != nil {
		return nil
	}
	now := d.o.Now().UnixMilli()
	other := new(web.Redirect)
	switch {
	case errors.Is(err, netgate.ErrOffline), errors.Is(err, netgate.ErrNoNetwork):
		return err
	case errors.As(err, &other):
		_, err = d.db.ExecContext(ctx, `UPDATE news_site SET error = 'moved', moved = ?, tried_at = ? WHERE id = ?`, other.To.Host, now, s.ID)
		return err
	case err != nil:
		_, err = d.db.ExecContext(ctx, `UPDATE news_site SET error = ?, tried_at = ? WHERE id = ?`, codeOf(err), now, s.ID)
		return err
	}
	err = d.change(ctx, func(tx *sql.Tx) error {
		if err := one(tx.ExecContext(ctx, `UPDATE news_site SET error = '', tried_at = ?, looked_at = ? WHERE id = ?`, now, now, s.ID)); err != nil {
			return err
		}
		return d.save(ctx, tx, s, list, false)
	})
	if errors.Is(err, ErrGone) { // not followed any more
		return nil
	}
	return err
}

// save keeps the articles of a list that this website did not list before. On the first look all of them count as seen.
func (d *Desk) save(ctx context.Context, tx *sql.Tx, s Site, list []entry, first bool) error {
	known, err := numbers(ctx, tx, `SELECT hash FROM news_known WHERE site = ?`, s.ID)
	if err != nil {
		return err
	}
	now, met := d.o.Now(), false
	fresh := slices.DeleteFunc(slices.Clone(list), func(e entry) bool {
		met = met || e.title != "" && known[hashOf(e)] // a menu stays when a website is built anew
		return known[hashOf(e)] || e.title == ""
	})
	for _, e := range list {
		if h := hashOf(e); !known[h] {
			known[h] = true
			if _, err := tx.ExecContext(ctx, `INSERT INTO news_known (site, hash) VALUES (?, ?)`, s.ID, h); err != nil {
				return err
			}
		}
	}
	// Without a time only what was there before tells old from new. A page on which nothing is known was built anew, and is like a first look.
	if s.ByLinks && (first || !met) {
		return nil
	}
	topics, err := d.topics(ctx, tx)
	if err != nil {
		return err
	}
	guessed := make(map[string]bool, len(fresh))
	for i, e := range fresh {
		if e.at.IsZero() || e.at.After(now) {
			fresh[i].at, guessed[e.Key] = now, true
		}
	}
	slices.SortStableFunc(fresh, func(a, b entry) int { return cmp.Compare(b.at.UnixMilli(), a.at.UnixMilli()) })
	for _, e := range fresh[:min(len(fresh), mostNews)] {
		if e.at.Before(d.oldest()) {
			break
		}
		seen := first || guessed[e.Key] && !met
		var id int64
		err := tx.QueryRowContext(ctx, `INSERT INTO news_item (url, key, host, title, about, picture, at, guessed, seen) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (key) DO UPDATE SET key = excluded.key RETURNING id`, e.URL, e.Key, e.Host, e.title, e.about, e.picture, e.at.UnixMilli(), guessed[e.Key], seen).Scan(&id)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO news_item_site (item, site) VALUES (?, ?)`, id, s.ID); err != nil {
			return err
		}
		for _, t := range topics {
			if isAbout(phrases(t.Name, t.Words), e.title, e.about) {
				if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO news_item_topic (topic, item) VALUES (?, ?)`, t.ID, id); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func hashOf(e entry) int64 {
	sum := sha256.Sum256([]byte(e.Key))
	return int64(binary.BigEndian.Uint64(sum[:8])) //nolint:gosec // any number will do
}

func numbers(ctx context.Context, tx *sql.Tx, query string, args ...any) (map[int64]bool, error) {
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]bool{}
	for rows.Next() {
		var n int64
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		out[n] = true
	}
	return out, rows.Err()
}

// asker is the database or one change of it.
type asker interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func (d *Desk) sites(ctx context.Context) ([]Site, error) {
	rows, err := d.db.QueryContext(ctx, `SELECT s.id, s.address, s.host, s.subdomains, s.also_json, s.source, s.by_links, s.error, s.moved,
		(SELECT count(*) FROM news_item_site l JOIN news_item i ON i.id = l.item WHERE l.site = s.id AND NOT i.seen AND i.at >= ?) FROM news_site s ORDER BY s.added_at, s.id`, d.oldest().UnixMilli())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Site{}
	for rows.Next() {
		var s Site
		var also string
		if err := rows.Scan(&s.ID, &s.Address, &s.Host, &s.Subdomains, &also, &s.source, &s.ByLinks, &s.Error, &s.Moved, &s.Unseen); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(also), &s.also); err != nil {
			return nil, err
		}
		s.Name = nameOf(s)
		paper, _ := paperOf(s.Host)
		s.Tech = paper.Tech
		out = append(out, s)
	}
	return out, rows.Err()
}

func (d *Desk) topics(ctx context.Context, db asker) ([]Topic, error) {
	rows, err := db.QueryContext(ctx, `SELECT t.id, t.name, t.words,
		(SELECT count(*) FROM news_item_topic l JOIN news_item i ON i.id = l.item WHERE l.topic = t.id AND NOT i.seen AND i.at >= ?) FROM news_topic t ORDER BY t.id`, d.oldest().UnixMilli())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Topic{}
	for rows.Next() {
		var t Topic
		if err := rows.Scan(&t.ID, &t.Name, &t.Words, &t.Unseen); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
