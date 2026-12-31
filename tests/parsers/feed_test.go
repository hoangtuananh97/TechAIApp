package parsers_test

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"golang.org/x/text/encoding/charmap"

	"localai/internal/parsers"
)

func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "worker" { // the test program plays the app that reads files
		if parsers.RunWorker(os.Stdin, os.Stdout) != nil {
			os.Exit(1)
		}
		return
	}
	os.Exit(m.Run())
}

func worker(t *testing.T) *parsers.Worker {
	t.Helper()
	w, err := parsers.NewWorker("")
	if err != nil {
		t.Fatal(err)
	}
	return w
}

const from = "https://bao.vn/rss/moi.rss"

func TestFeedsOfAllKinds(t *testing.T) {
	want := parsers.FeedItem{Title: "Lãi suất & thuế", About: "Ngân hàng giảm lãi suất. Từ tháng 1.", URL: "https://bao.vn/a-1.html", At: "Thu, 31 Dec 2026 17:00:00 +0700"}
	const about = `<![CDATA[<a href="https://bao.vn/a-1.html"><img src="https://anh.bao.vn/1.jpg"></a></br>Ngân hàng <b>giảm</b> lãi suất.<script>alert(1)</script><p>Từ tháng 1.</p>]]>`
	for name, c := range map[string]struct{ file, at string }{
		"rss 2.0": {`<?xml version="1.0" encoding="UTF-8"?><rss version="2.0" xmlns:media="http://search.yahoo.com/mrss/"><channel><title>Báo</title><image><title>Logo</title><url>x</url></image>
			<item><title> Lãi suất &amp;amp; thuế </title><media:title>Khác</media:title><description>` + about + `</description><pubDate>Thu, 31 Dec 2026 17:00:00 +0700</pubDate><link>/a-1.html</link><guid>https://bao.vn/khac</guid></item></channel></rss>`, want.At},
		"rss 1.0": {`<rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#" xmlns="http://purl.org/rss/1.0/" xmlns:dc="http://purl.org/dc/elements/1.1/"><channel><title>Báo</title></channel>
			<item><title>Lãi suất &amp; thuế</title><description>` + about + `</description><dc:date>2026-12-31T17:00:00+07:00</dc:date><link>https://bao.vn/a-1.html</link></item></rdf:RDF>`, "2026-12-31T17:00:00+07:00"},
		"atom": {`<feed xmlns="http://www.w3.org/2005/Atom"><title>Báo</title><entry><title type="html">Lãi suất &amp;amp; thuế</title><link rel="replies" href="/binh-luan"/><link href="a-1.html"/>
			<updated>2026-12-31T18:00:00+07:00</updated><published>2026-12-31T17:00:00+07:00</published><summary type="html">Ngân hàng giảm lãi suất. Từ tháng 1.</summary></entry></feed>`, "2026-12-31T17:00:00+07:00"},
		"only a guid": {"\ufeff\n" + `<rss><channel><title>Báo</title><item><title>Lãi suất &amp; thuế</title><description>Ngân hàng giảm lãi suất.&nbsp;Từ tháng 1.</description><guid isPermaLink="true">https://bao.vn/a-1.html</guid></item></channel></rss>`, ""},
	} {
		address := from
		if name == "atom" {
			address = "https://bao.vn/feed"
		}
		got, err := worker(t).Feed(t.Context(), []byte(c.file), address)
		if err != nil || got.Title != "Báo" || len(got.Items) != 1 {
			t.Errorf("%s: %+v %v", name, got, err)
			continue
		}
		want.At, want.Picture = c.at, ""
		if strings.HasPrefix(name, "rss") {
			want.Picture = "https://anh.bao.vn/1.jpg"
		}
		if got.Items[0] != want {
			t.Errorf("%s:\n%+v\n%+v", name, got.Items[0], want)
		}
	}
}

func TestAFeedInAnOldEncoding(t *testing.T) {
	file, err := charmap.Windows1252.NewEncoder().String(`<?xml version="1.0" encoding="ISO-8859-1"?><rss><channel><item><title>Café à Paris</title><link>https://bao.vn/x</link></item></channel></rss>`)
	if err != nil {
		t.Fatal(err)
	}
	got, err := worker(t).Feed(t.Context(), []byte(file), from)
	if err != nil || len(got.Items) != 1 || got.Items[0].Title != "Café à Paris" {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestWhatIsNoFeed(t *testing.T) {
	for name, file := range map[string]string{
		"page":   `<!doctype html><html><head><title>Báo</title></head><body><item><title>x</title></item></body></html>`,
		"text":   "xin chào",
		"empty":  "",
		"xml":    `<?xml version="1.0"?><urlset><url><loc>https://bao.vn</loc></url></urlset>`,
		"broken": `<?xml version="1.0"?><!-- BEGIN --><link rel="stylesheet" href="x"><p>`,
	} {
		if got, err := worker(t).Feed(t.Context(), []byte(file), from); !errors.Is(err, &parsers.Error{Code: parsers.CodeFormat}) {
			t.Errorf("%s: %+v %v", name, got, err)
		}
	}
}

func TestACutFeedKeepsWhatCame(t *testing.T) {
	got, err := worker(t).Feed(t.Context(), []byte(`<rss><channel><item><title>Một</title><link>https://bao.vn/1</link></item><item><title>Hai`), from)
	if err != nil || len(got.Items) != 1 {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestAPageNamesItsFeedsAndGivesMoreLinks(t *testing.T) {
	var b strings.Builder
	b.WriteString(`<html><head><link rel="alternate" type="application/rss+xml" href="/home.rss"><link rel="stylesheet" href="/a.css"><link rel="Alternate" type="application/atom+xml" href="https://tin.vn/atom"></head><body>`)
	for i := range 900 {
		fmt.Fprintf(&b, `<a href="/bai-%d.html">Bài số %d</a>`, i, i)
	}
	w := worker(t)
	got, err := w.WebPage(t.Context(), []byte(b.String()), "https://bao.vn/")
	if err != nil || len(got.Links) != 300 || strings.Join(got.Feeds, " ") != "https://bao.vn/home.rss https://tin.vn/atom" {
		t.Fatal(len(got.Links), got.Feeds, err)
	}
	w.Limits.Links = 2000
	if got, err = w.WebPage(t.Context(), []byte(b.String()), "https://bao.vn/"); err != nil || len(got.Links) != 900 {
		t.Fatal(len(got.Links), err)
	}
}

func TestThePictureOfAnArticle(t *testing.T) {
	for name, c := range map[string]struct{ item, want string }{
		"in the text":       {`<description><![CDATA[<a href="/a"><img src="https://anh.bao.vn/1.jpg?w=1&s=x_y"></a>Chữ]]></description>`, "https://anh.bao.vn/1.jpg?w=1&s=x_y"},
		"enclosure":         {`<description>Chữ</description><enclosure type="image/jpeg" url="/2.jpg"/>`, "https://bao.vn/2.jpg"},
		"a sound":           {`<enclosure type="audio/mpeg" url="https://bao.vn/2.mp3"/>`, ""},
		"thumbnail":         {`<media:thumbnail url="https://anh.bao.vn/3.jpg"/><media:content medium="video" url="https://bao.vn/3.mp4"/>`, "https://anh.bao.vn/3.jpg"},
		"in a group":        {`<media:group><media:title>Khác</media:title><media:content type="image/png" url="https://anh.bao.vn/4.png"/></media:group>`, "https://anh.bao.vn/4.png"},
		"in the whole text": {`<content:encoded><![CDATA[<p>Chữ</p><img src="https://anh.bao.vn/5.jpg">]]></content:encoded>`, "https://anh.bao.vn/5.jpg"},
		"a dot that counts": {`<description><![CDATA[<img src="https://dem.vn/x.gif" width="1" height="1"><img src="https://anh.bao.vn/6.jpg">]]></description>`, "https://anh.bao.vn/6.jpg"},
		"no address":        {`<description><![CDATA[<img src="data:image/png;base64,AAAA"><img src="javascript:alert(1)">]]></description>`, ""},
		"none":              {`<description>Chữ</description>`, ""},
	} {
		file := `<rss xmlns:media="http://search.yahoo.com/mrss/" xmlns:content="http://purl.org/rss/1.0/modules/content/"><channel><item>` + c.item + `<title>Tin</title><link>/a</link></item></channel></rss>`
		got, err := worker(t).Feed(t.Context(), []byte(file), from)
		if err != nil || len(got.Items) != 1 || got.Items[0].Title != "Tin" || got.Items[0].URL != "https://bao.vn/a" || got.Items[0].Picture != c.want {
			t.Errorf("%s: %+v %v", name, got.Items, err)
		}
	}
}
