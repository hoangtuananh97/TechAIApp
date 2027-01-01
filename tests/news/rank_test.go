package news_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"localai/internal/news"
)

// listed puts articles on a website of its own each, in the order of the list.
func listed(t *testing.T, d *desk, host string, list ...article) {
	t.Helper()
	d.net.pages["https://"+host+"/rss"] = feed(list...)
	d.follow("https://" + host + "/rss")
}

func (d *desk) top(f news.Filter, p news.Period) news.View {
	d.t.Helper()
	v, err := d.Top(d.t.Context(), f, p, 500)
	if err != nil {
		d.t.Fatal(err)
	}
	return v
}

func TestGrades(t *testing.T) {
	for _, one := range []struct {
		title, about string
		want         news.Grade
	}{
		{"Citrix flaw lets hackers in", "It has a CVSS score of 9.3.", news.Grade{Level: news.Critical, Score: 9.3}},
		{"Hackers exploit CVSS 10.0 flaw", "", news.Grade{Level: news.Critical, Score: 10}},
		{"Hackers use two flaws", "CVSS 5.3 and CVSS scores: 7,1", news.Grade{Level: news.High, Score: 7.1}},
		{"Router vulnerability", "CVE-2026-1 (CVSS v3.1 score: 6.5)", news.Grade{Level: news.Medium, Score: 6.5}},
		{"Router vulnerability", "CVE-2026-1, CVSS 4.0 base score 2.1", news.Grade{Level: news.Low, Score: 2.1}},
		// The number of the version alone is no score: it would call something harmless.
		{"New malware found", "The flaw was scored with CVSS 3.1.", news.Grade{Level: news.Medium, Words: "malware"}},
		{"CISA warns of an actively exploited router flaw", "", news.Grade{Level: news.Critical, Words: "actively exploit"}},
		{"Lỗ hổng đang bị khai thác trong phần mềm kế toán", "Tin tặc đã tấn công nhiều công ty.", news.Grade{Level: news.Critical, Words: "đang bị khai thác"}},
		{"Hackers stole customer data", "", news.Grade{Level: news.High, Words: "stole"}},
		{"Phishing emails copy a bank", "", news.Grade{Level: news.Medium, Words: "Phishing"}},
		// Nothing says how serious it is. That is not the same as harmless.
		{"Hacker conference opens in Berlin", "", news.Grade{}},
		{"The worst hacks, breaches and ransomware of 2026", "", news.Grade{}},
		// The same words, but no news about computers.
		{"Thieves stole a car", "Critical bug in the law", news.Grade{}},
		{"Hidden vulnerability in breast cancer", "", news.Grade{}},
		{"Giá xăng giảm mạnh", "", news.Grade{}},
	} {
		d := open(t, nil)
		listed(t, d, "a.vn", article{one.title, "https://a.vn/1", ago(0), one.about})
		if got := d.view(news.Filter{}).Items[0].Grade; got != one.want {
			t.Errorf("%s | %s: %+v", one.title, one.about, got)
		}
	}
}

func TestTheSameStoryStandsOnce(t *testing.T) {
	d := open(t, nil)
	listed(t, d, "a.vn",
		article{"Google confirms hackers stole Gemini model code", "https://a.vn/1", ago(3 * time.Hour), "Attackers took the code of Gemini from Google in December."},
		article{"Anthropic opens an office in Seoul", "https://a.vn/2", ago(2 * time.Hour), "It is the second one in Asia."})
	listed(t, d, "b.vn",
		article{"Hackers took Gemini code from Google", "https://b.vn/1", ago(time.Hour), "The breach of the Gemini model was in December."},
		article{"Google buys a wind farm", "https://b.vn/2", ago(time.Hour), "It stands off the coast of Da Nang."})
	listed(t, d, "c.vn", article{"New bread recipe for winter", "https://c.vn/1", ago(0), "With nuts."})
	v := d.top(news.Filter{}, news.Day)
	if len(v.Items) != 4 {
		t.Fatal(titles(v))
	}
	first := v.Items[0]
	if !strings.Contains(first.Title, "Gemini") || len(first.Also) != 1 || first.Grade.Level != news.High {
		t.Errorf("%+v", first)
	}
	if other := first.Also[0]; other.ID == first.ID || other.ID == 0 || other.Site != map[string]string{"a.vn": "b.vn/rss", "b.vn": "a.vn/rss"}[first.Host] {
		t.Errorf("%+v", other)
	}
	// Under one website the other one is still named, and the newest first list keeps both.
	if v := d.top(news.Filter{Site: v.Sites[0].ID}, news.Day); len(v.Items) != 2 || v.Items[0].Host != "a.vn" || len(v.Items[0].Also) != 1 {
		t.Errorf("%+v", v.Items)
	}
	if n := len(d.view(news.Filter{}).Items); n != 5 {
		t.Error(n)
	}
}

// One website writing twice about something does not make it a story of many.
func TestAWebsiteDoesNotCountTwice(t *testing.T) {
	d := open(t, nil)
	listed(t, d, "a.vn",
		article{"Gemini code breach at Google", "https://a.vn/1", ago(time.Hour), "Hackers stole the code of Gemini."},
		article{"Gemini code breach at Google: what we know", "https://a.vn/2", ago(2 * time.Hour), "Hackers stole the code of Gemini."})
	if v := d.top(news.Filter{}, news.Day); len(v.Items) != 2 || len(v.Items[0].Also)+len(v.Items[1].Also) != 0 {
		t.Errorf("%+v", v.Items)
	}
}

func TestWhatStandsFirst(t *testing.T) {
	d := open(t, nil)
	d.topic("Xe", "xe đạp")
	listed(t, d, "a.vn",
		article{"Bánh mì mới", "https://a.vn/1", ago(0), ""},
		article{"Đường xe đạp mới", "https://a.vn/2", ago(time.Hour), ""},
		article{"Zero-day in a mail server used by hackers", "https://a.vn/3", ago(23 * time.Hour), ""},
		article{"Another zero-day, in a browser", "https://a.vn/4", ago(25 * time.Hour), ""})
	want(t, titles(d.top(news.Filter{}, news.Day)), "Zero-day in a mail server used by hackers, Đường xe đạp mới, Bánh mì mới")
	v, err := d.Top(t.Context(), news.Filter{}, news.Day, 2)
	if err != nil || len(v.Items) != 2 || !v.More {
		t.Error(titles(v), v.More, err)
	}
}

// There are always many critical flaws. They do not fill the top alone.
func TestOtherNewsStandsBetweenTheFlaws(t *testing.T) {
	d := open(t, nil)
	listed(t, d, "a.vn",
		article{"Bánh mì mới", "https://a.vn/1", ago(time.Hour), ""},
		article{"Zero-day one", "https://a.vn/2", ago(2 * time.Hour), ""},
		article{"Zero-day two", "https://a.vn/3", ago(3 * time.Hour), ""},
		article{"Zero-day three", "https://a.vn/4", ago(4 * time.Hour), ""},
		article{"Zero-day four", "https://a.vn/5", ago(5 * time.Hour), ""})
	want(t, titles(d.top(news.Filter{}, news.Day)), "Zero-day one, Zero-day two, Bánh mì mới, Zero-day three, Zero-day four")
}

// A week is made of the best of its days, and a month of the best of its weeks: one loud day does not push the others out.
func TestAWeekIsMadeOfItsDaysAndAMonthOfItsWeeks(t *testing.T) {
	d := open(t, nil)
	d.keep = 40
	var list []article
	add := func(title string, age time.Duration) {
		list = append(list, article{title, fmt.Sprintf("https://a.vn/%d", len(list)), ago(age), ""})
	}
	for i := range 15 { // today has more than a day may give
		add(fmt.Sprintf("Zero-day number%c found", 'a'+i), time.Duration(i+1)*time.Minute)
	}
	add("Quiet day", 3*24*time.Hour)
	add("Last week", 9*24*time.Hour)
	add("Ransomware three weeks ago", 20*24*time.Hour)
	add("Too old", 31*24*time.Hour)
	listed(t, d, "a.vn", list...)
	if n := len(d.top(news.Filter{}, news.Day).Items); n != 15 {
		t.Error(n)
	}
	w := d.top(news.Filter{}, news.Week)
	if len(w.Items) != 11 || w.Items[0].Title != "Zero-day numbera found" || w.Items[2].Title != "Quiet day" {
		t.Error(titles(w))
	}
	m := titles(d.top(news.Filter{}, news.Month))
	if !strings.HasSuffix(m, "Ransomware three weeks ago") || !strings.Contains(m, "Last week") || strings.Count(m, ", ") != 12 {
		t.Error(m)
	}
}

// The best of each day are those of what the person looks at, so a quiet topic is not lost behind the loud news of a day.
func TestTheBestOfATopic(t *testing.T) {
	d := open(t, nil)
	topic := d.topic("Xe", "xe đạp")
	list := []article{{"Đường xe đạp mới", "https://a.vn/x", ago(50 * time.Hour), ""}}
	for i := range 15 {
		list = append(list, article{fmt.Sprintf("Zero-day number%c found", 'a'+i), fmt.Sprintf("https://a.vn/%d", i), ago(49 * time.Hour), ""})
	}
	listed(t, d, "a.vn", list...)
	want(t, titles(d.top(news.Filter{Topic: topic}, news.Month)), "Đường xe đạp mới")
}

// A story that two websites tell on different days stands once in the week, and today already says that both tell it.
func TestAStoryOverTwoDays(t *testing.T) {
	d := open(t, nil)
	listed(t, d, "a.vn", article{"Gemini code breach at Google", "https://a.vn/1", ago(20 * time.Hour), "Hackers stole the code of Gemini."})
	listed(t, d, "b.vn", article{"Hackers stole Gemini code from Google", "https://b.vn/1", ago(30 * time.Hour), "The breach of Gemini was in December."})
	if v := d.top(news.Filter{}, news.Day); len(v.Items) != 1 || len(v.Items[0].Also) != 1 || v.Items[0].Host != "a.vn" {
		t.Errorf("%+v", v.Items)
	}
	if v := d.top(news.Filter{}, news.Week); len(v.Items) != 1 || len(v.Items[0].Also) != 1 {
		t.Errorf("%+v", v.Items)
	}
}

func TestRankingManyArticlesIsQuick(t *testing.T) {
	d := open(t, nil)
	d.keep = 31
	for s := range 10 {
		var list []article
		for i := range 300 {
			list = append(list, article{fmt.Sprintf("Bài số %d của trang %d nói về việc thứ %d ở tỉnh %d", i, s, i%70, i%13), fmt.Sprintf("https://s%d.vn/%d", s, i), ago(time.Duration(i) * 2 * time.Hour), strings.Repeat(fmt.Sprintf("chữ%d ", i%40), 30)})
		}
		listed(t, d, fmt.Sprintf("s%d.vn", s), list...)
	}
	begun := time.Now()
	d.top(news.Filter{}, news.Month)
	if took := time.Since(begun); took > 2*time.Second {
		t.Error(took)
	}
}

// Articles come in while the list is being made.
func TestAnUpdateWhileTheListIsMade(t *testing.T) {
	d := open(t, nil)
	listed(t, d, "a.vn", article{"Bánh mì mới", "https://a.vn/1", ago(time.Hour), ""})
	site := d.top(news.Filter{}, news.Day).Sites[0].ID
	done := make(chan error, 1)
	go func() {
		for n := range 200 {
			if _, err := d.db.Exec(`INSERT INTO news_item (url, key, host, title, about, at) VALUES (?1, ?1, 'a.vn', 'Tin', '', ?2)`, fmt.Sprint("https://a.vn/x", n), noon.UnixMilli()); err != nil {
				done <- err
				return
			}
			if _, err := d.db.Exec(`INSERT INTO news_item_site (item, site) SELECT max(id), ? FROM news_item`, site); err != nil {
				done <- err
				return
			}
		}
		done <- nil
	}()
	for {
		select {
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
			return
		default:
			d.top(news.Filter{Site: site}, news.Day)
		}
	}
}
