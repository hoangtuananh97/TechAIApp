package daily_test

import (
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"localai/internal/daily"
	"localai/internal/llm"
	"localai/internal/storage"
)

type desk struct {
	*daily.Desk
	now time.Time
	t   *testing.T
	db  *sql.DB
	dir string
}

func open(t *testing.T, model llm.Source) *desk {
	t.Helper()
	d := &desk{now: monday, t: t, dir: t.TempDir()}
	d.start(model)
	return d
}

// start opens the data, also once more as after a restart.
func (d *desk) start(model llm.Source) {
	d.t.Helper()
	s, err := storage.Open(d.t.Context(), d.dir)
	if err != nil {
		d.t.Fatal(err)
	}
	d.t.Cleanup(func() { s.Close() })
	d.db = s.DB
	d.Desk = daily.New(s.DB, daily.Options{Now: func() time.Time { return d.now }, Model: model, KeepDays: func() int { return 365 }})
}

func (d *desk) must(err error) {
	d.t.Helper()
	if err != nil {
		d.t.Fatal(err)
	}
}

func (d *desk) count(table string) (n int) {
	d.t.Helper()
	d.must(d.db.QueryRow(`SELECT count(*) FROM ` + table).Scan(&n))
	return n
}

func (d *desk) view() daily.View {
	d.t.Helper()
	v, err := d.View(d.t.Context())
	d.must(err)
	return v
}

func (d *desk) create(title string) int64 {
	d.t.Helper()
	id, err := d.Create(d.t.Context(), daily.Edit{Title: title})
	d.must(err)
	return id
}

func (d *desk) task(id int64) daily.Task {
	d.t.Helper()
	for _, x := range d.view().Tasks {
		if x.ID == id {
			return x
		}
	}
	d.t.Fatalf("there is no task %d", id)
	return daily.Task{}
}

func TestWhatWasSaidIsKeptAtOnce(t *testing.T) {
	d := open(t, nil)
	id, err := d.Add(t.Context(), "  Mai gửi báo giá, sửa slide\n")
	d.must(err)
	d.start(nil)
	if v := d.view(); len(v.Tasks) != 0 || len(v.Notes) != 1 || v.Notes[0] != (daily.Note{ID: id, Text: "Mai gửi báo giá, sửa slide", State: "waiting"}) {
		t.Errorf("%+v", v)
	}
	for text, want := range map[string]error{
		"": daily.ErrEmpty, " \n\t": daily.ErrEmpty, strings.Repeat("ă", 4001): daily.ErrTooLong, strings.Repeat("việc\n\n", 31): daily.ErrTooMany,
	} {
		if _, err := d.Add(t.Context(), text); !errors.Is(err, want) {
			t.Errorf("%.20q: %v, want %v", text, err, want)
		}
	}
	for _, text := range []string{strings.Repeat("ă", 4000), strings.Repeat("việc\n\n", 30)} {
		if _, err := d.Add(t.Context(), text); err != nil {
			t.Errorf("%.20q: %v", text, err)
		}
	}
}

func TestOneTaskIsAddedWithoutAModel(t *testing.T) {
	d := open(t, nil)
	id, err := d.Create(t.Context(), daily.Edit{Title: " Ký hợp đồng ", Kind: "paperwork", Level: "high", Day: "2027-01-05", Time: "10:30"})
	d.must(err)
	got := d.task(id)
	if got.Title != "Ký hợp đồng" || got.Kind != "paperwork" || got.Level != "high" || got.Day != "2027-01-05" || got.Time != "10:30" || got.DueBy != "person" || got.State != "todo" || got.Note != 0 || !got.CreatedAt.Equal(monday) {
		t.Errorf("%+v", got)
	}
	if n := d.count("daily_note"); n != 0 {
		t.Error("notes:", n)
	}
	if got := d.task(d.create("Gọi kho")); got.Level != "normal" || got.Kind != "other" || got.Day != "" || got.DueBy != "" {
		t.Errorf("%+v", got)
	}
}

func TestChangingATask(t *testing.T) {
	d := open(t, nil)
	id := d.create("Gọi kho")
	good := daily.Edit{ID: id, Title: "Gọi kho Hà Nội", Kind: "contact", Level: "low", Day: "2027-01-06"}
	d.must(d.Save(t.Context(), good))
	if got := d.task(id); got.Title != good.Title || got.Kind != "contact" || got.Level != "low" || got.Day != "2027-01-06" || got.DueBy != "person" {
		t.Errorf("%+v", got)
	}
	for _, c := range []struct {
		change func(*daily.Edit)
		want   error
	}{
		{func(e *daily.Edit) { e.ID = 99 }, daily.ErrGone}, {func(e *daily.Edit) { e.Title = " " }, daily.ErrEmpty}, {func(e *daily.Edit) { e.Title = strings.Repeat("a", 301) }, daily.ErrTooLong},
		{func(e *daily.Edit) { e.Day = "2027-02-30" }, daily.ErrDay}, {func(e *daily.Edit) { e.Time = "25:00" }, daily.ErrDay}, {func(e *daily.Edit) { e.Day, e.Time = "", "10:00" }, daily.ErrDay},
		{func(e *daily.Edit) { e.Level = "huge" }, daily.ErrLevel}, {func(e *daily.Edit) { e.Kind = "party" }, daily.ErrKind},
	} {
		bad := good
		c.change(&bad)
		if err := d.Save(t.Context(), bad); !errors.Is(err, c.want) {
			t.Errorf("%+v: %v, want %v", bad, err, c.want)
		}
	}
	d.must(d.Rank(t.Context(), id, "urgent"))
	if got := d.task(id); got.Level != "urgent" || got.Title != good.Title || got.Day != good.Day || got.Kind != good.Kind {
		t.Errorf("%+v", got)
	}
	if err := d.Rank(t.Context(), id, "huge"); !errors.Is(err, daily.ErrLevel) {
		t.Error(err)
	}
	if err := d.Rank(t.Context(), 99, "low"); !errors.Is(err, daily.ErrGone) {
		t.Error(err)
	}
}

func TestMovingATask(t *testing.T) {
	d := open(t, nil)
	id := d.create("Gọi kho")
	step := func(state string, started, done *time.Time) {
		t.Helper()
		d.must(d.Move(t.Context(), id, state))
		got := d.task(id)
		if got.State != state || !same(got.StartedAt, started) || !same(got.DoneAt, done) {
			t.Errorf("%s: %+v", state, got)
		}
	}
	first := d.now
	step("doing", &first, nil)
	d.now = d.now.Add(time.Hour)
	step("doing", &first, nil)
	second := d.now
	step("done", &first, &second)
	d.now = d.now.Add(time.Hour)
	step("done", &first, &second)
	step("doing", &first, nil)
	step("todo", nil, nil)
	third := d.now
	step("done", nil, &third)
	if err := d.Move(t.Context(), id, "lost"); !errors.Is(err, daily.ErrState) {
		t.Error(err)
	}
	if err := d.Move(t.Context(), 99, "done"); !errors.Is(err, daily.ErrGone) {
		t.Error(err)
	}
}

func same(a, b *time.Time) bool { return a == nil && b == nil || a != nil && b != nil && a.Equal(*b) }

func TestWhatIsNotDoneStaysForTheNextDay(t *testing.T) {
	d := open(t, nil)
	done, doing := d.create("xong"), d.create("đang làm")
	d.create("chưa làm")
	d.must(d.Move(t.Context(), done, "done"))
	d.must(d.Move(t.Context(), doing, "doing"))
	if n := len(d.view().Tasks); n != 3 {
		t.Error(n)
	}
	d.now = d.now.AddDate(0, 0, 1)
	v := d.view()
	if len(v.Tasks) != 2 || v.Tasks[0].State == "done" || v.Tasks[1].State == "done" {
		t.Errorf("%+v", v.Tasks)
	}
	if got := d.task(doing).State; got != "doing" {
		t.Error(got)
	}
}

func TestDroppingATask(t *testing.T) {
	d := open(t, nil)
	id := d.create("Gọi kho")
	d.must(d.Drop(t.Context(), id))
	if n := d.count("daily_task"); n != 0 {
		t.Error(n)
	}
	if err := d.Drop(t.Context(), id); !errors.Is(err, daily.ErrGone) {
		t.Error(err)
	}
}
