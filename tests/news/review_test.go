package news_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"localai/internal/llm"
	"localai/internal/llm/llmtest"
	"localai/internal/news"
)

// The page and work that is under way know articles by their numbers, so a number must never come to mean another one.
func TestNumbersAreNeverUsedAgain(t *testing.T) {
	d := open(t, nil)
	d.net.pages["https://a.vn/rss"] = feed(article{"A1", "https://a.vn/1", ago(time.Hour), ""})
	d.net.pages["https://b.vn/rss"] = feed(article{"B1", "https://b.vn/1", ago(time.Hour), ""})
	site, topic := d.follow("https://a.vn/rss"), d.topic("Tin", "")
	item := d.view(news.Filter{}).Items[0].ID
	if err := errors.Join(d.Unfollow(t.Context(), site), d.DropTopic(t.Context(), topic)); err != nil {
		t.Fatal(err)
	}
	if d.follow("https://b.vn/rss") == site || d.topic("Khác", "") == topic || d.view(news.Filter{}).Items[0].ID == item {
		t.Error("a number was used again")
	}
}

func TestASummaryNeverLandsOnAnotherArticle(t *testing.T) {
	goOn, began := make(chan struct{}), make(chan struct{})
	d := open(t, &llmtest.Model{Size: 4000, Reply: func(llm.Request) (string, error) {
		close(began)
		<-goOn
		return "- Các bên gặp lại sau Tết.", nil
	}})
	d.net.pages["https://a.vn/rss"] = feed(article{"Họp", "https://a.vn/1", ago(0), ""})
	d.net.pages["https://a.vn/1"] = page("text/html", story)
	d.net.pages["https://b.vn/rss"] = feed(article{"B1", "https://b.vn/1", ago(time.Hour), ""})
	site := d.follow("https://a.vn/rss")
	id := d.view(news.Filter{}).Items[0].ID
	done := make(chan struct{})
	go func() { defer close(done); _, _ = d.Summarize(context.Background(), id) }()
	<-began
	if err := d.Unfollow(t.Context(), site); err != nil {
		t.Fatal(err)
	}
	d.follow("https://b.vn/rss")
	close(goOn)
	<-done
	if i := d.view(news.Filter{}).Items[0]; i.Summary != nil {
		t.Errorf("%s got %+v", i.Title, i.Summary)
	}
}

func TestAWebsiteWithoutAFeedThatLeadsToAnother(t *testing.T) {
	d := open(t, nil)
	d.net.pages["https://b.vn/"] = front("A", "B", "C", "D", "E", "F")
	d.net.pages["https://a.vn/"] = to("https://b.vn/")
	d.follow("a.vn", "b.vn")
	// Another one moves there later.
	d.net.pages["https://c.vn/"] = front("A", "B", "C", "D", "E", "F")
	id := d.follow("c.vn")
	d.net.pages["https://c.vn/"] = to("https://b.vn/")
	d.update()
	if err := d.Allow(t.Context(), id, "b.vn"); err != nil {
		t.Fatal(err)
	}
	d.update()
	for _, s := range d.view(news.Filter{}).Sites {
		if s.Error != "" {
			t.Error(s.Name, s.Error)
		}
	}
}

func TestARebuiltWebsiteThatKeptItsMenu(t *testing.T) {
	d := open(t, nil)
	var before, after []string
	for i := range 80 {
		before, after = append(before, fmt.Sprint("Cũ ", i)), append(after, fmt.Sprint("Mới ", i))
	}
	d.net.pages["https://c.vn/"] = front(before...)
	d.follow("c.vn")
	d.net.pages["https://c.vn/"] = front(after...) // its link to /gioi-thieu is the same
	d.update()
	if v := d.view(news.Filter{}); len(v.Items) != 0 {
		t.Errorf("%d old articles came as news", len(v.Items))
	}
	d.net.pages["https://c.vn/"] = front(append([]string{"Tin sau"}, after...)...)
	d.update()
	want(t, titles(d.view(news.Filter{})), "*Tin sau, một bài báo có tên đủ dài")
}

func TestSharesHaveToBeSharesInTheArticle(t *testing.T) {
	d, _, id := ready(t, "- Lợi nhuận giảm 5%.\n- Lãi giảm 12%.\n- Các bên gặp lại sau Tết.")
	s, err := d.Summarize(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	want(t, strings.Join(s.Points, "|"), "Các bên gặp lại sau Tết.")

	d, _, id = ready(t, "- Lãi còn 5,2%.\n- Thuế giảm 8 phần trăm.\n- Giá tăng 3%.")
	d.net.pages["https://a.vn/1"] = page("text/html", strings.Replace(story, "<p>", "<p>Lãi còn 5.20% một năm, thuế giảm 8%, giá tăng 3 phần trăm. ", 1))
	if s, err = d.Summarize(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	want(t, strings.Join(s.Points, "|"), "Lãi còn 5,2%.|Thuế giảm 8 phần trăm.|Giá tăng 3%.")
}

func TestAWebsiteThatIsBlockedWhileItsPictureWaits(t *testing.T) {
	d, g := withGallery(t)
	last := d.view(news.Filter{}).Items[0].ID
	var slow []article
	for i := range 3 {
		slow = append(slow, article{fmt.Sprint("Tin chậm ", i), fmt.Sprint("https://bao.vn/cham-", i), ago(time.Minute), `<![CDATA[<img src="https://cham.vn/1.jpg">]]>`})
	}
	d.net.pages["https://bao.vn/rss"] = feed(slow...)
	d.update()
	g.stuck = true
	done := make(chan error, 4)
	for _, i := range d.view(news.Filter{}).Items[:3] {
		go func() { _, err := d.Picture(t.Context(), i.ID); done <- err }()
	}
	time.Sleep(100 * time.Millisecond) // all places are taken now
	result := make(chan error, 1)
	go func() { _, err := d.Picture(t.Context(), last); result <- err }()
	time.Sleep(100 * time.Millisecond)
	if err := d.web.Block(t.Context(), "khac.vn", true); err != nil {
		t.Fatal(err)
	}
	if err := <-result; !errors.Is(err, news.ErrBlocked) {
		t.Error("it was asked for all the same:", err)
	}
	for range 3 {
		<-done
	}
}

func TestAPictureThatIsKeptIsSaidToBe(t *testing.T) {
	d, _ := withGallery(t)
	i := d.view(news.Filter{}).Items[0]
	if _, err := d.Picture(t.Context(), i.ID); err != nil || i.Kept {
		t.Fatal(err, i.Kept)
	}
	if !d.view(news.Filter{}).Items[0].Kept {
		t.Error("the page would say that it is being fetched")
	}
}
