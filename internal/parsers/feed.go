package parsers

import (
	"bytes"
	"context"
	"encoding/xml"
	"io"
	"net/url"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
	"golang.org/x/net/html/charset"
)

// Feed is a list of articles that a website offers to programs: RSS or Atom. Everything in it is text, without any marks of HTML.
type Feed struct {
	Title string     `json:"title"`
	Items []FeedItem `json:"items"`
}

// FeedItem is an article. At is its time as the website writes it, which may be anything.
type FeedItem struct {
	Title string `json:"title"`
	About string `json:"about,omitempty"`
	URL   string `json:"url"`
	// Picture is the address of a picture, empty when the feed names none.
	Picture string `json:"picture,omitempty"`
	At      string `json:"at,omitempty"`
}

const (
	mostItems = 2000
	mostTitle = 300 // letters
	mostAbout = 1000
)

// Feed reads a list of articles that came from address. It gives CodeFormat for anything else.
func (w *Worker) Feed(ctx context.Context, file []byte, address string) (Feed, error) {
	a, _, err := w.ask(ctx, request{Format: feedFile, Limits: w.Limits, Page: address}, file)
	if err != nil {
		return Feed{}, err
	}
	if a.Feed == nil {
		return Feed{}, &Error{Code: CodeCrashed}
	}
	return *a.Feed, nil
}

// feedFile is not a format of files that a person has.
const feedFile Format = "feed"

// The parts of a feed that count stand in one of these, or in none. Others have parts with the same names, such as media:title.
var feedSpaces = map[string]bool{"": true, "http://www.w3.org/2005/Atom": true, "http://purl.org/rss/1.0/": true, "http://purl.org/dc/elements/1.1/": true}

// readFeed takes what it can get: many feeds break a rule of XML somewhere, and one that was cut off still has its first articles.
func readFeed(file []byte, address string) (*Feed, error) {
	base, err := url.Parse(address)
	if err != nil {
		return nil, &Error{Code: CodeDamaged}
	}
	d := xml.NewDecoder(bytes.NewReader(bytes.TrimSpace(bytes.TrimPrefix(file, bom))))
	d.Strict, d.Entity, d.CharsetReader = false, xml.HTMLEntity, charset.NewReaderLabel
	out := &Feed{Items: []FeedItem{}}
	known := false
	for len(out.Items) < mostItems {
		t, err := d.Token()
		if err != nil {
			break
		}
		s, ok := t.(xml.StartElement)
		if !ok {
			continue
		}
		if !known {
			if known = s.Name.Local == "rss" || s.Name.Local == "feed" || s.Name.Local == "RDF"; !known {
				return nil, &Error{Code: CodeFormat}
			}
			continue
		}
		switch s.Name.Local {
		case "item", "entry":
			item, err := readItem(d, base)
			if err == nil && item.Title != "" && item.URL != "" {
				out.Items = append(out.Items, item)
			}
		case "title":
			if text, err := inElement(d); err == nil && out.Title == "" {
				out.Title = shorten(plainWords(text), mostTitle)
			}
		case "image", "textInput":
			_ = d.Skip()
		}
	}
	if !known {
		return nil, &Error{Code: CodeFormat}
	}
	return out, nil
}

func readItem(d *xml.Decoder, base *url.URL) (FeedItem, error) {
	var out FeedItem
	parts, open := map[string]string{}, 0
	for {
		t, err := d.Token()
		if err != nil {
			return out, err
		}
		if _, ends := t.(xml.EndElement); ends {
			if open == 0 {
				break
			}
			open--
		}
		s, ok := t.(xml.StartElement)
		if !ok {
			continue
		}
		name, attrs := s.Name.Local, map[string]string{}
		for _, a := range s.Attr {
			attrs[a.Name.Local] = a.Value
		}
		if s.Name.Space == mediaSpace && name == "group" { // pictures stand in it
			open++
			continue
		}
		text, err := inElement(d)
		if err != nil {
			return out, err
		}
		if out.Picture == "" && isPictureOf(s.Name, attrs) {
			out.Picture = pictureAt(base, attrs["url"])
		}
		if s.Name.Space == wholeSpace && name == "encoded" {
			parts["encoded"] = text
		}
		if name == "guid" && attrs["isPermaLink"] == "false" || name == "link" && attrs["rel"] != "" && attrs["rel"] != "alternate" {
			continue
		}
		if name == "link" && attrs["href"] != "" {
			text = attrs["href"]
		}
		if text = strings.TrimSpace(text); feedSpaces[s.Name.Space] && parts[name] == "" {
			parts[name] = text
		}
	}
	pick := func(names ...string) string {
		for _, n := range names {
			if parts[n] != "" {
				return parts[n]
			}
		}
		return ""
	}
	out.Title = shorten(plainWords(pick("title")), mostTitle)
	out.About = shorten(plainWords(pick("description", "summary", "content")), mostAbout)
	out.At = shorten(oneLine(pick("pubDate", "published", "date", "updated")), 100)
	for _, part := range []string{"description", "summary", "content", "encoded"} {
		if out.Picture == "" {
			out.Picture = pictureIn(base, parts[part])
		}
	}
	if to, err := base.Parse(pick("link", "guid")); err == nil && (to.Scheme == "https" || to.Scheme == "http") && len(to.String()) <= longLink && pick("link", "guid") != "" {
		to.Fragment = ""
		out.URL = to.String()
	}
	return out, nil
}

const (
	mediaSpace = "http://search.yahoo.com/mrss/"
	wholeSpace = "http://purl.org/rss/1.0/modules/content/"
)

// isPictureOf says whether a part of an article names its picture.
func isPictureOf(name xml.Name, attrs map[string]string) bool {
	switch {
	case name.Space == mediaSpace && name.Local == "thumbnail":
		return true
	case name.Space == mediaSpace && name.Local == "content", feedSpaces[name.Space] && name.Local == "enclosure":
		return attrs["medium"] == "image" || strings.HasPrefix(attrs["type"], "image/")
	}
	return false
}

func pictureAt(base *url.URL, address string) string {
	to, err := base.Parse(strings.TrimSpace(address))
	if address == "" || err != nil || to.Scheme != "https" && to.Scheme != "http" || len(to.String()) > longLink {
		return ""
	}
	return to.String()
}

// pictureIn finds the first picture in a piece of HTML. One dot is no picture: it counts readers.
func pictureIn(base *url.URL, s string) string {
	if !strings.Contains(s, "<img") {
		return ""
	}
	doc, err := html.Parse(strings.NewReader(s))
	if err != nil {
		return ""
	}
	for n := range doc.Descendants() {
		if n.DataAtom == atom.Img && attr(n, "width") != "1" && attr(n, "height") != "1" {
			if at := pictureAt(base, attr(n, "src")); at != "" {
				return at
			}
		}
	}
	return ""
}

// inElement gives the text up to the end of the element that has just begun, also that of the elements in it.
func inElement(d *xml.Decoder) (string, error) {
	var b strings.Builder
	for depth := 1; depth > 0; {
		t, err := d.Token()
		if err != nil {
			if err == io.EOF {
				err = io.ErrUnexpectedEOF
			}
			return "", err
		}
		switch t := t.(type) {
		case xml.StartElement:
			depth++
		case xml.EndElement:
			depth--
		case xml.CharData:
			b.Write(t)
		}
	}
	return b.String(), nil
}

// plainWords is what a person sees of a piece of HTML, as words on one line.
func plainWords(s string) string {
	doc, err := html.Parse(strings.NewReader(s))
	if err != nil {
		return ""
	}
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type == html.TextNode {
				b.WriteString(c.Data)
			}
			if c.Type != html.ElementNode || unseen(c) {
				continue
			}
			apart := c.DataAtom == atom.P || c.DataAtom == atom.Br || c.DataAtom == atom.Div || c.DataAtom == atom.Li
			if apart {
				b.WriteByte(' ')
			}
			walk(c)
			if apart {
				b.WriteByte(' ')
			}
		}
	}
	walk(doc)
	return oneLine(b.String())
}
