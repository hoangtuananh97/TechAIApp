package netgate

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

func typed(code int, kind, body string) *http.Response {
	return &http.Response{StatusCode: code, Header: http.Header{"Content-Type": {kind}}, ContentLength: -1, Body: io.NopCloser(strings.NewReader(body))}
}

func TestFeedsAreOnlyReadForNews(t *testing.T) {
	kinds := map[string]string{"/rss": "application/rss+xml; charset=utf-8", "/atom": "application/atom+xml", "/xml": "text/xml", "/app": "application/xml", "/none": ""}
	g := gate(t, fake(func(r *http.Request) *http.Response {
		if r.Header.Get("Cookie")+r.Header.Get("Referer") != "" {
			t.Error("more than the address was sent")
		}
		return typed(200, kinds[r.URL.Path], `<?xml version="1.0"?><rss></rss>`)
	}))
	for path := range kinds {
		a := address(t, "https://bao.vn"+path)
		if p, err := g.ForNews().ReadPage(t.Context(), a); err != nil || p.Type != "application/xml" || !strings.Contains(string(p.Body), "<rss>") {
			t.Errorf("%s: %+v %v", path, p, err)
		}
		if _, err := g.ReadPage(t.Context(), a); !errors.Is(err, ErrNotText) {
			t.Errorf("%s was read for an assistant: %v", path, err)
		}
	}
}

func TestNewsKeepsTheRulesOfTheGate(t *testing.T) {
	sent := 0
	g := gate(t, fake(func(*http.Request) *http.Response { sent++; return typed(200, "text/html", "<p>x") }))
	n := g.ForNews()
	for _, a := range []Address{{URL: "http://bao.vn/"}, {URL: "https://192.168.1.1/"}, {URL: "https://bao.vn:8443/"}} {
		if _, err := n.ReadPage(t.Context(), a); err == nil {
			t.Errorf("%s was opened", a.URL)
		}
	}
	if _, err := n.Search(t.Context(), http.MethodGet, "https://api.tavily.com/", nil, nil); !errors.Is(err, ErrRefused) {
		t.Errorf("news searched the web: %v", err)
	}
	req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://bao.vn/", nil)
	if _, err := g.Do(News, req); !errors.Is(err, ErrRefused) {
		t.Errorf("redirects would be followed: %v", err)
	}
	g.offline = func() bool { return true }
	if _, err := n.ReadPage(t.Context(), address(t, "bao.vn")); !errors.Is(err, ErrOffline) || !n.Offline() {
		t.Error("offline mode is not kept", err)
	}
	if sent != 0 {
		t.Error(sent, "requests went out")
	}
}

func TestNewsDoNotFillTheLedger(t *testing.T) {
	g := gate(t, fake(func(r *http.Request) *http.Response {
		if r.URL.Path == "/hong" {
			return typed(500, "text/html", "")
		}
		return typed(200, "text/html", "12345")
	}))
	if _, err := g.ReadPage(t.Context(), address(t, "https://trang.vn/")); err != nil {
		t.Fatal(err)
	}
	for _, a := range []string{"bao.vn/a", "bao.vn/a", "bao.vn/a", "tin.vn/a", "bao.vn/hong"} {
		if _, err := g.ForNews().ReadPage(t.Context(), address(t, a)); err != nil {
			t.Fatal(err)
		}
	}
	list, err := g.Ledger(t.Context(), 4)
	if err != nil || len(list) != 4 {
		t.Fatalf("%+v %v", list, err)
	}
	for i, want := range []Entry{
		{Purpose: News, Host: "bao.vn", BytesOut: 5, Status: "500", Times: 1},
		{Purpose: News, Host: "tin.vn", BytesOut: 2, BytesIn: 5, Status: "200", Times: 1},
		{Purpose: News, Host: "bao.vn", BytesOut: 6, BytesIn: 15, Status: "200", Times: 3},
		{Purpose: WebRead, Host: "trang.vn", BytesOut: 1, BytesIn: 5, Status: "200", Times: 1},
	} {
		if want.At = list[i].At; list[i] != want {
			t.Errorf("%d: %+v", i, list[i])
		}
	}
	// Those of another day are a line of their own.
	if _, err := g.db.Exec(`UPDATE net_ledger SET at = at - 86400 WHERE id = 2`); err != nil {
		t.Fatal(err)
	}
	if list, err = g.Ledger(t.Context(), 10); err != nil || len(list) != 5 {
		t.Errorf("%+v %v", list, err)
	}
}

func TestPicturesOfTheNews(t *testing.T) {
	sent := 0
	kinds := map[string]string{"/1.jpg": "image/jpeg", "/2.webp": "image/webp; x=1", "/trang": "text/html", "/khong": ""}
	g := gate(t, fake(func(r *http.Request) *http.Response {
		sent++
		if r.Header.Get("Cookie")+r.Header.Get("Referer") != "" {
			t.Error("more than the address was sent")
		}
		if r.URL.Path == "/di" {
			res := typed(302, "image/jpeg", "")
			res.Header.Set("Location", "https://khac.vn/1.jpg")
			return res
		}
		if r.URL.Path == "/to.jpg" {
			return typed(200, "image/jpeg", strings.Repeat("x", pictureBytes+1))
		}
		return typed(200, kinds[r.URL.Path], "anh")
	}))
	n := g.ForNews()
	for path, good := range map[string]bool{"/1.jpg": true, "/2.webp": true, "/trang": false, "/khong": false, "/di": false, "/to.jpg": false} {
		if b, err := n.ReadPicture(t.Context(), address(t, "https://anh.vn"+path)); good != (err == nil && string(b) == "anh") {
			t.Errorf("%s: %d %v", path, len(b), err)
		}
	}
	if sent != 6 {
		t.Error(sent, "requests: a redirect was followed")
	}
	list, err := g.Ledger(t.Context(), 10)
	if err != nil || len(list) != 2 || list[0].Purpose != NewsPicture || list[0].Times+list[1].Times != 6 {
		t.Errorf("%+v %v", list, err)
	}
	if _, err := n.ReadPicture(t.Context(), Address{URL: "https://192.168.1.1/1.jpg"}); err == nil {
		t.Error("a device at home was asked")
	}
	req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://anh.vn/", nil)
	if _, err := g.Do(NewsPicture, req); !errors.Is(err, ErrRefused) {
		t.Errorf("redirects would be followed: %v", err)
	}
	for code, want := range map[int]error{404: ErrRefused, 429: ErrNoAnswer, 503: ErrNoAnswer} { // a busy server may give it later
		busy := gate(t, fake(func(*http.Request) *http.Response { return typed(code, "text/html", "") }))
		if _, err := busy.ForNews().ReadPicture(t.Context(), address(t, "https://anh.vn/1.jpg")); !errors.Is(err, want) {
			t.Errorf("%d: %v", code, err)
		}
	}
	g.offline = func() bool { return true }
	if _, err := n.ReadPicture(t.Context(), address(t, "anh.vn")); !errors.Is(err, ErrOffline) {
		t.Error(err)
	}
}
