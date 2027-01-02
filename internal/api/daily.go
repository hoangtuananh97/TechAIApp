package api

import (
	"context"
	"strconv"
	"time"

	"localai/internal/clock"
	"localai/internal/daily"
	"localai/internal/llm"
)

const (
	firstDaily = 20 * time.Second // after the start, when the app has done its own work
	nextDaily  = time.Minute
	mostBehind = 8 // reports written at once after the app was closed for some days
)

// DailyService keeps the work of the person in order. Event: daily.changed when there is something else to show.
type DailyService struct{ core *Core }

func NewDailyService(c *Core) *DailyService { return &DailyService{c} }

func (c *Core) openDaily() {
	c.daily = daily.New(c.store.DB, daily.Options{Now: clock.Now, Model: c.first(), KeepDays: func() int { return c.settings.Int("daily.keep_days") }})
	go c.followDaily()
	go c.followNotices()
}

// followDaily does by itself what is due, however long the computer slept.
func (c *Core) followDaily() {
	wait := time.NewTimer(firstDaily)
	defer wait.Stop()
	for {
		select {
		case <-c.listening.Done():
			return
		case <-wait.C:
		}
		c.dueDaily()
		c.newDay(clock.Now())
		wait.Reset(nextDaily)
	}
}

// newDay tells the page when another day has begun, because yesterday's work looks different then. Only followDaily calls it.
func (c *Core) newDay(now time.Time) {
	day := now.Format(time.DateOnly)
	if c.dailyDay != "" && c.dailyDay != day {
		c.emit("daily.changed", nil)
	}
	c.dailyDay = day
}

// followNotices reminds on its own, because the work of followDaily may wait for a model.
func (c *Core) followNotices() {
	every := time.NewTicker(nextDaily)
	defer every.Stop()
	for {
		select {
		case <-c.listening.Done():
			return
		case <-every.C:
			c.remindDaily()
		}
	}
}

// remindDaily tells through the system what is due, when the person wants that.
func (c *Core) remindDaily() {
	c.atDesk(func(ctx context.Context) {
		if c.System == nil || !c.settings.Bool("daily.notify") {
			return
		}
		list, err := c.daily.Notices(ctx, c.settings.String("daily.morning_at"), time.Duration(c.settings.Int("daily.notify_before"))*time.Minute)
		if err != nil {
			return // it is tried again
		}
		for _, n := range list {
			if c.System.Notify(n.ID, n.Title, n.Text) != nil {
				c.log.Fail("daily.notify")
			}
		}
	})
}

// DailyOpen says what a click on a notification opens.
type DailyOpen struct {
	Report string `json:"report"` // a day, or empty for the tasks
}

// Noticed is told which notification the person clicked.
func (c *Core) Noticed(id string) { c.emit("daily.open", DailyOpen{daily.Opens(id)}) }

// atDesk runs f when the data is open, and ends it before the data goes away.
func (c *Core) atDesk(f func(ctx context.Context)) {
	if !c.use.TryRLock() {
		return
	}
	defer c.use.RUnlock()
	if c.problem() != nil {
		return
	}
	ctx, stop := c.during(context.Background(), &c.dailyLife)
	defer stop()
	f(ctx)
}

// dueDaily sorts what still waits, deletes what is old and writes the reports that are missing.
func (c *Core) dueDaily() {
	c.atDesk(func(ctx context.Context) {
		c.sortDaily(ctx)
		if c.daily.Clean(ctx) != nil || !c.settings.Bool("daily.auto_report") {
			return
		}
		by := c.behind.After(llm.Rested(c.Models, c.breath)) // nobody waits for it
		for range mostBehind {
			day, err := c.daily.Missing(ctx, c.settings.String("daily.report_at"))
			if err != nil || day == "" || c.daily.Write(ctx, day, by) != nil {
				return // it is tried again
			}
			c.emit("daily.changed", nil)
		}
	})
}

func (c *Core) sortDaily(ctx context.Context) {
	if changed, _ := c.daily.Sort(ctx); changed { // what failed still waits and is tried again
		c.emit("daily.changed", nil)
	}
}

// sortSoon sorts what was just said, while the page goes on.
func (c *Core) sortSoon() { go c.atDesk(c.sortDaily) }

func rearranged[T any](s *DailyService, call string, f func() (T, error)) Result[T] {
	r := with(s.core, call, f)
	if r.OK {
		s.core.emit("daily.changed", nil)
	}
	return r
}

func (s *DailyService) change(call string, f func() error) Result[bool] {
	return rearranged(s, call, func() (bool, error) { err := f(); return err == nil, err })
}

// View returns the tasks that are not done and those done today, in order.
func (s *DailyService) View(ctx context.Context) Result[daily.View] {
	return with(s.core, "View", func() (daily.View, error) { return s.core.daily.View(ctx) })
}

// Add keeps what the person said or typed and returns at once. The tasks in it come with daily.changed.
func (s *DailyService) Add(ctx context.Context, text string) Result[int64] {
	r := rearranged(s, "Add", func() (int64, error) { return s.core.daily.Add(ctx, text) })
	if r.OK {
		s.core.sortSoon()
	}
	return r
}

// Create adds one task just as the person filled it in.
func (s *DailyService) Create(ctx context.Context, e daily.Edit) Result[int64] {
	return rearranged(s, "Create", func() (int64, error) { return s.core.daily.Create(ctx, e) })
}

// Save changes a task.
func (s *DailyService) Save(ctx context.Context, e daily.Edit) Result[bool] {
	return s.change("Save", func() error { return s.core.daily.Save(ctx, e) })
}

// Accept keeps the day that the model had an idea of.
func (s *DailyService) Accept(ctx context.Context, task int64) Result[bool] {
	return s.change("Accept", func() error { return s.core.daily.Accept(ctx, task) })
}

// Move puts a task into another state: todo, doing or done.
func (s *DailyService) Move(ctx context.Context, task int64, state string) Result[bool] {
	return s.change("Move", func() error { return s.core.daily.Move(ctx, task, state) })
}

// Rank changes the priority of a task: urgent, high, normal or low.
func (s *DailyService) Rank(ctx context.Context, task int64, level string) Result[bool] {
	return s.change("Rank", func() error { return s.core.daily.Rank(ctx, task, level) })
}

// Drop deletes a task.
func (s *DailyService) Drop(ctx context.Context, task int64) Result[bool] {
	return s.change("Drop", func() error { return s.core.daily.Drop(ctx, task) })
}

// Again lets the model try a note that none could read.
func (s *DailyService) Again(ctx context.Context, note int64) Result[bool] {
	r := s.change("Again", func() error { return s.core.daily.Again(ctx, note) })
	if r.OK {
		s.core.sortSoon()
	}
	return r
}

// Days returns the days with a report, the newest first.
func (s *DailyService) Days(ctx context.Context) Result[[]string] {
	return with(s.core, "Days", func() ([]string, error) { return s.core.daily.Days(ctx) })
}

// Report returns the report of a day.
func (s *DailyService) Report(ctx context.Context, day string) Result[daily.Report] {
	return with(s.core, "Report", func() (daily.Report, error) { return s.core.daily.Report(ctx, day) })
}

// See notes that the person looked at the report of a day. A page in a closed window has shown it to nobody.
func (s *DailyService) See(ctx context.Context, day string) Result[bool] {
	return s.change("See", func() error { return s.core.daily.See(ctx, day) })
}

// Write writes the report of a day now, also once more. Cancelling the call stops it.
func (s *DailyService) Write(ctx context.Context, day string) Result[bool] {
	return s.change("Write", func() error {
		ctx, stop := s.core.during(ctx, &s.core.dailyLife)
		defer stop()
		return s.core.daily.Write(ctx, day, s.core.first())
	})
}

// Text returns the report of a day as plain text, to paste into a message.
func (s *DailyService) Text(ctx context.Context, day string) Result[string] {
	return with(s.core, "Text", func() (string, error) {
		r, err := s.core.daily.Report(ctx, day)
		return r.Text(), err
	})
}

// What NoticeState may say. Refused: the system does not let the app show any.
const (
	noticesOn          = "on"
	noticesOff         = "off"
	noticesRefused     = "refused"
	noticesUnavailable = "unavailable"
)

// NoticeState says whether the system reminds the person. It never asks them.
func (s *DailyService) NoticeState(context.Context) Result[string] {
	return with(s.core, "NoticeState", func() (string, error) {
		switch {
		case !s.core.System.CanNotify():
			return noticesUnavailable, nil
		case !s.core.settings.Bool("daily.notify"):
			return noticesOff, nil
		}
		if may, err := s.core.System.MayNotify(); err != nil || !may {
			return noticesRefused, nil
		}
		return noticesOn, nil
	})
}

// SwitchNotices turns the reminders of the system on or off and returns the state afterwards. Only here the system may ask the person.
func (s *DailyService) SwitchNotices(ctx context.Context, on bool) Result[string] {
	state := noticesOff
	if on {
		if r := with(s.core, "SwitchNotices", func() (bool, error) { return s.core.System.CanNotify(), nil }); !r.OK {
			return Result[string]{Error: r.Error}
		} else if !r.Data {
			return Result[string]{OK: true, Data: noticesUnavailable}
		}
		state = noticesOn
		if may, err := s.core.System.AskNotify(); err != nil || !may { // outside with: the person may take minutes to answer
			state = noticesRefused
		}
	}
	return with(s.core, "SwitchNotices", func() (string, error) {
		return state, s.core.settings.Set(ctx, "daily.notify", strconv.AppendBool(nil, state == noticesOn))
	})
}
