package news

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"localai/internal/netgate"
	"localai/internal/parsers"
	"localai/internal/web"
)

const (
	longTitle = 25   // letters; the text of a link that leads to an article
	fewLinks  = 5    // a page with fewer of those lists no articles
	pageLinks = 5000 // the usual limit is for models. Here a link that was left out would be new the next time
	parseTime = 20 * time.Second
)

// entry is an article as a website lists it, or only a link when it has no title.
type entry struct {
	netgate.Address
	title, about string
	picture      string    // its address, or empty
	at           time.Time // zero when it is not known
}

// Follow begins to follow a website and gets what it lists now, which counts as seen. also are other hosts the person allowed for it. A
// *web.Redirect names one that has to be allowed first.
func (d *Desk) Follow(ctx context.Context, address string, subdomains bool, also []string) (int64, error) {
	a, err := netgate.ParseAddress(address)
	if err != nil {
		return 0, err
	}
	paper, isPaper := paperOf(a.Host)
	if subdomains && web.TooWide(a.Host) {
		return 0, web.ErrTooWide
	}
	s := Site{Address: a.URL, Host: a.Host, Subdomains: subdomains || isPaper, source: a.URL}
	for _, name := range also {
		host, err := netgate.Host(name)
		if err != nil {
			return 0, err
		}
		s.also = append(s.also, host)
	}
	if err := d.free(ctx, a); err != nil {
		return 0, err
	}
	var list []entry
	if u, err := url.Parse(a.URL); err == nil && isPaper && u.Path == "/" && u.RawQuery == "" {
		s.source = paper.feed
		list, err = d.look(ctx, &s)
		if err != nil {
			return 0, err
		}
	} else if list, err = d.discover(ctx, &s, a); err != nil {
		return 0, err
	}
	hosts, err := json.Marshal(append([]string{}, s.also...))
	if err != nil {
		return 0, err
	}
	err = d.change(ctx, func(tx *sql.Tx) error {
		now := d.o.Now().UnixMilli()
		res, err := tx.ExecContext(ctx, `INSERT INTO news_site (address, key, host, subdomains, also_json, source, by_links, tried_at, looked_at, added_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (key) DO NOTHING`, s.Address, a.Key, s.Host, s.Subdomains, string(hosts), s.source, s.ByLinks, now, now, now)
		if err := one(res, err); err != nil {
			if errors.Is(err, ErrGone) { // followed by a second click in the meantime
				return ErrFollowed
			}
			return err
		}
		if s.ID, err = res.LastInsertId(); err != nil {
			return err
		}
		return d.save(ctx, tx, s, list, true)
	})
	return s.ID, err
}

// free says whether an address can still be followed.
func (d *Desk) free(ctx context.Context, a netgate.Address) error {
	var all, same int
	if err := d.db.QueryRowContext(ctx, `SELECT count(*), coalesce(sum(key = ?), 0) FROM news_site`, a.Key).Scan(&all, &same); err != nil {
		return err
	}
	switch {
	case same > 0:
		return ErrFollowed
	case all >= mostSites:
		return ErrTooMany
	}
	return nil
}

// discover finds out how an address lists its articles: it is a feed, it names one, or it has links to them.
func (d *Desk) discover(ctx context.Context, s *Site, a netgate.Address) ([]entry, error) {
	got, a, err := d.fetch(ctx, *s, a)
	if err != nil {
		return nil, err
	}
	s.source = a.URL
	if isFeed(got) {
		return d.readFeed(ctx, *s, got, a)
	}
	if got.Type != "text/html" {
		return nil, ErrNoSource
	}
	page, err := d.readPage(ctx, got, a)
	if err != nil {
		return nil, err
	}
	for _, f := range page.Feeds {
		to, err := netgate.ParseAddress(f)
		if err != nil {
			continue
		}
		if err := d.mayOpen(ctx, *s, to); err != nil {
			return nil, err
		}
		other := *s
		other.source = to.URL
		if list, err := d.look(ctx, &other); err == nil && len(list) > 0 {
			*s = other
			return list, nil
		} else if to := new(web.Redirect); errors.As(err, &to) || errors.Is(err, ErrBlocked) || ctx.Err() != nil {
			return nil, err
		}
	}
	s.ByLinks = true
	return links(*s, page, a)
}

// look gets what a website lists now, the way that is known for it.
func (d *Desk) look(ctx context.Context, s *Site) ([]entry, error) {
	a, err := netgate.ParseAddress(s.source)
	if err != nil {
		return nil, err
	}
	got, a, err := d.fetch(ctx, *s, a)
	if err != nil {
		return nil, err
	}
	if !s.ByLinks {
		if !isFeed(got) {
			return nil, ErrChanged
		}
		return d.readFeed(ctx, *s, got, a)
	}
	if got.Type != "text/html" {
		return nil, ErrChanged
	}
	page, err := d.readPage(ctx, got, a)
	if err != nil {
		return nil, err
	}
	list, err := links(*s, page, a)
	if errors.Is(err, ErrNoSource) {
		err = ErrChanged
	}
	return list, err
}

// fetch opens an address for a website, and nothing that was not allowed for it.
func (d *Desk) fetch(ctx context.Context, s Site, a netgate.Address) (netgate.Page, netgate.Address, error) {
	if err := d.mayOpen(ctx, s, a); err != nil {
		return netgate.Page{}, a, err
	}
	got, a, err := d.web.Fetch(ctx, a, func(host string) bool { return d.mayOpen(ctx, s, netgate.Address{Host: host}) == nil })
	if other := new(web.Redirect); errors.As(err, &other) {
		err = d.mayOpen(ctx, s, other.To)
	}
	return got, a, err
}

// mayOpen gives ErrBlocked for a website the person blocked and *web.Redirect for one that has to be asked about.
func (d *Desk) mayOpen(ctx context.Context, s Site, a netgate.Address) error {
	verdict, err := d.web.Judge(ctx, a.Host)
	switch {
	case err != nil:
		return err
	case verdict == web.Blocked:
		return ErrBlocked
	case !s.covers(a.Host):
		return &web.Redirect{To: a}
	}
	return nil
}

func (s Site) covers(host string) bool {
	return web.Site{Host: s.Host, Subdomains: s.Subdomains}.Covers(host) || slices.ContainsFunc(s.also, func(h string) bool { return web.SameSite(h, host) })
}

// isFeed looks at the beginning: many websites name the wrong type for their feed.
func isFeed(p netgate.Page) bool {
	head := bytes.ToLower(p.Body[:min(len(p.Body), 2048)])
	for _, tag := range []string{"<rss", "<feed", "<rdf:rdf"} {
		if bytes.Contains(head, []byte(tag)) {
			return p.Type != "application/pdf"
		}
	}
	return false
}

func (d *Desk) reader() *parsers.Worker {
	w := *d.worker
	w.Limits.Links, w.Limits.Time = pageLinks, parseTime
	return &w
}

// apart turns the errors of reading into those of a website.
func apart(ctx context.Context, err error) error {
	if err != nil && ctx.Err() == nil {
		return ErrChanged
	}
	return err
}

func (d *Desk) readFeed(ctx context.Context, s Site, p netgate.Page, a netgate.Address) ([]entry, error) {
	f, err := d.reader().Feed(ctx, p.Body, a.URL)
	if err != nil {
		return nil, apart(ctx, err)
	}
	out, zone := []entry{}, d.zoneOf(s.Host)
	for _, i := range f.Items {
		to, err := articleAt(i.URL)
		if err != nil {
			continue
		}
		at, _ := when(i.At, zone)
		picture, err := netgate.ParseAddress(i.Picture)
		if err != nil { // none, or one that is never opened
			picture.URL = ""
		}
		out = append(out, entry{to, i.Title, i.About, picture.URL, at})
	}
	return out, nil
}

func (d *Desk) readPage(ctx context.Context, p netgate.Page, a netgate.Address) (parsers.WebPage, error) {
	page, err := d.reader().WebPage(ctx, p.Body, a.URL)
	return page, apart(ctx, err)
}

// links gives the links of a page that stay on its website. Those with a text as long as a headline have a title.
func links(s Site, page parsers.WebPage, from netgate.Address) ([]entry, error) {
	var out []entry
	place := map[string]int{from.Key: -1}
	articles := 0
	for _, l := range page.Links {
		to, err := articleAt(l.URL)
		if err != nil || !(web.Site{Host: s.Host, Subdomains: s.Subdomains}).Covers(to.Host) {
			continue
		}
		at, known := place[to.Key]
		if !known {
			at = len(out)
			place[to.Key] = at
			out = append(out, entry{Address: to})
		}
		if at >= 0 && out[at].title == "" && utf8.RuneCountInString(l.Text) >= longTitle {
			out[at].title = l.Text
			articles++
		}
	}
	if articles < fewLinks {
		return nil, ErrNoSource
	}
	return out, nil
}

// articleAt reads the address of an article without the words that only tell its website where a reader came from.
func articleAt(text string) (netgate.Address, error) {
	a, err := netgate.ParseAddress(text)
	if err != nil || !strings.Contains(a.URL, "utm_") {
		return a, err
	}
	u, err := url.Parse(a.URL)
	if err != nil {
		return a, err
	}
	u.RawQuery = strings.Join(slices.DeleteFunc(strings.Split(u.RawQuery, "&"), func(p string) bool { return strings.HasPrefix(p, "utm_") }), "&")
	return netgate.ParseAddress(u.String())
}

// Unfollow forgets a website and its articles, except those that another one lists too.
func (d *Desk) Unfollow(ctx context.Context, site int64) error {
	return d.change(ctx, func(tx *sql.Tx) error {
		if err := one(tx.ExecContext(ctx, `DELETE FROM news_site WHERE id = ?`, site)); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM news_item WHERE id NOT IN (SELECT item FROM news_item_site)`)
		return err
	})
}

// Allow lets a website that moved go on at the host it leads to now.
func (d *Desk) Allow(ctx context.Context, site int64, host string) error {
	return one(d.db.ExecContext(ctx, `UPDATE news_site SET also_json = json_insert(also_json, '$[#]', moved), moved = '', error = '' WHERE id = ? AND moved = ? AND moved <> ''`, site, host))
}
