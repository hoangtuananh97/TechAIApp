package daily_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"localai/internal/daily"
	"localai/internal/lang"
	"localai/internal/llm"
)

func (d *desk) missing() string {
	d.t.Helper()
	day, err := d.Missing(d.t.Context(), "17:30")
	d.must(err)
	return day
}

func (d *desk) write(day string, by llm.Source) {
	d.t.Helper()
	d.must(d.Write(d.t.Context(), day, by))
}

func (d *desk) report(day string) daily.Report {
	d.t.Helper()
	r, err := d.Report(d.t.Context(), day)
	d.must(err)
	return r
}

func (d *desk) move(id int64, state string) {
	d.t.Helper()
	d.must(d.Move(d.t.Context(), id, state))
}

func (d *desk) add1(title, level, day, hour string) int64 {
	d.t.Helper()
	id, err := d.Create(d.t.Context(), daily.Edit{Title: title, Level: level, Day: day, Time: hour})
	d.must(err)
	return id
}

func at(day, hour, minute int) time.Time {
	return time.Date(2027, 1, day, hour, minute, 0, 0, monday.Location())
}

func names(lines []daily.Line) string {
	var out []string
	for _, l := range lines {
		out = append(out, l.Title)
	}
	return strings.Join(out, ", ")
}

func TestWhatIsDueToBeWritten(t *testing.T) {
	d := open(t, nil)
	expect := func(why, want string) {
		t.Helper()
		if got := d.missing(); got != want {
			t.Errorf("%s: %q, want %q", why, got, want)
		}
	}
	d.now = at(4, 18, 0)
	expect("a day without work", "")
	d.now = at(4, 9, 0)
	id := d.create("Gọi kho")
	d.now = at(4, 17, 29)
	expect("too early", "")
	d.now = at(4, 17, 30)
	expect("time for it", "2027-01-04")
	d.now = at(7, 8, 0)
	expect("three days later", "2027-01-04")
	d.now = at(12, 8, 0)
	expect("eight days later", "")

	d.now = at(4, 17, 30)
	d.write("2027-01-04", nil)
	expect("it is written", "")
	d.now = at(4, 18, 0)
	d.move(id, "done")
	expect("more was done, the same day", "")
	if !d.report("2027-01-04").Stale {
		t.Error("the page cannot offer to write it again")
	}
	d.now = at(5, 8, 0)
	expect("more was done, the next day", "2027-01-04")
	d.write("2027-01-04", nil)
	expect("it is written once more", "")
	d.move(id, "todo")
	expect("what happens later changes no old report", "")
	if r := d.report("2027-01-04"); names(r.Done) != "Gọi kho" || r.Stale {
		t.Errorf("%+v", r)
	}
}

// A report must not go on saying that something is done when the person took that back.
func TestATaskThatWasTakenBack(t *testing.T) {
	d := open(t, nil)
	id := d.create("Gọi kho")
	d.move(id, "done")
	d.now = at(4, 17, 30)
	d.write("2027-01-04", nil)
	if d.report("2027-01-04").Stale {
		t.Error("nothing has changed")
	}
	d.now = at(4, 18, 0)
	d.move(id, "doing")
	if !d.report("2027-01-04").Stale {
		t.Error("it still says that the task is done")
	}
	d.now = at(5, 8, 0)
	if got := d.missing(); got != "2027-01-04" {
		t.Fatalf("%q", got)
	}
	d.write("2027-01-04", nil)
	if r := d.report("2027-01-04"); len(r.Done) != 0 || names(r.Doing) != "Gọi kho" {
		t.Errorf("%+v", r)
	}
}

func TestMidnightAndTimeZone(t *testing.T) {
	for _, zone := range []string{"Asia/Ho_Chi_Minh", "Asia/Tokyo"} {
		z, err := time.LoadLocation(zone)
		if err != nil {
			t.Fatal(err)
		}
		d := open(t, nil)
		d.now = time.Date(2027, 1, 4, 9, 0, 0, 0, z)
		before, after := d.create("trước"), d.create("sau")
		d.now = time.Date(2027, 1, 4, 23, 59, 0, 0, z)
		d.move(before, "done")
		d.now = time.Date(2027, 1, 5, 0, 1, 0, 0, z)
		d.move(after, "done")
		d.write("2027-01-04", nil)
		d.write("2027-01-05", nil)
		if r := d.report("2027-01-04"); names(r.Done) != "trước" || names(r.Open) != "sau" {
			t.Errorf("%s: %+v", zone, r)
		}
		if r := d.report("2027-01-05"); names(r.Done) != "sau" || len(r.Open)+len(r.Doing) != 0 {
			t.Errorf("%s: %+v", zone, r)
		}
	}
}

func TestEachTaskStandsOnce(t *testing.T) {
	d := open(t, reader(says(found{Words: "đọc tài liệu", Title: "Đọc tài liệu", Soon: "today"})))
	d.now = at(1, 9, 0)
	d.add("đọc tài liệu")
	d.sort() // a guess for a day that will have passed
	d.now = at(4, 9, 0)
	doing, late, back := d.add1("đang làm", "normal", "2027-01-05", ""), d.add1("đang làm mà trễ", "high", "2027-01-02", ""), d.add1("mở lại", "normal", "", "")
	d.add1("chưa làm", "low", "", "")
	d.add1("gấp", "urgent", "", "")
	d.add1("trễ giờ", "normal", "2027-01-04", "15:00")
	done := d.add1("xong", "normal", "2027-01-02", "")
	for _, id := range []int64{doing, late} {
		d.move(id, "doing")
	}
	d.move(back, "done")
	d.move(back, "doing")
	d.move(done, "done")
	d.now = at(4, 17, 30)
	d.write("2027-01-04", nil)
	for _, when := range []time.Time{d.now, at(6, 9, 0)} { // the same later on
		d.now = when
		r := d.report("2027-01-04")
		want(t, strings.Join([]string{names(r.Done), names(r.Doing), names(r.Late), names(r.Open), names(r.Tomorrow)}, "\n"),
			"xong\nđang làm, mở lại\nđang làm mà trễ, trễ giờ\ngấp, Đọc tài liệu, chưa làm\ngấp, đang làm mà trễ, Đọc tài liệu, trễ giờ, đang làm")
		if r.Late[0].Reason != "Quá hạn 2 ngày" || r.Doing[0].Reason != "Hạn ngày mai" || r.Open[1].Reason != "" || r.Done[0].Reason != "Xong lúc 09:00" {
			t.Errorf("%+v", r)
		}
	}
}

func TestTheModelSeesOnlyWhatIsDone(t *testing.T) {
	d := open(t, nil)
	m := reader("Bạn đã gửi báo giá và gọi kho.")
	first, second := d.create("Gửi báo giá"), d.create("Gọi kho")
	d.create("Ký hợp đồng mật")
	d.move(first, "done")
	d.write("2027-01-04", m)
	if len(m.Asked) != 0 {
		t.Error("one task needs no summary")
	}
	d.move(second, "done")
	d.write("2027-01-04", m)
	if len(m.Asked) != 1 {
		t.Fatal(len(m.Asked))
	}
	all := m.Asked[0].Messages[0].Content + m.Asked[0].Messages[1].Content
	if strings.Contains(all, "mật") || !strings.Contains(all, "Gửi báo giá") || !strings.Contains(all, "Gọi kho") {
		t.Error(all)
	}
	if got := d.report("2027-01-04").Overview; got != "Bạn đã gửi báo giá và gọi kho." {
		t.Error(got)
	}
}

func TestFiguresInTheOverviewGo(t *testing.T) {
	for said, want := range map[string]string{
		"Bạn đã xong 9 việc. Báo giá đã được gửi.":          "Báo giá đã được gửi.",
		"Hôm nay bạn hoàn thành hai việc. Kho đã được gọi.": "Kho đã được gọi.",
		"Mười lăm công việc đã xong! Kho đã được gọi.":      "Kho đã được gọi.",
		"You finished three tasks. The quote is sent.":      "The quote is sent.",
		"Câu một.\nCâu hai. Câu ba. Câu bốn.":               "Câu một. Câu hai. Câu ba.",
		"Một ngày thuận lợi, báo giá đã gửi":                "Một ngày thuận lợi, báo giá đã gửi.",
		"Bạn đã xong 2 việc.":                               "",
	} {
		d := open(t, nil)
		d.move(d.create("Gửi báo giá"), "done")
		d.move(d.create("Gọi kho"), "done")
		d.write("2027-01-04", reader(said))
		if got := d.report("2027-01-04").Overview; got != want {
			t.Errorf("%q: %q, want %q", said, got, want)
		}
	}
}

func TestAReportWithoutAModel(t *testing.T) {
	d := open(t, nil)
	d.move(d.create("Gửi báo giá"), "done")
	d.move(d.create("Gọi kho"), "done")
	if v := d.view(); v.ReportDay != "" {
		t.Error(v.ReportDay)
	}
	d.write("2027-01-04", none{})
	if v := d.view(); v.ReportDay != "2027-01-04" {
		t.Errorf("%q", v.ReportDay)
	}
	if r := d.report("2027-01-04"); r.Overview != "" || len(r.Done) != 2 || !r.MadeAt.Equal(monday) {
		t.Errorf("%+v", r)
	}
	if v := d.view(); v.ReportDay != "2027-01-04" {
		t.Error("it was read by the page, which may be hidden:", v.ReportDay)
	}
	d.must(d.See(t.Context(), "2027-01-04"))
	if v := d.view(); v.ReportDay != "" {
		t.Error("it was looked at", v.ReportDay)
	}

	ctx, stop := context.WithCancel(t.Context())
	m := reader("")
	m.Reply = func(llm.Request) (string, error) { stop(); return "", ctx.Err() }
	d.now = d.now.AddDate(0, 0, 1)
	d.move(d.create("a"), "done")
	d.move(d.create("b"), "done")
	if err := d.Write(ctx, "2027-01-05", m); !errors.Is(err, context.Canceled) {
		t.Error(err)
	}
	if _, err := d.Report(t.Context(), "2027-01-05"); !errors.Is(err, daily.ErrGone) {
		t.Error("it was stopped, so there is no report:", err)
	}
	for _, day := range []string{"", "2027-02-30", "2027-01-06"} {
		if err := d.Write(t.Context(), day, nil); !errors.Is(err, daily.ErrDay) {
			t.Errorf("%q: %v", day, err)
		}
	}
	d.write("2027-01-05", nil)
	if days, err := d.Days(t.Context()); err != nil || !slices.Equal(days, []string{"2027-01-05", "2027-01-04"}) {
		t.Error(days, err)
	}
}

func TestTextToCopy(t *testing.T) {
	d := open(t, nil)
	sent, called := d.add1("Gửi báo giá", "urgent", "", ""), d.add1("Gọi kho", "normal", "", "")
	d.move(sent, "done")
	d.move(called, "done")
	d.move(d.add1("Sửa slide", "high", "2027-01-05", ""), "doing")
	d.add1("Nộp thuế", "normal", "2027-01-02", "")
	d.write("2027-01-04", reader("Báo giá đã được gửi."))
	want(t, d.report("2027-01-04").Text(), `Báo cáo công việc thứ Hai 04/01/2027

Báo giá đã được gửi.

Đã xong (2)
- Gửi báo giá – Gấp
- Gọi kho

Đang làm (1)
- Sửa slide – Cao – Hạn ngày mai

Quá hạn (1)
- Nộp thuế – Quá hạn 2 ngày

Nên làm ngày mai
- Sửa slide
- Nộp thuế
`)
	lang.Set(lang.English)
	defer lang.Set("vi")
	want(t, d.report("2027-01-04").Text(), `Work report for Monday 4 Jan 2027

Báo giá đã được gửi.

Done (2)
- Gửi báo giá – Urgent
- Gọi kho

In progress (1)
- Sửa slide – High – Due tomorrow

Overdue (1)
- Nộp thuế – 2 days overdue

For tomorrow
- Sửa slide
- Nộp thuế
`)
}

func TestWhatIsOldGoes(t *testing.T) {
	d := open(t, nil)
	d.add("gọi kho")
	d.sort()
	d.move(1, "done")
	d.create("còn mở")
	d.write("2027-01-04", nil)
	d.now = d.now.AddDate(0, 0, 365)
	d.must(d.Clean(t.Context()))
	if n := d.count("daily_task") + d.count("daily_note") + d.count("daily_report"); n != 4 {
		t.Error("it went a day too early:", n)
	}
	d.now = d.now.AddDate(0, 0, 1)
	d.add("vẫn chờ")
	d.must(d.Clean(t.Context()))
	if d.list() != "còn mở normal todo" || d.count("daily_note") != 1 || d.count("daily_report") != 0 {
		t.Error(d.list(), d.count("daily_note"), d.count("daily_report"))
	}
}
