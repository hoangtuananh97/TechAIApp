package news

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"strings"
	"time"

	"localai/internal/web"
)

// nameOf is what a person calls a website. Titles of pages and feeds are often long, or say "RSS".
func nameOf(s Site) string {
	u, err := url.Parse(s.Address)
	if err != nil {
		return s.Host
	}
	rest := strings.Trim(u.Path, "/")
	if p, ok := paperOf(s.Host); ok && rest == "" {
		return p.Name
	}
	name := strings.TrimPrefix(s.Host, "www.")
	if rest != "" {
		name += "/" + rest
	}
	return name
}

// chosen is the condition for the articles of a filter that are not too old. It has three places for arguments, see places.
const chosen = `i.at >= ?1 AND (?2 = '' OR EXISTS (SELECT 1 FROM news_item_site l WHERE l.item = i.id AND l.site IN (SELECT value FROM json_each(?2))))
	AND (?3 = 0 OR EXISTS (SELECT 1 FROM news_item_topic l WHERE l.item = i.id AND l.topic = ?3))`

// places fills the places of chosen. The websites are a list, and an empty text when any will do.
func (d *Desk) places(f Filter, sites []Site) []any {
	from := ""
	if f.Site != 0 || f.Tech {
		ids := []int64{}
		for _, s := range sites {
			if s.ID == f.Site || f.Tech && s.Tech {
				ids = append(ids, s.ID)
			}
		}
		b, _ := json.Marshal(ids) // numbers always can
		from = string(b)
	}
	return []any{d.oldest().UnixMilli(), from, f.Topic}
}

// View returns the newest articles of a filter, at most this many, with all websites and topics.
func (d *Desk) View(ctx context.Context, f Filter, most int) (View, error) {
	v := View{Items: []Item{}}
	var err error
	if v.Sites, err = d.sites(ctx); err != nil {
		return v, err
	}
	if v.Topics, err = d.topics(ctx, d.db); err != nil {
		return v, err
	}
	old := d.oldest().UnixMilli()
	var looked sql.NullInt64
	if err := d.db.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM news_item WHERE NOT seen AND at >= ?), (SELECT max(looked_at) FROM news_site)`, old).Scan(&v.Unseen, &looked); err != nil {
		return v, err
	}
	if looked.Int64 > 0 {
		at := time.UnixMilli(looked.Int64)
		v.UpdatedAt = &at
	}
	allowed, blocked, err := d.web.Sites(ctx)
	if err != nil {
		return v, err
	}
	rows, err := d.db.QueryContext(ctx, `SELECT i.id, i.title, i.about, i.host, i.at, i.guessed, i.seen, i.picture <> '', EXISTS (SELECT 1 FROM news_picture p WHERE p.item = i.id), i.summary_json, i.review_json,
		(SELECT json_group_array(l.site) FROM news_item_site l WHERE l.item = i.id), (SELECT json_group_array(l.topic) FROM news_item_topic l WHERE l.item = i.id)
		FROM news_item i WHERE `+chosen+` ORDER BY i.at DESC, i.id LIMIT ?4`, append(d.places(f, v.Sites), most+1)...)
	if err != nil {
		return v, err
	}
	defer rows.Close()
	for rows.Next() {
		var i Item
		var at int64
		var summary, review, sites, topics string
		if err := rows.Scan(&i.ID, &i.Title, &i.About, &i.Host, &at, &i.Guessed, &i.Seen, &i.Picture, &i.Kept, &summary, &review, &sites, &topics); err != nil {
			return v, err
		}
		i.At, i.Grade, i.Also = time.UnixMilli(at), gradeOf(i.Host, i.Title, i.About), []Also{}
		i.review(review)
		if summary != "" && json.Unmarshal([]byte(summary), &i.Summary) != nil {
			i.Summary = nil
		}
		i.Sites = named(sites, v.Sites, func(s Site) (int64, string) { return s.ID, s.Name })
		i.Topics = named(topics, v.Topics, func(t Topic) (int64, string) { return t.ID, t.Name })
		i.Readable = readable(v.Sites, web.JudgeBy(allowed, blocked, i.Host), i.Host)
		v.Items = append(v.Items, i)
	}
	if v.More = len(v.Items) > most; v.More {
		v.Items = v.Items[:most]
	}
	return v, rows.Err()
}

// readable says whether the app may open an article: its website is followed or allowed, and not blocked.
func readable(sites []Site, verdict web.Verdict, host string) bool {
	return verdict == web.Allowed || verdict != web.Blocked && slices.ContainsFunc(sites, func(s Site) bool { return s.covers(host) })
}

// named puts names in the place of a list of numbers, in the order of all.
func named[T any](list string, all []T, of func(T) (int64, string)) []string {
	var ids []int64
	_ = json.Unmarshal([]byte(list), &ids) // made by the database
	out := []string{}
	for _, one := range all {
		if id, name := of(one); slices.Contains(ids, id) {
			out = append(out, name)
		}
	}
	return out
}

// Address returns where an article stands. The page never names an address itself.
func (d *Desk) Address(ctx context.Context, item int64) (string, error) {
	var out string
	err := d.db.QueryRowContext(ctx, `SELECT url FROM news_item WHERE id = ?`, item).Scan(&out)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrGone
	}
	return out, err
}

// Seen marks an article as seen.
func (d *Desk) Seen(ctx context.Context, item int64) error {
	return one(d.db.ExecContext(ctx, `UPDATE news_item SET seen = 1 WHERE id = ?`, item))
}

// SeenAll marks all articles of a filter as seen.
func (d *Desk) SeenAll(ctx context.Context, f Filter) error {
	sites, err := d.sites(ctx)
	if err != nil {
		return err
	}
	_, err = d.db.ExecContext(ctx, `UPDATE news_item AS i SET seen = 1 WHERE `+chosen, d.places(f, sites)...)
	return err
}
