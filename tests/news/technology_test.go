package news_test

import (
	"errors"
	"testing"
	"time"

	"localai/internal/news"
	"localai/internal/web"
)

func TestTechnologyIsAGroupOfItsOwn(t *testing.T) {
	d := open(t, nil)
	d.net.pages["https://vnexpress.net/rss/tin-moi-nhat.rss"] = feed(article{"Giá xăng", "https://vnexpress.net/1", ago(time.Hour), ""})
	d.net.pages["https://techcrunch.com/feed/"] = feed(article{"AI startup", "https://techcrunch.com/1", ago(0), ""})
	d.net.pages["https://electrek.co/feed/"] = feed(article{"New car", "https://electrek.co/1", ago(2 * time.Hour), ""})
	if d.view(news.Filter{Tech: true}).Items == nil || len(d.view(news.Filter{Tech: true}).Items) != 0 {
		t.Error("nothing is followed yet")
	}
	d.follow("vnexpress.net")
	want(t, titles(d.view(news.Filter{Tech: true})), "")
	d.follow("techcrunch.com")
	d.follow("www.electrek.co") // typed by hand, it is the same website
	v := d.view(news.Filter{Tech: true})
	want(t, titles(v), "AI startup, New car")
	if s := v.Sites; s[0].Tech || !s[1].Tech || !s[2].Tech || s[1].Name != "TechCrunch" || s[2].Name != "Electrek" {
		t.Errorf("%+v", s)
	}
	// Only the articles of the group are marked.
	d.net.pages["https://vnexpress.net/rss/tin-moi-nhat.rss"] = feed(article{"Giá vàng", "https://vnexpress.net/2", ago(0), ""})
	d.net.pages["https://techcrunch.com/feed/"] = feed(article{"New chip", "https://techcrunch.com/2", ago(0), ""})
	d.update()
	if err := d.SeenAll(t.Context(), news.Filter{Tech: true}); err != nil {
		t.Fatal(err)
	}
	if v := d.view(news.Filter{}); v.Unseen != 1 || v.Sites[0].Unseen != 1 {
		t.Errorf("%+v", v.Sites)
	}
}

// Only Vietnamese papers leave out the zone of Vietnam. The zone of these tests is that of Japan.
func TestTechnologyWebsitesAreNotInVietnam(t *testing.T) {
	d := open(t, nil)
	d.net.pages["https://techcrunch.com/feed/"] = feed(article{"A", "https://techcrunch.com/1", "Thu, 31 Dec 2026 08:20:00", ""})
	d.follow("techcrunch.com")
	if at := d.view(news.Filter{}).Items[0].At; !at.Equal(time.Date(2026, 12, 30, 23, 20, 0, 0, time.UTC)) {
		t.Error(at.UTC())
	}
}

// The feed of The Hacker News stands with another service, which the person is asked about like for every other website.
func TestAFeedOfAnotherServiceIsAskedAbout(t *testing.T) {
	d := open(t, nil)
	d.net.pages["https://feeds.feedburner.com/TheHackersNews"] = feed(article{"Flaw", "https://thehackernews.com/1", ago(0), ""})
	_, err := d.Follow(t.Context(), "thehackernews.com", false, nil)
	var other *web.Redirect
	if !errors.As(err, &other) || other.To.Host != "feeds.feedburner.com" || len(d.net.opened) != 0 {
		t.Fatal(err, d.net.opened)
	}
	d.follow("thehackernews.com", other.To.Host)
	if i := d.view(news.Filter{Tech: true}).Items; len(i) != 1 || !i[0].Readable {
		t.Errorf("%+v", i)
	}
}
