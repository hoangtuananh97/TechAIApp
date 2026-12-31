package news_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"sync"
	"testing"
	"time"

	"localai/internal/netgate"
	"localai/internal/news"
)

func withPicture(url string) netgate.Page {
	return feed(article{"Tin có ảnh", "https://bao.vn/1", ago(time.Hour), `<![CDATA[<img src="` + url + `">Chữ]]>`}, article{"Tin không ảnh", "https://bao.vn/2", ago(2 * time.Hour), "Chữ"})
}

// gallery gives the same picture for every address and counts how often it is asked.
type gallery struct {
	mu     sync.Mutex
	opened []string
	body   []byte
	err    error
}

func (g *gallery) read(_ context.Context, a netgate.Address) ([]byte, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.opened = append(g.opened, a.URL)
	return g.body, g.err
}

func withGallery(t *testing.T) (*desk, *gallery) {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 1200, 600))); err != nil {
		t.Fatal(err)
	}
	g := &gallery{body: b.Bytes()}
	d := openWith(t, nil, g.read)
	d.net.pages["https://bao.vn/rss"] = withPicture("https://anh.khac.vn/1.jpg?s=a")
	d.follow("bao.vn/rss")
	return d, g
}

func TestAPictureIsFetchedOnceAndSmall(t *testing.T) {
	d, g := withGallery(t)
	items := d.view(news.Filter{}).Items
	if len(items) != 2 || !items[0].Picture || items[1].Picture || len(g.opened) != 0 {
		t.Fatalf("%+v %v", items, g.opened) // nothing is fetched before it is looked at
	}
	for range 2 {
		b, err := d.Picture(t.Context(), items[0].ID)
		size, kind, bad := image.DecodeConfig(bytes.NewReader(b))
		if err != nil || bad != nil || kind != "jpeg" || size.Width != 400 || size.Height != 200 {
			t.Fatalf("%v %v %s %+v", err, bad, kind, size)
		}
	}
	if len(g.opened) != 1 || g.opened[0] != "https://anh.khac.vn/1.jpg?s=a" {
		t.Error(g.opened)
	}
	for _, id := range []int64{items[1].ID, 999} {
		if _, err := d.Picture(t.Context(), id); !errors.Is(err, news.ErrGone) {
			t.Error(id, err)
		}
	}
	d.now = d.now.AddDate(0, 0, 30)
	if err := d.Clean(t.Context()); err != nil {
		t.Fatal(err)
	}
	if n := d.count("news_picture"); n != 0 {
		t.Error(n, "pictures were left behind")
	}
}

func TestAPictureThatCannotBeRead(t *testing.T) {
	d, g := withGallery(t)
	id := d.view(news.Filter{}).Items[0].ID
	g.err = netgate.ErrNoNetwork
	if _, err := d.Picture(t.Context(), id); !errors.Is(err, netgate.ErrNoNetwork) || !d.view(news.Filter{}).Items[0].Picture {
		t.Fatal("it is tried again when there is a network", err)
	}
	g.body, g.err = []byte("<script>"), nil
	if _, err := d.Picture(t.Context(), id); err == nil {
		t.Fatal("that was no picture")
	}
	if d.view(news.Filter{}).Items[0].Picture {
		t.Error("it is asked for again and again")
	}
}

func TestNoPictureFromABlockedWebsite(t *testing.T) {
	d, g := withGallery(t)
	if err := d.web.Block(t.Context(), "khac.vn", true); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Picture(t.Context(), d.view(news.Filter{}).Items[0].ID); !errors.Is(err, news.ErrBlocked) || len(g.opened) != 0 {
		t.Error(err, g.opened)
	}
}
