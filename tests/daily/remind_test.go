package daily_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"localai/internal/daily"
	"localai/internal/lang"
)

// told are the titles of what is to be told now.
func (d *desk) told() string {
	d.t.Helper()
	list, err := d.Notices(d.t.Context(), "08:30", 15*time.Minute)
	d.must(err)
	var out []string
	for _, n := range list {
		if n.ID == "" {
			d.t.Error("a notice without an id")
		}
		out = append(out, n.Title)
	}
	return strings.Join(out, ", ")
}

func (d *desk) tells(why, want string) {
	d.t.Helper()
	if got := d.told(); got != want {
		d.t.Errorf("%s: %q, want %q", why, got, want)
	}
}

// guess makes the day of a task one that the model thought of.
func (d *desk) guess(id int64) {
	d.t.Helper()
	_, err := d.db.Exec(`UPDATE daily_task SET due_by = 'ai' WHERE id = ?`, id)
	d.must(err)
}

func TestRemindingOfAnHour(t *testing.T) {
	d := open(t, nil)
	d.now = at(4, 13, 0)
	id := d.add1("Gửi báo giá", daily.Normal, "2027-01-04", "15:00")
	d.add1("Gọi kho", daily.Urgent, "2027-01-04", "") // no hour
	d.now = at(4, 14, 44)
	d.tells("a minute too early", "")
	d.now = at(4, 14, 45)
	d.tells("a quarter of an hour before", "15:00 Gửi báo giá")
	d.now = at(4, 14, 46)
	d.tells("once more", "")
	d.must(d.Save(t.Context(), daily.Edit{ID: id, Title: "Gửi báo giá", Day: "2027-01-04", Time: "16:00"}))
	d.tells("at another hour", "")
	d.now = at(4, 15, 45)
	d.tells("a quarter of an hour before the other hour", "16:00 Gửi báo giá")
}

func TestRemindingAfterTheComputerSlept(t *testing.T) {
	for minute, want := range map[int]string{59: "15:00 Gửi báo giá", 60: "", 61: ""} {
		d := open(t, nil)
		d.now = at(4, 13, 0)
		d.add1("Gửi báo giá", daily.Normal, "2027-01-04", "15:00")
		d.now = at(4, 15, minute)
		d.tells("late by "+d.now.Format("15:04"), want)
	}
}

func TestNoReminderOf(t *testing.T) {
	d := open(t, nil)
	d.now = at(4, 13, 0)
	d.move(d.add1("việc đã xong", daily.Normal, "2027-01-04", "15:00"), daily.Done)
	d.guess(d.add1("giờ AI nghĩ ra", daily.Normal, "2027-01-04", "15:00"))
	d.now = at(4, 14, 50)
	d.tells("what is done or only an idea", "")
}

func TestTheMorning(t *testing.T) {
	d := open(t, nil)
	d.now = at(3, 13, 0)
	d.create("Dọn kho") // for later
	d.now = at(4, 8, 30)
	d.tells("nothing comes first", "")
	first := d.add1("Gọi kho", daily.Urgent, "", "")
	d.tells("a task added after the morning was looked at", "")
	d.now = at(5, 8, 29)
	d.tells("too early", "")
	d.now = at(5, 8, 31)
	d.tells("one comes first", "Hôm nay bạn có 1 việc cần làm trước")
	d.tells("once a day", "")
	d.add1("Nộp thuế", daily.Urgent, "", "")
	d.now = at(6, 9, 29)
	d.tells("less than an hour late", "Hôm nay bạn có 2 việc cần làm trước")
	d.now = at(7, 9, 30)
	d.tells("the morning is over", "")
	lang.Set(lang.English)
	defer lang.Set(lang.Vietnamese)
	d.move(first, daily.Done)
	d.now = at(8, 8, 30)
	d.tells("in English", "You have 1 task to do first today")
}

func TestTellingOfAReport(t *testing.T) {
	d := open(t, nil)
	d.now = at(4, 9, 31)
	d.move(d.create("Gọi kho"), daily.Done)
	d.now = at(4, 17, 30)
	d.tells("before it is written", "")
	d.write("2027-01-04", nil)
	d.tells("just written", "Báo cáo hôm nay đã sẵn sàng")
	d.tells("once more", "")

	d.now = at(5, 9, 31)
	d.move(d.create("Sửa slide"), daily.Done)
	d.now = at(6, 9, 31)
	d.write("2027-01-05", nil)
	d.tells("that of yesterday", "Báo cáo thứ Ba 05/01 đã sẵn sàng")

	d.move(d.create("Họp"), daily.Done)
	d.now = at(6, 17, 30)
	d.write("2027-01-06", nil)
	d.must(d.See(t.Context(), "2027-01-06"))
	d.tells("the person looked at it already", "")
}

func TestANoticeKnowsWhatItOpens(t *testing.T) {
	d := open(t, nil)
	d.now = at(4, 9, 31)
	d.move(d.create("Gọi kho"), daily.Done)
	d.add1("Họp", daily.Normal, "2027-01-04", "10:00")
	d.now = at(4, 9, 50)
	d.write("2027-01-04", nil)
	list, err := d.Notices(t.Context(), "08:30", 15*time.Minute)
	d.must(err)
	var opens []string
	for _, n := range list {
		opens = append(opens, daily.Opens(n.ID))
	}
	if !slices.Equal(opens, []string{"", "2027-01-04"}) {
		t.Errorf("%q", opens)
	}
	for _, id := range []string{"", "report", "report ../x", "report 2027-13-40", "task 1 2027-01-04"} {
		if got := daily.Opens(id); got != "" {
			t.Errorf("%q opens %q", id, got)
		}
	}
}

func TestWhatWasToldIsForgottenWithTheRest(t *testing.T) {
	d := open(t, nil)
	d.now = at(4, 14, 50)
	d.add1("Gửi báo giá", daily.Normal, "2027-01-04", "15:00")
	d.told()
	d.now = d.now.AddDate(2, 0, 0)
	d.must(d.Clean(t.Context()))
	if n := d.count("daily_told"); n != 0 {
		t.Errorf("%d are left", n)
	}
}
