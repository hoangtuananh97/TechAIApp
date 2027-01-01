// Changed for TechAIApp. Original: Emree - Local AI, see NOTICE.

// Package news follows websites for a person: it gets their new articles, finds those about the topics of the person and summarizes one when it is
// asked to. Topics never leave the computer. A website is only opened when the person follows it.
package news

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"localai/internal/llm"
	"localai/internal/netgate"
	"localai/internal/parsers"
	"localai/internal/web"
)

const (
	mostSites  = 30
	mostTopics = 30
)

var (
	ErrBusy     = errors.New("the news are being updated already")
	ErrBlocked  = errors.New("the person blocked this website")
	ErrFollowed = errors.New("this address is followed already")
	ErrTooMany  = errors.New("there are as many as there can be")
	ErrNoSource = errors.New("this page has no feed and too few links to articles")
	ErrChanged  = errors.New("the website does not list its articles the way it did")
	ErrGone     = errors.New("there is no such article, website or topic")
	ErrTopic    = errors.New("a topic needs a name with letters")
)

// Options are the things that differ between the app and a test.
type Options struct {
	KeepDays func() int
	Now      func() time.Time
	Zone     func() *time.Location // of the person
	Model    llm.Source
	Picture  func(context.Context, netgate.Address) ([]byte, error) // gets a picture
	// PictureTime is how long a picture may take; 0 stands for 15 seconds.
	PictureTime time.Duration
}

// Desk is safe for use from several goroutines.
type Desk struct {
	db      *sql.DB
	web     *web.Web
	worker  *parsers.Worker
	o       Options
	one     sync.Mutex // held by the update
	working atomic.Bool
	writing sync.Mutex // held by the summary

	pictures chan struct{}
}

// New returns the news. Pages come through the gate of w.
func New(db *sql.DB, w *web.Web, worker *parsers.Worker, o Options) *Desk {
	return &Desk{db: db, web: w, worker: worker, o: o, pictures: make(chan struct{}, picturesAtOnce)}
}

// Site is a website or a page of it that the person follows.
type Site struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Address    string `json:"address"`
	Host       string `json:"host"`
	Subdomains bool   `json:"subdomains"`
	Tech       bool   `json:"tech"`     // one of the known websites about technology
	ByLinks    bool   `json:"by_links"` // it has no feed: what is new is seen from its links
	Unseen     int    `json:"unseen"`
	// Error says why the last look did not work: a code of Reason, or empty.
	Error string `json:"error"`
	// Moved is the host the website leads to now. It stands still until the person allows that one.
	Moved string `json:"moved"`
	// Reason says the same as Error in words for the person. Who shows it fills it in.
	Reason string `json:"reason_vi"`

	source string
	also   []string
}

// Topic is what the person wants to read about. Words are phrases with commas between them.
type Topic struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Words  string `json:"words"`
	Unseen int    `json:"unseen"`
}

// Item is an article. Everything in it that comes from the website is text to show, nothing else.
type Item struct {
	ID       int64     `json:"id"`
	Title    string    `json:"title"`
	About    string    `json:"about"`
	Host     string    `json:"host"`
	At       time.Time `json:"at"`
	Guessed  bool      `json:"guessed"` // At is when the app saw it, not when it was published
	Seen     bool      `json:"seen"`
	Readable bool      `json:"readable"` // the app may open it for a summary
	Picture  bool      `json:"picture"`  // there is one to ask for
	Kept     bool      `json:"kept"`     // it is on this computer already
	Sites    []string  `json:"sites"`
	Topics   []string  `json:"topics"`
	Summary  *Summary  `json:"summary"`
	Grade    Grade     `json:"grade"`
	Also     []Also    `json:"also"` // the same thing on other websites; only when the most important ones come first

	slight   bool // the model called it a guide, a look back or an advertisement
	reviewed bool // the model was asked about it
}

// Summary holds the points of an article. Cut: the article was longer than what the model could read.
type Summary struct {
	Points []string `json:"points"`
	Cut    bool     `json:"cut"`
}

// Filter chooses articles: of one website, of those about technology, about one topic, or all.
type Filter struct {
	Site  int64 `json:"site"`
	Topic int64 `json:"topic"`
	Tech  bool  `json:"tech"`
}

// View is all that the page shows.
type View struct {
	Sites  []Site  `json:"sites"`
	Topics []Topic `json:"topics"`
	Items  []Item  `json:"items"`
	More   bool    `json:"more"`   // there are older ones
	Unseen int     `json:"unseen"` // of all websites
	// UpdatedAt is the last time any website answered.
	UpdatedAt *time.Time `json:"updated_at"`
}

// reasons are the troubles of a website that are kept with it.
var reasons = map[string]error{
	"no_site": netgate.ErrNoSite, "no_answer": netgate.ErrNoAnswer, "timeout": netgate.ErrTimeout, "too_large": netgate.ErrTooLarge,
	"refused": web.ErrRefused, "blocked": ErrBlocked, "changed": ErrChanged,
}

// Reason turns the code of a trouble back into its error, or nil.
func Reason(code string) error { return reasons[code] }

func codeOf(err error) string {
	for code, known := range reasons {
		if errors.Is(err, known) {
			return code
		}
	}
	return "changed"
}

// Paper is a newspaper the app knows. Its front page does not always name its feed.
type Paper struct {
	Name string `json:"name"`
	Host string `json:"host"`
	Tech bool   `json:"tech"` // about technology and science, in English
	feed string

	security bool // it writes about nothing else
}

var papers = []Paper{
	{Name: "VnExpress", Host: "vnexpress.net", feed: "https://vnexpress.net/rss/tin-moi-nhat.rss"},
	{Name: "Tuổi Trẻ", Host: "tuoitre.vn", feed: "https://tuoitre.vn/home.rss"},
	{Name: "Thanh Niên", Host: "thanhnien.vn", feed: "https://thanhnien.vn/rss/home.rss"},
	{Name: "VietNamNet", Host: "vietnamnet.vn", feed: "https://vietnamnet.vn/home.rss"},
	{Name: "The Hacker News", Host: "thehackernews.com", Tech: true, feed: "https://feeds.feedburner.com/TheHackersNews", security: true},
	{Name: "TechCrunch", Host: "techcrunch.com", Tech: true, feed: "https://techcrunch.com/feed/"},
	{Name: "The Verge", Host: "theverge.com", Tech: true, feed: "https://www.theverge.com/rss/index.xml"},
	{Name: "Tom's Hardware", Host: "tomshardware.com", Tech: true, feed: "https://www.tomshardware.com/feeds.xml"},
	{Name: "9to5Mac", Host: "9to5mac.com", Tech: true, feed: "https://9to5mac.com/feed/"},
	{Name: "Electrek", Host: "electrek.co", Tech: true, feed: "https://electrek.co/feed/"},
	{Name: "Space.com", Host: "space.com", Tech: true, feed: "https://www.space.com/feeds.xml"},
	{Name: "ScienceDaily", Host: "sciencedaily.com", Tech: true, feed: "https://www.sciencedaily.com/rss/all.xml"},
	{Name: "Eurogamer", Host: "eurogamer.net", Tech: true, feed: "https://www.eurogamer.net/feed"},
}

// Papers returns the newspapers the app knows.
func Papers() []Paper { return append([]Paper{}, papers...) }

func paperOf(host string) (Paper, bool) {
	for _, p := range papers {
		if web.SameSite(host, p.Host) {
			return p, true
		}
	}
	return Paper{}, false
}

// vietnam is the zone of the Vietnamese papers, which leave it out sometimes.
var vietnam = time.FixedZone("", 7*3600)

func (d *Desk) zoneOf(host string) *time.Location {
	if p, ok := paperOf(host); ok && !p.Tech {
		return vietnam
	}
	return d.o.Zone()
}

// oldest is the moment from which articles are kept.
func (d *Desk) oldest() time.Time { return d.o.Now().AddDate(0, 0, -d.o.KeepDays()) }

// Clean deletes articles that were kept long enough.
func (d *Desk) Clean(ctx context.Context) error {
	_, err := d.db.ExecContext(ctx, `DELETE FROM news_item WHERE at < ?`, d.oldest().UnixMilli())
	return err
}
