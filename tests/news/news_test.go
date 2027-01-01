package news_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"localai/internal/llm"
	"localai/internal/netgate"
	"localai/internal/news"
	"localai/internal/parsers"
	"localai/internal/storage"
	"localai/internal/web"
)

func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "worker" { // the test program plays the app that reads pages
		if parsers.RunWorker(os.Stdin, os.Stdout) != nil {
			os.Exit(1)
		}
		return
	}
	os.Exit(m.Run())
}

// internet answers with what was put into it. Nothing goes online.
type internet struct {
	mu     sync.Mutex
	pages  map[string]netgate.Page
	errs   map[string]error
	opened []string
	off    bool
	wait   chan struct{} // when set, pages come after it was closed
}

func (n *internet) Offline() bool { return n.off }
func (n *internet) Search(context.Context, string, string, map[string]string, []byte) (netgate.Reply, error) {
	return netgate.Reply{}, netgate.ErrRefused
}
func (n *internet) ReadPage(ctx context.Context, a netgate.Address) (netgate.Page, error) {
	if n.wait != nil {
		select {
		case <-n.wait:
		case <-ctx.Done():
			return netgate.Page{}, ctx.Err()
		}
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	n.opened = append(n.opened, a.URL)
	if err := n.errs[a.URL]; err != nil {
		return netgate.Page{}, err
	}
	if p, ok := n.pages[a.URL]; ok {
		return p, nil
	}
	return netgate.Page{Status: 404}, nil
}

func page(kind, body string) netgate.Page {
	return netgate.Page{Status: 200, Type: kind, Body: []byte(body)}
}
func to(address string) netgate.Page { return netgate.Page{Status: 302, To: address} }

type article struct{ title, url, at, about string }

func feed(list ...article) netgate.Page {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0"?><rss version="2.0"><channel><title>Báo</title>`)
	for _, a := range list {
		fmt.Fprintf(&b, `<item><title>%s</title><link>%s</link><description>%s</description><pubDate>%s</pubDate></item>`, a.title, a.url, a.about, a.at)
	}
	return page("application/xml", b.String()+`</channel></rss>`)
}

type desk struct {
	*news.Desk
	net  *internet
	web  *web.Web
	now  time.Time
	keep int
	t    *testing.T
	db   *sql.DB
}

func (d *desk) count(table string) (n int) {
	d.t.Helper()
	if err := d.db.QueryRow(`SELECT count(*) FROM ` + table).Scan(&n); err != nil {
		d.t.Fatal(err)
	}
	return n
}

var noon = time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)

func open(t *testing.T, model llm.Source) *desk { return openWith(t, model, nil) }

func openWith(t *testing.T, model llm.Source, picture func(context.Context, netgate.Address) ([]byte, error)) *desk {
	t.Helper()
	s, err := storage.Open(t.Context(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	worker, err := parsers.NewWorker("")
	if err != nil {
		t.Fatal(err)
	}
	d := &desk{net: &internet{pages: map[string]netgate.Page{}, errs: map[string]error{}}, now: noon, keep: 14, t: t, db: s.DB}
	d.web = web.New(s.DB, d.net, func() string { return "auto" }, "test")
	d.Desk = news.New(s.DB, d.web, worker, news.Options{
		KeepDays: func() int { return d.keep }, Now: func() time.Time { return d.now },
		Zone: func() *time.Location { return time.FixedZone("", 9*3600) }, Model: model, Picture: picture, PictureTime: time.Second,
	})
	return d
}

func ago(d time.Duration) string { return noon.Add(-d).Format(time.RFC1123Z) }

func (d *desk) follow(address string, also ...string) int64 {
	d.t.Helper()
	id, err := d.Follow(d.t.Context(), address, false, also)
	if err != nil {
		d.t.Fatal(address, err)
	}
	return id
}

func (d *desk) update() {
	d.t.Helper()
	if err := d.Update(d.t.Context()); err != nil {
		d.t.Fatal(err)
	}
}

func (d *desk) view(f news.Filter) news.View {
	d.t.Helper()
	v, err := d.View(d.t.Context(), f, 500)
	if err != nil {
		d.t.Fatal(err)
	}
	return v
}

func (d *desk) topic(name, words string) int64 {
	d.t.Helper()
	id, err := d.SaveTopic(d.t.Context(), 0, name, words)
	if err != nil {
		d.t.Fatal(name, err)
	}
	return id
}

// titles are those of the items; one that was not seen has a star.
func titles(v news.View) string {
	var out []string
	for _, i := range v.Items {
		if !i.Seen {
			i.Title = "*" + i.Title
		}
		out = append(out, i.Title)
	}
	return strings.Join(out, ", ")
}

func want(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTheFourPapers(t *testing.T) {
	d := open(t, nil)
	at := map[string]string{ // the ways these papers write 2026-12-31 08:20 in Vietnam
		"https://vnexpress.net/rss/tin-moi-nhat.rss": "Thu, 31 Dec 2026 08:20:00 +0700",
		"https://thanhnien.vn/rss/home.rss":          "Thu, 31 Dec 26 08:20:00 +0700",
		"https://tuoitre.vn/home.rss":                "12/31/2026 8:20:00\u202fAM",
		"https://vietnamnet.vn/home.rss":             "Thu, 31 Dec 2026 08:20:00",
	}
	papers := slices.DeleteFunc(news.Papers(), func(p news.Paper) bool { return p.Tech })
	if len(papers) != 4 {
		t.Fatal(papers)
	}
	for _, p := range papers {
		host := p.Host
		for address, when := range at {
			if strings.HasPrefix(address, "https://"+host+"/") {
				d.net.pages[address] = feed(article{"Bài của " + p.Name, "https://" + host + "/a", when, "x"}, article{"Bài con", "https://con." + host + "/b", when, "x"})
			}
		}
		d.follow(host)
	}
	v := d.view(news.Filter{})
	if len(v.Items) != 8 || len(d.net.opened) != 4 {
		t.Fatal(titles(v), d.net.opened)
	}
	for _, i := range v.Items {
		if !i.At.Equal(time.Date(2026, 12, 31, 1, 20, 0, 0, time.UTC)) || i.Guessed || !i.Seen || !i.Readable {
			t.Errorf("%+v", i)
		}
	}
	if v.Sites[0].Name != papers[0].Name || !v.Sites[0].Subdomains {
		t.Errorf("%+v", v.Sites[0])
	}
}

func TestTimes(t *testing.T) {
	d := open(t, nil)
	for written, hour := range map[string]int{
		"2026-12-31T09:00:00+07:00": 2, "Thu, 31 Dec 2026 02:00:00 GMT": 2, "Thu, 31 Dec 2026 09:00:00 GMT+7": 2, "Thu, 31 Dec 2026 09:00:00 UTC+07:00": 2, "31 Dec 2026 02:00:00 +0000": 2, "2026-12-31T02:00:00.123Z": 2,
		"2026-12-31 11:00:00": 2, "31/12/2026 11:00": 2, "Thu, 31 Dec 2026 11:00:00 ICT": 2, // no zone, or one that nobody can look up: that of the app
		"hôm qua": 12, "": 12, "Fri, 01 Jan 2027 09:00:00 +0700": 12, // not to be read, or not yet: when it was seen
	} {
		d.net.pages["https://a.vn/rss"] = feed(article{"Tin", "https://a.vn/1", written, ""})
		id := d.follow("https://a.vn/rss")
		i := d.view(news.Filter{}).Items[0]
		if i.At.UTC().Hour() != hour || i.At.UTC().Day() != 31 || i.Guessed != (hour == 12) {
			t.Errorf("%q became %v %v", written, i.At.UTC(), i.Guessed)
		}
		if err := d.Unfollow(t.Context(), id); err != nil {
			t.Fatal(err)
		}
	}
}

func TestOnlyWhatComesLaterIsNew(t *testing.T) {
	d := open(t, nil)
	const rss = "https://a.vn/rss"
	old := []article{{"Cũ", "https://a.vn/1", ago(time.Hour), ""}, {"Rất cũ", "https://a.vn/0", ago(15 * 24 * time.Hour), ""}, {"Không giờ", "https://a.vn/2", "", ""}}
	d.net.pages[rss] = feed(old...)
	d.follow(rss)
	want(t, titles(d.view(news.Filter{})), "Không giờ, Cũ")
	d.now = noon.Add(time.Hour)
	d.net.pages[rss] = feed(append([]article{{"Mới", "https://a.vn/3", ago(time.Minute), ""}}, old...)...)
	d.update()
	v := d.view(news.Filter{})
	want(t, titles(v), "Không giờ, *Mới, Cũ")
	if v.Unseen != 1 || v.Sites[0].Unseen != 1 || v.UpdatedAt == nil || !v.UpdatedAt.Equal(d.now) {
		t.Errorf("%+v", v)
	}
	// What was kept long enough goes, and does not come back although the website still lists it.
	d.now = noon.Add(20 * 24 * time.Hour)
	d.update()
	want(t, titles(d.view(news.Filter{})), "")
	d.update()
	want(t, titles(d.view(news.Filter{})), "")
}

func TestTopics(t *testing.T) {
	d := open(t, nil)
	d.net.pages["https://a.vn/rss"] = feed(
		article{"Giảm thuế từ tháng 1", "https://a.vn/1", ago(1 * time.Minute), ""},
		article{"Giá thuê nhà", "https://a.vn/2", ago(2 * time.Minute), ""},
		article{"Hóa đơn điện tử", "https://a.vn/3", ago(3 * time.Minute), ""},
		article{"Ngân hàng", "https://a.vn/4", ago(4 * time.Minute), "Hạ LÃI SUẤT, tiền gửi"},
		article{"Lãi của suất ăn", "https://a.vn/5", ago(5 * time.Minute), "Ai được lợi?"},
		article{"Luật về AI", "https://a.vn/6", ago(6 * time.Minute), ""},
	)
	d.follow("https://a.vn/rss")
	for words, found := range map[string]string{
		"thuế": "Giảm thuế từ tháng 1", "thue": "Giảm thuế từ tháng 1, Giá thuê nhà", "Hoá đơn": "Hóa đơn điện tử", "hoa don": "Hóa đơn điện tử",
		"lãi suất": "Ngân hàng", "nhà , THUẾ,": "Giảm thuế từ tháng 1, Giá thuê nhà", "thuế từ 1": "", "AI": "Luật về AI", "ai": "Lãi của suất ăn, Luật về AI", "uế": "",
		"": "Luật về AI", // the name counts
	} {
		id := d.topic("luật", words)
		want(t, titles(d.view(news.Filter{Topic: id})), found)
		if err := d.DropTopic(t.Context(), id); err != nil {
			t.Fatal(err)
		}
	}
	id := d.topic("Nhà đất", "thuê nhà")
	if _, err := d.SaveTopic(t.Context(), id, "Thuế má", "thuế"); err != nil {
		t.Fatal(err)
	}
	d.net.pages["https://a.vn/rss"] = feed(article{"Thuế mới", "https://a.vn/7", ago(0), ""})
	d.update()
	v := d.view(news.Filter{Topic: id})
	want(t, titles(v), "*Thuế mới, Giảm thuế từ tháng 1")
	if v.Topics[0].Name != "Thuế má" || v.Topics[0].Unseen != 1 || !slices.Equal(v.Items[0].Topics, []string{"Thuế má"}) {
		t.Errorf("%+v", v)
	}
	if _, err := d.SaveTopic(t.Context(), 0, " ?! ", ""); !errors.Is(err, news.ErrTopic) {
		t.Error(err)
	}
}

func TestSeenAndOnceOnly(t *testing.T) {
	d := open(t, nil)
	d.net.pages["https://a.vn/rss"], d.net.pages["https://b.vn/rss"] = feed(), feed()
	a, b := d.follow("https://a.vn/rss"), d.follow("https://b.vn/rss")
	one := article{"Chung", "https://a.vn/1?utm_source=rss", ago(time.Minute), ""}
	d.net.pages["https://a.vn/rss"] = feed(one, article{"Riêng", "https://a.vn/2", ago(2 * time.Minute), ""})
	one.url = "http://a.vn/1/"
	d.net.pages["https://b.vn/rss"] = feed(one)
	d.update()
	v := d.view(news.Filter{})
	want(t, titles(v), "*Chung, *Riêng")
	if len(v.Items[0].Sites) != 2 || v.Unseen != 2 {
		t.Errorf("%+v", v.Items[0])
	}
	want(t, titles(d.view(news.Filter{Site: b})), "*Chung")
	if err := d.Seen(t.Context(), v.Items[0].ID); err != nil {
		t.Fatal(err)
	}
	want(t, titles(d.view(news.Filter{})), "Chung, *Riêng")
	if at, err := d.Address(t.Context(), v.Items[0].ID); err != nil || !strings.HasPrefix(at, "https://a.vn/1") {
		t.Error(at, err)
	}
	if _, err := d.Address(t.Context(), 999); !errors.Is(err, news.ErrGone) {
		t.Error(err)
	}
	if err := d.Unfollow(t.Context(), a); err != nil {
		t.Fatal(err)
	}
	want(t, titles(d.view(news.Filter{})), "Chung")
	if err := d.SeenAll(t.Context(), news.Filter{}); err != nil || d.view(news.Filter{}).Unseen != 0 {
		t.Error(err)
	}
}

func front(titles ...string) netgate.Page {
	var b strings.Builder
	b.WriteString(`<html><head><title>Trang</title></head><body><nav><a href="/gioi-thieu">Giới thiệu</a></nav>`)
	for _, t := range titles {
		fmt.Fprintf(&b, `<a href="/%s"><img></a><a href="/%[1]s">%s, một bài báo có tên đủ dài</a><a href="https://khac.vn/%[1]s">%[2]s, một bài của trang web khác</a>`, strings.ToLower(t), t)
	}
	return page("text/html", b.String()+`</body></html>`)
}

func TestAWebsiteWithoutAFeed(t *testing.T) {
	d := open(t, nil)
	const at = "https://c.vn/"
	d.net.pages[at] = front("A", "B", "C", "D")
	if _, err := d.Follow(t.Context(), at, false, nil); !errors.Is(err, news.ErrNoSource) {
		t.Fatal(err)
	}
	d.net.pages[at] = front("A", "B", "C", "D", "E")
	d.follow(at)
	v := d.view(news.Filter{})
	if len(v.Items) != 0 || !v.Sites[0].ByLinks {
		t.Fatalf("%+v", v)
	}
	d.now = noon.Add(time.Hour)
	d.net.pages[at] = front("F", "A", "B", "C", "D")
	d.update()
	v = d.view(news.Filter{})
	want(t, titles(v), "*F, một bài báo có tên đủ dài")
	if !v.Items[0].Guessed || !v.Items[0].At.Equal(d.now) {
		t.Errorf("%+v", v.Items[0])
	}
	// E left the page and comes back: it is not new.
	d.net.pages[at] = front("E", "F", "A", "B", "C")
	d.update()
	want(t, titles(d.view(news.Filter{})), "*F, một bài báo có tên đủ dài")
	// The website was built anew, all its addresses are others: none of them is news.
	rebuilt := front("A1", "B1", "C1", "D1", "E1")
	rebuilt.Body = []byte(strings.ReplaceAll(string(rebuilt.Body), "/gioi-thieu", "/about"))
	d.net.pages[at] = rebuilt
	d.update()
	want(t, titles(d.view(news.Filter{})), "*F, một bài báo có tên đủ dài")
}

func TestAPageThatNamesItsFeed(t *testing.T) {
	d := open(t, nil)
	d.net.pages["https://a.vn/"] = page("text/html", `<link rel="alternate" type="application/rss+xml" href="/hong"><link rel="alternate" type="application/rss+xml" href="/tin">`)
	d.net.pages["https://a.vn/hong"] = page("text/html", "<p>x")
	d.net.pages["https://a.vn/tin"] = page("text/html", string(feed(article{"Tin", "https://a.vn/1", ago(0), ""}).Body)) // sent with the wrong type
	d.follow("a.vn")
	want(t, titles(d.view(news.Filter{})), "Tin")
	if _, err := d.Follow(t.Context(), "https://a.vn", false, nil); !errors.Is(err, news.ErrFollowed) {
		t.Error(err)
	}
}

func TestAnotherWebsiteIsAskedAbout(t *testing.T) {
	d := open(t, nil)
	d.net.pages["https://a.vn/"] = page("text/html", `<link rel="alternate" type="application/rss+xml" href="https://feeds.vn/a">`)
	d.net.pages["https://feeds.vn/a"] = feed(article{"Tin", "https://a.vn/1", ago(time.Hour), ""})
	_, err := d.Follow(t.Context(), "a.vn", false, nil)
	var other *web.Redirect
	if !errors.As(err, &other) || other.To.Host != "feeds.vn" || slices.Contains(d.net.opened, "https://feeds.vn/a") {
		t.Fatal(err, d.net.opened)
	}
	id := d.follow("a.vn", "feeds.vn")

	// Later it moves: the website stops and waits for an answer.
	d.net.pages["https://feeds.vn/a"] = to("https://moi.vn/a")
	d.net.pages["https://moi.vn/a"] = feed(article{"Tin sau", "https://a.vn/2", ago(0), ""})
	d.update()
	s := d.view(news.Filter{}).Sites[0]
	if s.Error != "moved" || s.Moved != "moi.vn" || slices.Contains(d.net.opened, "https://moi.vn/a") {
		t.Fatalf("%+v", s)
	}
	want(t, titles(d.view(news.Filter{})), "Tin")
	before := len(d.net.opened)
	d.update()
	if len(d.net.opened) != before {
		t.Error("a website that moved was asked again")
	}
	if err := d.Allow(t.Context(), id, "khac.vn"); !errors.Is(err, news.ErrGone) {
		t.Error("a website was allowed that nobody asked about", err)
	}
	if err := d.Allow(t.Context(), id, "moi.vn"); err != nil {
		t.Fatal(err)
	}
	d.update()
	v := d.view(news.Filter{})
	want(t, titles(v), "*Tin sau, Tin")
	if v.Sites[0].Error != "" {
		t.Errorf("%+v", v.Sites[0])
	}
}

func TestBlockedWebsitesNeverOpen(t *testing.T) {
	d := open(t, nil)
	d.net.pages["https://a.vn/rss"] = feed(article{"Tin", "https://a.vn/1", ago(0), ""})
	d.net.pages["https://b.vn/rss"] = to("https://xau.vn/rss")
	d.follow("https://a.vn/rss")
	for _, host := range []string{"a.vn", "xau.vn"} {
		if err := d.web.Block(t.Context(), host, false); err != nil {
			t.Fatal(err)
		}
	}
	d.net.opened = nil
	d.update()
	v := d.view(news.Filter{})
	want(t, titles(v), "Tin")
	if len(d.net.opened) != 0 || v.Sites[0].Error != "blocked" || v.Items[0].Readable {
		t.Errorf("%v %+v", d.net.opened, v.Sites[0])
	}
	for _, address := range []string{"https://a.vn/khac", "https://b.vn/rss"} {
		if _, err := d.Follow(t.Context(), address, false, []string{"xau.vn"}); !errors.Is(err, news.ErrBlocked) {
			t.Error(address, err)
		}
	}
	if slices.Contains(d.net.opened, "https://xau.vn/rss") {
		t.Error("a blocked website was opened")
	}
}

func TestTroubleStaysWithItsWebsite(t *testing.T) {
	d := open(t, nil)
	for _, h := range []string{"a", "b", "c", "e"} {
		d.net.pages["https://"+h+".vn/rss"] = feed(article{"Tin " + h, "https://" + h + ".vn/1", ago(time.Hour), ""})
		d.follow("https://" + h + ".vn/rss")
	}
	d.net.errs["https://a.vn/rss"] = netgate.ErrTimeout
	d.net.pages["https://b.vn/rss"] = page("text/html", "<p>bảo trì")
	d.net.pages["https://c.vn/rss"] = netgate.Page{Status: 403}
	d.net.pages["https://e.vn/rss"] = feed(article{"Mới", "https://e.vn/2", ago(time.Minute), ""})
	d.update()
	v := d.view(news.Filter{})
	want(t, titles(v), "*Mới, Tin a, Tin b, Tin c, Tin e")
	var codes []string
	for _, s := range v.Sites {
		codes = append(codes, s.Error)
	}
	want(t, strings.Join(codes, ","), "timeout,changed,refused,")

	// Without a network no website is to blame.
	d.net.errs["https://e.vn/rss"] = netgate.ErrNoNetwork
	if err := d.Update(t.Context()); !errors.Is(err, netgate.ErrNoNetwork) || d.view(news.Filter{}).Sites[3].Error != "" {
		t.Error(err)
	}
	d.net.off, d.net.opened = true, nil
	if err := d.Update(t.Context()); !errors.Is(err, netgate.ErrOffline) || len(d.net.opened) != 0 {
		t.Error(err)
	}
	want(t, titles(d.view(news.Filter{})), "*Mới, Tin a, Tin b, Tin c, Tin e")
}

func TestOneUpdateAtATimeWhichCanBeStopped(t *testing.T) {
	d := open(t, nil)
	d.net.pages["https://a.vn/rss"] = feed(article{"Tin", "https://a.vn/1", ago(0), ""})
	d.follow("https://a.vn/rss")
	d.net.wait = make(chan struct{})
	ctx, stop := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- d.Update(ctx) }()
	for !d.Working() {
		time.Sleep(time.Millisecond)
	}
	if err := d.Update(t.Context()); !errors.Is(err, news.ErrBusy) {
		t.Error(err)
	}
	stop()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Error(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the update did not end")
	}
	if s := d.view(news.Filter{}).Sites[0]; s.Error != "" {
		t.Errorf("%+v", s)
	}
}

func TestWhenUpdatesAreDue(t *testing.T) {
	d := open(t, nil)
	due := func(want bool) {
		t.Helper()
		if got, err := d.Due(t.Context(), 3*time.Hour); err != nil || got != want {
			t.Error(got, err)
		}
	}
	due(false)
	d.net.pages["https://a.vn/rss"] = feed()
	d.follow("https://a.vn/rss")
	due(false)
	d.now = noon.Add(9 * time.Hour)
	due(true)
	d.net.errs["https://a.vn/rss"] = netgate.ErrTimeout
	d.update() // it failed, and is not asked again and again
	due(false)
}

func TestLimits(t *testing.T) {
	d := open(t, nil)
	var many []article
	for i := range 400 {
		many = append(many, article{fmt.Sprintf("Tin %03d", i), fmt.Sprintf("https://a.vn/%d", i), ago(time.Duration(400-i) * time.Minute), ""})
	}
	d.net.pages["https://a.vn/rss"] = feed(many...)
	d.follow("https://a.vn/rss")
	v := d.view(news.Filter{})
	if len(v.Items) != 300 || v.Items[0].Title != "Tin 399" {
		t.Error(len(v.Items))
	}
	if v, err := d.View(t.Context(), news.Filter{}, 50); err != nil || len(v.Items) != 50 || !v.More {
		t.Error(len(v.Items), err)
	}
	for i := range 29 {
		d.net.pages[fmt.Sprintf("https://a.vn/rss%d", i)] = feed()
		d.follow(fmt.Sprintf("https://a.vn/rss%d", i))
	}
	d.net.pages["https://a.vn/nua"] = feed()
	if _, err := d.Follow(t.Context(), "https://a.vn/nua", false, nil); !errors.Is(err, news.ErrTooMany) {
		t.Error(err)
	}
	for i := range 30 {
		d.topic(fmt.Sprint("Chủ đề ", i), "")
	}
	if _, err := d.SaveTopic(t.Context(), 0, "Nữa", ""); !errors.Is(err, news.ErrTooMany) {
		t.Error(err)
	}
	if _, err := d.Follow(t.Context(), "com.vn", true, nil); !errors.Is(err, web.ErrTooWide) {
		t.Error(err)
	}
}
