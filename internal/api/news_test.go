package api

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"localai/internal/clock"
	"localai/internal/llm"
	"localai/internal/llm/llmtest"
	"localai/internal/netgate"
	"localai/internal/news"
)

// papers is an internet with one feed on every website. Nothing goes online.
type papers struct {
	mu     sync.Mutex
	opened []string
	to     map[string]string // where a host leads to
	wait   bool              // no page comes until the reader gives up
}

func (p *papers) Offline() bool { return false }
func (p *papers) Search(context.Context, string, string, map[string]string, []byte) (netgate.Reply, error) {
	return netgate.Reply{}, netgate.ErrRefused
}
func (p *papers) ReadPage(ctx context.Context, a netgate.Address) (netgate.Page, error) {
	p.mu.Lock()
	p.opened = append(p.opened, a.Host)
	wait, to := p.wait, p.to[a.Host]
	p.mu.Unlock()
	if wait {
		<-ctx.Done()
		return netgate.Page{}, ctx.Err()
	}
	if to != "" {
		return netgate.Page{Status: http.StatusFound, To: to}, nil
	}
	body := fmt.Sprintf(`<rss><channel><item><title>Tin %d</title><link>https://%s/%[1]d</link></item></channel></rss>`, len(p.opened), a.Host)
	return netgate.Page{Status: 200, Type: "application/xml", Body: []byte(body)}, nil
}

func (p *papers) times() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.opened)
}

func withNews(t *testing.T) (*Core, *NewsService, *desktop, *papers, *time.Time) {
	t.Helper()
	d := &desktop{quit: make(chan struct{})}
	c := New(filepath.Join(t.TempDir(), "LocalAI"))
	c.System = d
	c.Models = &llmtest.Model{Size: 4000}
	c.Open(t.Context())
	t.Cleanup(c.Close)
	if err := c.problem(); err != nil {
		t.Fatal(err)
	}
	worker, err := c.newWorker()
	if err != nil {
		t.Fatal(err)
	}
	net, now := &papers{to: map[string]string{}}, clock.Now()
	c.news = news.New(c.store.DB, c.web.Behind(net), worker, news.Options{
		KeepDays: func() int { return 14 }, Now: func() time.Time { return now }, Zone: func() *time.Location { return time.UTC }, Model: c.first(),
	})
	return c, NewNewsService(c), d, net, &now
}

func TestNewsOnlyGoOnlineWhenThePersonWantsIt(t *testing.T) {
	c, s, _, net, now := withNews(t)
	if r := s.Follow(t.Context(), "https://a.vn/rss", false, nil); !r.OK || r.Data.Site == 0 {
		t.Fatalf("%+v", r)
	}
	*now = now.Add(48 * time.Hour)
	c.dueNews()
	if n := net.times(); n != 1 {
		t.Fatalf("%d requests although updates are not automatic", n)
	}
	if err := c.settings.Set(t.Context(), "news.auto_update", []byte("true")); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		c.dueNews() // after a long sleep there is one update, not one for each time that was missed
	}
	if n := net.times(); n != 2 {
		t.Errorf("%d requests", n)
	}
	v := s.View(t.Context(), news.Filter{}, news.Day, 50)
	if !v.OK || v.Data.Unseen != 0 && v.Data.Unseen != 1 || v.Data.Working || v.Data.UpdatedAt == nil {
		t.Errorf("%+v", v)
	}
	// The real gate keeps offline mode and writes down what the news asked for.
	if err := c.settings.Set(t.Context(), "network.offline_mode", []byte("true")); err != nil {
		t.Fatal(err)
	}
	if err := c.openNews(); err != nil {
		t.Fatal(err)
	}
	if r := s.Update(t.Context()); r.OK || r.Error.Code != "offline" {
		t.Errorf("%+v", r)
	}
	if r := s.Follow(t.Context(), "b.vn", false, nil); r.OK || r.Error.Code != "offline" {
		t.Errorf("%+v", r)
	}
	if l := NewPrivacyService(c).GetNetLedger(t.Context()); len(l.Data) != 1 || l.Data[0].Purpose != netgate.News || l.Data[0].Status != "offline" {
		t.Errorf("%+v", l.Data)
	}
}

func TestArticlesOpenByTheirNumber(t *testing.T) {
	_, s, d, net, _ := withNews(t)
	net.to["a.vn"] = "https://b.vn/rss"
	if r := s.Follow(t.Context(), "https://a.vn/rss", false, nil); !r.OK || r.Data.Ask != "b.vn" || slices.Contains(net.opened, "b.vn") {
		t.Fatalf("%+v %v", r, net.opened)
	}
	if r := s.Follow(t.Context(), "https://a.vn/rss", false, []string{"b.vn"}); !r.OK || r.Data.Site == 0 {
		t.Fatalf("%+v", r)
	}
	if r := s.SaveTopic(t.Context(), 0, "Tin", ""); !r.OK {
		t.Fatalf("%+v", r)
	}
	item := s.View(t.Context(), news.Filter{}, news.Day, 50).Data.Items[0]
	if r := s.Open(t.Context(), item.ID); !r.OK || !strings.HasPrefix(d.opened, "https://b.vn/") {
		t.Errorf("%+v %s", r, d.opened)
	}
	d.opened = ""
	if r := s.Open(t.Context(), 999); r.OK || r.Error.Code != "news_gone" || d.opened != "" {
		t.Errorf("%+v", r)
	}
	net.to["b.vn"] = "https://c.vn/rss"
	if r := s.Update(t.Context()); !r.OK {
		t.Fatalf("%+v", r)
	}
	site := s.View(t.Context(), news.Filter{}, news.Day, 50).Data.Sites[0]
	if site.Moved != "c.vn" || !strings.Contains(site.Reason, "c.vn") {
		t.Errorf("%+v", site)
	}
	if r := s.AllowMoved(t.Context(), site.ID, "c.vn"); !r.OK {
		t.Errorf("%+v", r)
	}
	if !slices.Contains(d.events, "news.changed") || !slices.Contains(d.events, "news.state") {
		t.Error(d.events)
	}
}

func TestTheModelLooksAtTheNews(t *testing.T) {
	c, s, d, _, _ := withNews(t)
	if r := s.Follow(t.Context(), "https://a.vn/rss", false, nil); !r.OK {
		t.Fatalf("%+v", r)
	}
	c.Models.(*llmtest.Model).Reply = func(llm.Request) (string, error) {
		return `{"kind":"guide","words":"tin 1","level":"unclear"}`, nil
	}
	d.events = nil
	if r := s.Review(t.Context(), news.Filter{}, news.Day); !r.OK || r.Data != (news.Reviewed{Read: 1, Changed: 1}) {
		t.Errorf("%+v", r)
	}
	if got := strings.Join(d.events, " "); got != "news.review news.review news.changed" {
		t.Error(got)
	}
	ctx, stop := context.WithCancel(t.Context())
	stop()
	d.events = nil
	if r := s.Review(ctx, news.Filter{}, news.Day); r.OK || r.Error.Code != "stopped" || !slices.Contains(d.events, "news.changed") {
		t.Errorf("%+v", r)
	}
}

func TestDeletingAllDataDoesNotWaitForTheNews(t *testing.T) {
	c, s, _, net, _ := withNews(t)
	if r := s.Follow(t.Context(), "https://a.vn/rss", false, nil); !r.OK {
		t.Fatalf("%+v", r)
	}
	net.mu.Lock()
	net.wait = true
	net.mu.Unlock()
	done := make(chan Result[bool], 1)
	go func() { done <- s.Update(context.Background()) }()
	for net.times() < 2 {
		time.Sleep(time.Millisecond)
	}
	start := time.Now()
	if r := NewPrivacyService(c).DeleteAllData(); !r.OK {
		t.Errorf("%+v", r)
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Error("it took", took)
	}
	if r := <-done; r.OK || r.Error.Code != "stopped" {
		t.Errorf("%+v", r)
	}
}

func TestPicturesCanBeSwitchedOff(t *testing.T) {
	c, s, _, net, now := withNews(t)
	asked := 0
	worker, err := c.newWorker()
	if err != nil {
		t.Fatal(err)
	}
	c.news = news.New(c.store.DB, c.web.Behind(net), worker, news.Options{
		KeepDays: func() int { return 14 }, Now: func() time.Time { return *now }, Zone: func() *time.Location { return time.UTC },
		Picture: func(context.Context, netgate.Address) ([]byte, error) {
			asked++
			var b bytes.Buffer
			err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 4, 4)))
			return b.Bytes(), err
		},
	})
	if r := s.Follow(t.Context(), "https://a.vn/rss", false, nil); !r.OK {
		t.Fatalf("%+v", r)
	}
	if _, err := c.store.DB.Exec(`UPDATE news_item SET picture = 'https://anh.vn/1.png'`); err != nil {
		t.Fatal(err)
	}
	item := s.View(t.Context(), news.Filter{}, news.Day, 50).Data.Items[0]
	set := func(on string) {
		if err := c.settings.Set(t.Context(), "news.pictures", []byte(on)); err != nil {
			t.Fatal(err)
		}
	}
	set("false")
	if r := s.Picture(t.Context(), item.ID); !r.OK || r.Data != "" || asked != 0 {
		t.Errorf("%+v %d", r, asked)
	}
	set("true")
	if r := s.Picture(t.Context(), item.ID); !r.OK || !strings.HasPrefix(r.Data, "data:image/jpeg;base64,") || asked != 1 {
		t.Errorf("%+v %d", r, asked)
	}
}
