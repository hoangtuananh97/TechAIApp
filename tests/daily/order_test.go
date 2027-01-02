package daily_test

import (
	"strings"
	"testing"
	"time"

	"localai/internal/daily"
	"localai/internal/lang"
)

func TestTheGroupAndTheReasonOfATask(t *testing.T) {
	for _, c := range []struct {
		name, level, day, hour, by string
		group, reason              string
	}{
		{"two days late", "normal", "2027-01-02", "", "said", "now", "Quá hạn 2 ngày"},
		{"late since yesterday", "low", "2027-01-03", "", "person", "now", "Quá hạn từ hôm qua"},
		{"late since this morning", "normal", "2027-01-04", "08:00", "said", "now", "Quá hạn từ 08:00"},
		{"today", "normal", "2027-01-04", "15:00", "said", "now", "Hạn hôm nay 15:00"},
		{"today without an hour", "low", "2027-01-04", "", "said", "now", "Hạn hôm nay"},
		{"important in two days", "high", "2027-01-06", "", "said", "now", "Hạn thứ Tư 06/01"},
		{"in two days", "normal", "2027-01-06", "10:00", "said", "next", "Hạn thứ Tư 06/01 10:00"},
		{"tomorrow", "normal", "2027-01-05", "", "said", "next", "Hạn ngày mai"},
		{"in a week", "normal", "2027-01-11", "", "said", "next", "Hạn thứ Hai 11/01"},
		{"later than a week", "high", "2027-01-12", "", "said", "later", "Hạn thứ Ba 12/01"},
		{"important", "high", "", "", "", "next", ""},
		{"urgent", "urgent", "", "", "", "now", ""},
		{"urgent and far away", "urgent", "2027-02-12", "", "said", "now", "Hạn thứ Sáu 12/02"},
		{"nothing said", "normal", "", "", "", "later", ""},
		{"a guess", "normal", "2027-01-08", "", "ai", "next", "AI gợi ý: thứ Sáu 08/01"},
		{"a guess for today", "normal", "2027-01-04", "", "ai", "now", "AI gợi ý: hôm nay"},
		{"a guess that has passed", "normal", "2027-01-01", "", "ai", "now", "Nên làm sớm"},
	} {
		got := daily.Order([]daily.Task{{State: "todo", Level: c.level, Day: c.day, Time: c.hour, DueBy: c.by}}, monday)[0]
		if late := strings.HasPrefix(c.reason, "Quá hạn"); got.Late != late { // what was only a guess is never late
			t.Errorf("%s: late is %v", c.name, got.Late)
		}
		if got.Group != c.group || got.Reason != c.reason {
			t.Errorf("%s: %s %q, want %s %q", c.name, got.Group, got.Reason, c.group, c.reason)
		}
	}
	lang.Set(lang.English)
	defer lang.Set("vi")
	got := daily.Order([]daily.Task{{State: "todo", Level: "normal", Day: "2027-01-02"}}, monday)[0]
	if got.Reason != "2 days overdue" {
		t.Error(got.Reason)
	}
}

func TestWhatComesFirst(t *testing.T) {
	task := func(id int64, title, level, day, hour string) daily.Task {
		return daily.Task{ID: id, Title: title, State: "todo", Level: level, Day: day, Time: hour, CreatedAt: monday.Add(time.Duration(id) * time.Minute)}
	}
	done := func(title string, at time.Time) daily.Task {
		return daily.Task{Title: title, State: "done", Level: "normal", DoneAt: &at}
	}
	list := []daily.Task{
		done("done first", monday.Add(-time.Hour)), done("done last", monday),
		task(1, "later", "normal", "", ""), task(2, "late", "normal", "2027-01-02", ""), task(3, "high evening", "high", "2027-01-04", "17:00"),
		task(4, "high noon", "high", "2027-01-04", "12:00"), task(5, "high any time", "high", "2027-01-04", ""), task(6, "urgent", "urgent", "", ""),
		task(8, "entered second", "normal", "2027-01-06", ""), task(7, "entered first", "normal", "2027-01-06", ""), task(9, "high without a day", "high", "", ""),
	}
	var got []string
	for _, x := range daily.Order(list, monday) {
		got = append(got, x.Title)
	}
	want := "urgent, high noon, high evening, high any time, late, high without a day, entered first, entered second, later, done last, done first"
	if s := strings.Join(got, ", "); s != want {
		t.Errorf("%s\nwant %s", s, want)
	}
	if list[0].Title != "done first" {
		t.Error("the list that was given is in another order now")
	}
}
