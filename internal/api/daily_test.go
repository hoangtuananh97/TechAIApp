package api

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"localai/internal/daily"
	"localai/internal/llm"
	"localai/internal/llm/llmtest"
)

// listener is a desktop that several goroutines tell something.
type listener struct {
	desktop
	told   chan string
	report string // the one to open
}

func (l *listener) Emit(name string, data any) {
	if open, ok := data.(DailyOpen); ok {
		l.report = open.Report
	}
	if strings.HasPrefix(name, "daily.") {
		l.told <- name
	}
}

// next waits for the next event.
func (l *listener) next(t *testing.T) string {
	t.Helper()
	select {
	case name := <-l.told:
		return name
	case <-time.After(10 * time.Second):
		t.Fatal("nothing was told")
		return ""
	}
}

func withDaily(t *testing.T, now time.Time) (*Core, *DailyService, *listener, *llmtest.Model) {
	t.Helper()
	d := &listener{desktop: desktop{quit: make(chan struct{})}, told: make(chan string, 100)}
	m := &llmtest.Model{Size: 20_000, Reply: func(llm.Request) (string, error) { return "", llm.ErrEngine }}
	c := New(filepath.Join(t.TempDir(), "LocalAI"))
	c.System, c.Models = d, m
	c.Open(t.Context())
	t.Cleanup(c.Close)
	if err := c.problem(); err != nil {
		t.Fatal(err)
	}
	c.daily = daily.New(c.store.DB, daily.Options{Now: func() time.Time { return now }, Model: c.first(), KeepDays: func() int { return 365 }})
	return c, NewDailyService(c), d, m
}

var evening = time.Date(2027, 1, 4, 18, 0, 0, 0, time.UTC)

func TestAddingWorkDoesNotWaitForTheModel(t *testing.T) {
	_, s, d, m := withDaily(t, evening)
	answer := make(chan string)
	m.Reply = func(llm.Request) (string, error) { return <-answer, nil }
	if r := s.Add(t.Context(), "gọi kho, sửa slide"); !r.OK || r.Data == 0 {
		t.Fatalf("%+v", r)
	}
	if got := d.next(t); got != "daily.changed" {
		t.Error(got)
	}
	if v := s.View(t.Context()); !v.OK || len(v.Data.Notes) != 1 || len(v.Data.Tasks) != 0 {
		t.Errorf("%+v", v)
	}
	answer <- `{"tasks":[{"words":"gọi kho","title":"Gọi kho","kind":"contact","when":"","soon":"none","level":"normal"},{"words":"sửa slide","title":"Sửa slide","kind":"document","when":"","soon":"none","level":"high"}]}`
	d.next(t)
	v := s.View(t.Context())
	if len(v.Data.Notes) != 0 || len(v.Data.Tasks) != 2 || v.Data.Tasks[0].Title != "Sửa slide" {
		t.Errorf("%+v", v.Data)
	}
}

func TestTheReportIsWrittenByItself(t *testing.T) {
	c, s, d, _ := withDaily(t, evening)
	if err := c.settings.Set(t.Context(), "daily.auto_report", []byte("false")); err != nil {
		t.Fatal(err)
	}
	if r := s.Create(t.Context(), daily.Edit{Title: "Gọi kho"}); !r.OK {
		t.Fatalf("%+v", r)
	}
	d.next(t)
	c.dueDaily()
	if r := s.Days(t.Context()); !r.OK || len(r.Data) != 0 || len(d.told) != 0 {
		t.Errorf("it was switched off: %+v", r)
	}
	if err := c.settings.Set(t.Context(), "daily.auto_report", []byte("true")); err != nil {
		t.Fatal(err)
	}
	c.dueDaily()
	c.dueDaily()
	if r := s.Days(t.Context()); len(r.Data) != 1 || r.Data[0] != "2027-01-04" || len(d.told) != 1 {
		t.Errorf("%+v, %d events", r, len(d.told))
	}
	if r := s.Report(t.Context(), "2027-01-04"); !r.OK || len(r.Data.Open) != 1 {
		t.Errorf("%+v", r)
	}
	if r := s.Text(t.Context(), "2027-01-04"); !r.OK || !strings.Contains(r.Data, "- Gọi kho") {
		t.Errorf("%+v", r)
	}
	if r := s.Write(t.Context(), "2027-01-04"); !r.OK {
		t.Errorf("%+v", r)
	}
}

func TestThePageLearnsOfANewDay(t *testing.T) {
	c, _, d, _ := withDaily(t, evening)
	for _, x := range []struct {
		at   time.Time
		told int
	}{{evening, 0}, {evening.Add(time.Hour), 0}, {evening.Add(8 * time.Hour), 1}, {evening.Add(9 * time.Hour), 1}} {
		if c.newDay(x.at); len(d.told) != x.told {
			t.Errorf("%s: %d events", x.at, len(d.told))
		}
	}
}

func TestWhatWaitsIsSortedLater(t *testing.T) {
	c, s, _, _ := withDaily(t, evening)
	if _, err := c.daily.Add(t.Context(), "gọi kho"); err != nil { // the app was closed right after this
		t.Fatal(err)
	}
	c.dueDaily()
	if v := s.View(t.Context()); len(v.Data.Tasks) != 1 {
		t.Errorf("%+v", v.Data)
	}
	if r := s.Again(t.Context(), v0(s, t)); !r.OK {
		t.Errorf("%+v", r)
	}
}

func v0(s *DailyService, t *testing.T) int64 { return s.View(t.Context()).Data.Notes[0].ID }

func TestDeletingAllDataDoesNotWaitForTheTasks(t *testing.T) {
	c, s, _, _ := withDaily(t, evening)
	asked := make(chan struct{})

	c.daily = daily.New(c.store.DB, daily.Options{Now: func() time.Time { return evening }, Model: stuck{asked}, KeepDays: func() int { return 365 }})
	if r := s.Add(t.Context(), "gọi kho"); !r.OK {
		t.Fatalf("%+v", r)
	}
	<-asked
	done := make(chan Result[DeleteReport])
	go func() { done <- NewPrivacyService(c).DeleteAllData() }()
	select {
	case r := <-done:
		if !r.OK {
			t.Errorf("%+v", r)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("it waits for the model")
	}
}

// stuck is a model that answers only when nobody wants it any more.
type stuck struct{ asked chan struct{} }

func (s stuck) Use(ctx context.Context, _ llm.Role) (llm.Model, func(), error) {
	close(s.asked)
	<-ctx.Done()
	return nil, nil, ctx.Err()
}

func TestTheWordsOfAnErrorAboutTasks(t *testing.T) {
	c, s, _, _ := withDaily(t, evening)
	id := s.Create(t.Context(), daily.Edit{Title: "ViecRieng"}).Data
	for want, r := range map[string]*Failure{
		"daily_empty": s.Add(t.Context(), " ").Error, "daily_long": s.Add(t.Context(), strings.Repeat("a", 4001)).Error, "daily_many": s.Add(t.Context(), strings.Repeat("a\n", 31)).Error,
		"daily_state": s.Move(t.Context(), id, "lost").Error, "daily_level": s.Rank(t.Context(), id, "huge").Error, "daily_gone": s.Drop(t.Context(), 99).Error,
		"daily_day": s.Save(t.Context(), daily.Edit{ID: id, Title: "ViecRieng", Day: "2027-02-30"}).Error,
	} {
		if r == nil || r.Code != want {
			t.Errorf("%+v, want %s", r, want)
		}
	}
	if r := s.Accept(t.Context(), id); !r.OK {
		t.Errorf("%+v", r)
	}
	logs, err := filepath.Glob(filepath.Join(c.store.Dir, "logs", "*"))
	if err != nil || len(logs) == 0 {
		t.Fatal(logs, err)
	}
	for _, p := range logs {
		if b, err := os.ReadFile(p); err != nil || strings.Contains(strings.ToLower(string(b)), "viecrieng") {
			t.Error("the log tells what the person works on", err)
		}
	}
}

func TestNothingIsToldByTheSystemUntilThePersonWantsIt(t *testing.T) {
	c, s, d, _ := withDaily(t, time.Date(2027, 1, 4, 14, 50, 0, 0, time.UTC))
	if r := s.Create(t.Context(), daily.Edit{Title: "Gửi báo giá", Day: "2027-01-04", Time: "15:00"}); !r.OK {
		t.Fatal(r.Error)
	}
	state := func(want string) {
		t.Helper()
		if r := s.NoticeState(t.Context()); !r.OK || r.Data != want {
			t.Errorf("%+v, want %q", r, want)
		}
	}
	d.can, d.allows = true, true
	state("off")
	c.remindDaily()
	if d.asked != 0 || len(d.notices) != 0 {
		t.Fatalf("asked %d times, told %q", d.asked, d.notices)
	}

	if r := s.SwitchNotices(t.Context(), true); !r.OK || r.Data != "on" || d.asked != 1 {
		t.Fatalf("%+v, asked %d times", r, d.asked)
	}
	state("on")
	c.remindDaily()
	c.remindDaily()
	if len(d.notices) != 1 || d.notices[0] != "15:00 Gửi báo giá" || d.asked != 1 {
		t.Errorf("asked %d times, told %q", d.asked, d.notices)
	}
	d.allowed = false // in the settings of the system
	state("refused")

	if r := s.SwitchNotices(t.Context(), false); !r.OK || r.Data != "off" || d.asked != 1 {
		t.Errorf("%+v, asked %d times", r, d.asked)
	}
	d.allows = false
	if r := s.SwitchNotices(t.Context(), true); !r.OK || r.Data != "refused" {
		t.Errorf("%+v", r)
	}
	state("off")
	d.can = false
	state("unavailable")
	if r := s.SwitchNotices(t.Context(), true); !r.OK || r.Data != "unavailable" || d.asked != 2 {
		t.Errorf("%+v, asked %d times", r, d.asked)
	}
}

func TestClickingANoticeOpensItsPage(t *testing.T) {
	c, _, d, _ := withDaily(t, evening)
	c.Noticed("report 2027-01-04")
	if got := d.next(t); got != "daily.open" || d.report != "2027-01-04" {
		t.Error(got, d.report)
	}
	c.Noticed("something else")
	if got := d.next(t); got != "daily.open" || d.report != "" {
		t.Error(got, d.report)
	}
}

// slow is a system whose question nobody answers yet.
type slow struct {
	*listener
	asks, answer chan struct{}
}

func (s slow) AskNotify() (bool, error) {
	close(s.asks)
	<-s.answer
	return true, nil
}

func TestTheQuestionOfTheSystemHoldsNothingUp(t *testing.T) {
	c, s, d, _ := withDaily(t, evening)
	d.can = true
	q := slow{d, make(chan struct{}), make(chan struct{})}
	c.System = q
	switched := make(chan Result[string])
	go func() { switched <- s.SwitchNotices(t.Context(), true) }()
	<-q.asks
	free := c.use.TryLock() // as when all data is deleted
	if free {
		c.use.Unlock()
	}
	close(q.answer)
	if r := <-switched; !free || !r.OK || r.Data != "on" {
		t.Errorf("free: %v, %+v", free, r)
	}
}

func TestAReportThatNobodyLookedAtIsTold(t *testing.T) {
	c, s, d, _ := withDaily(t, evening)
	d.can, d.allows = true, true
	s.SwitchNotices(t.Context(), true)
	s.Create(t.Context(), daily.Edit{Title: "Gọi kho"})
	c.dueDaily()
	if r := s.Report(t.Context(), "2027-01-04"); !r.OK { // the page is open in a window that is closed
		t.Fatalf("%+v", r)
	}
	c.remindDaily()
	if len(d.notices) != 1 || s.View(t.Context()).Data.ReportDay != "2027-01-04" {
		t.Errorf("%q", d.notices)
	}
	if r := s.See(t.Context(), "2027-01-04"); !r.OK || s.View(t.Context()).Data.ReportDay != "" {
		t.Errorf("%+v", r)
	}
}
