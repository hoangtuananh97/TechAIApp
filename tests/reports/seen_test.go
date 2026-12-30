package reports_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"localai/internal/llm/llmtest"
	"localai/internal/report"
	"localai/internal/reports"
	"localai/internal/storage"
)

type clock struct{ at time.Time }

func (c *clock) now() time.Time { c.at = c.at.Add(time.Second); return c.at }

func desk(t *testing.T, keep *bool) (*reports.Desk, *storage.Store) {
	t.Helper()
	store, err := storage.Open(t.Context(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	c := &clock{time.Date(2026, 12, 24, 9, 0, 0, 0, time.Local)}
	d := reports.New(reports.Options{DB: store.DB, Chat: &llmtest.Model{Size: 8000}, Emit: func(string, any) {}, Now: c.now, Keep: func() bool { return *keep }, Lost: func(err error) { t.Error(err) }})
	t.Cleanup(func() { d.Close(); _ = store.Close() })
	return d, store
}

func sales(amounts ...float64) []reports.Sheet {
	t := report.Table{Columns: []string{"Ngày", "Mã đơn", "Khách trả", "Tiền hàng", "Kênh"}}
	for i, v := range amounts {
		t.Rows = append(t.Rows, []any{fmt.Sprintf("2026-12-%02d", i+1), fmt.Sprintf("A%d", i), v, v * 2, []string{"Zalo", "Website"}[i%2]})
	}
	return []reports.Sheet{{Name: "Trang 1", Table: t}}
}

func debts(who string) []reports.Sheet {
	return []reports.Sheet{{Name: "Nợ", Table: report.Table{Columns: []string{"Đối tác", "Còn nợ", "Hạn thanh toán"}, Rows: [][]any{{who, 5e6, "2026-12-01"}}}}}
}

// show opens a file and looks at its report.
func show(t *testing.T, d *reports.Desk, template, path string, sheets []reports.Sheet, q reports.Query) reports.Opened {
	t.Helper()
	o, err := d.Open(t.Context(), template, "tep", sheets)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.CameFrom(o.Session, "", reports.Origin{Path: path, Sum: "1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.View(t.Context(), o.Session, q); err != nil {
		t.Fatal(err)
	}
	return o
}

func seen(t *testing.T, d *reports.Desk) []reports.Seen {
	t.Helper()
	l, err := d.Seen(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func loaded(path, sum string, sheets []reports.Sheet) reports.Loaded {
	return reports.Loaded{Origin: reports.Origin{Path: path, Sum: sum}, Sheets: sheets}
}

func column(roles []reports.Role, id string) string {
	if i := slices.IndexFunc(roles, func(r reports.Role) bool { return r.ID == id }); i >= 0 {
		return roles[i].Column
	}
	return ""
}

func TestAReportIsOpenedAsItWas(t *testing.T) {
	keep := true
	d, store := desk(t, &keep)
	ctx := t.Context()
	o := show(t, d, "kinh-doanh", "/a/bán hàng.xlsx", sales(100000, 250000), reports.Query{Detail: true})
	if _, err := d.Assign(ctx, o.Session, "", map[string]string{"amount": "Tiền hàng"}, false); err != nil {
		t.Fatal(err)
	}
	q := reports.Query{Period: "custom", From: "2026-12-01", To: "2026-12-02", Where: map[string][]string{"channel": {"Zalo"}}, Dark: true}
	before, err := d.View(ctx, o.Session, q)
	if err != nil {
		t.Fatal(err)
	}
	l := seen(t, d)
	if len(l) != 1 || l[0].File != "bán hàng.xlsx" || l[0].Template == "" || l[0].Gone || l[0].SeenAt.IsZero() {
		t.Fatalf("one file with one template is one line: %+v", l)
	}
	var raw string
	if err := store.DB.QueryRowContext(ctx, `SELECT choice_json FROM report_seen`).Scan(&raw); err != nil || strings.Contains(raw, "250000") {
		t.Error("no figures are kept", raw, err)
	}

	r, err := d.Reopen(ctx, l[0].ID, loaded("/a/bán hàng.xlsx", "1", sales(100000, 250000)), nil)
	if err != nil {
		t.Fatal(err)
	}
	if r.Changed || len(r.Lost) != 0 || !r.Opened.Ready || column(r.Opened.Roles, "amount") != "Tiền hàng" {
		t.Errorf("%+v", r)
	}
	if r.Query.Period != "custom" || r.Query.From != "2026-12-01" || !slices.Equal(r.Query.Where["channel"], []string{"Zalo"}) || r.Query.Dark {
		t.Errorf("%+v", r.Query)
	}
	r.Query.Dark = true
	if after, err := d.View(ctx, r.Opened.Session, r.Query); err != nil || after.HTML != before.HTML {
		t.Error("the same report", err)
	}

	r, err = d.Reopen(ctx, l[0].ID, loaded("/b/moi.xlsx", "2", sales(7)), nil)
	if err != nil || !r.Changed {
		t.Fatalf("%+v %v", r, err)
	}
	if l := seen(t, d); len(l) != 1 || l[0].File != "moi.xlsx" {
		t.Errorf("the new place is known now: %+v", l)
	}
	if err := d.ForgetSeen(ctx, l[0].ID); err != nil || len(seen(t, d)) != 0 {
		t.Error(err)
	}
	if _, err := d.Reopen(ctx, l[0].ID, loaded("/b", "2", sales(7)), nil); !errors.Is(err, reports.ErrClosed) {
		t.Error(err)
	}
}

func TestColumnsThatAreGoneAreAskedAgain(t *testing.T) {
	keep := true
	d, _ := desk(t, &keep)
	ctx := t.Context()
	o := show(t, d, "kinh-doanh", "/a", sales(1), reports.Query{})
	if _, err := d.Assign(ctx, o.Session, "", map[string]string{"amount": "Tiền hàng"}, false); err != nil {
		t.Fatal(err)
	}
	if _, err := d.View(ctx, o.Session, reports.Query{}); err != nil {
		t.Fatal(err)
	}
	other := []reports.Sheet{{Name: "x", Table: report.Table{Columns: []string{"Ngày", "Mã đơn", "Thành tiền"}, Rows: [][]any{{"2026-12-01", "A", 5.0}}}}}
	r, err := d.Reopen(ctx, seen(t, d)[0].ID, loaded("/a", "2", other), nil)
	if err != nil || column(r.Opened.Roles, "amount") != "Thành tiền" {
		t.Errorf("%+v %v", r.Opened.Roles, err)
	}
}

func TestTheFilesOfOtherTables(t *testing.T) {
	keep := true
	d, _ := desk(t, &keep)
	ctx := t.Context()
	o := show(t, d, "cong-no", "/thu.xlsx", debts("Lan"), reports.Query{Detail: true})
	if _, err := d.Add(ctx, o.Session, "payable", "tra.xlsx", debts("Xưởng gỗ")); err != nil {
		t.Fatal(err)
	}
	if err := d.CameFrom(o.Session, "payable", reports.Origin{Path: "/tra.xlsx", Sum: "3"}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.View(ctx, o.Session, reports.Query{Detail: true}); err != nil {
		t.Fatal(err)
	}
	id := seen(t, d)[0].ID
	main, more, err := d.SeenFiles(ctx, id)
	if err != nil || main != "/thu.xlsx" || more["payable"].Path != "/tra.xlsx" || len(more) != 1 {
		t.Fatal(main, more, err)
	}
	r, err := d.Reopen(ctx, id, loaded(main, "1", debts("Lan")), map[string]reports.Loaded{"payable": loaded("/tra.xlsx", "3", debts("Xưởng gỗ"))})
	if err != nil || r.Changed || len(r.Lost) != 0 {
		t.Fatalf("%+v %v", r, err)
	}
	if p, err := d.View(ctx, r.Opened.Session, r.Query); err != nil || !strings.Contains(p.HTML, "Xưởng gỗ") || !strings.Contains(p.HTML, "Lan") {
		t.Error("both files are in the report", err)
	}
	r, err = d.Reopen(ctx, id, loaded(main, "1", debts("Lan")), nil)
	if err != nil || len(r.Lost) != 1 || r.Lost[0] == "" {
		t.Fatalf("%+v %v", r, err)
	}
	if p, err := d.View(ctx, r.Opened.Session, r.Query); err != nil || strings.Contains(p.HTML, "Xưởng gỗ") {
		t.Error(err)
	}
	r, err = d.Reopen(ctx, id, loaded(main, "1", debts("Lan")), map[string]reports.Loaded{"payable": loaded("/tra.xlsx", "3", debts("Xưởng gỗ"))})
	if err != nil || len(r.Lost) != 0 || r.Changed {
		t.Fatalf("%+v %v", r, err)
	}
	if p, err := d.View(ctx, r.Opened.Session, r.Query); err != nil || !strings.Contains(p.HTML, "Xưởng gỗ") {
		t.Error("the second file is back, so it is in the report again", err)
	}
	if _, err := d.Remove(ctx, r.Opened.Session, "payable"); err != nil {
		t.Fatal(err)
	}
	if _, err := d.View(ctx, r.Opened.Session, r.Query); err != nil {
		t.Fatal(err)
	}
	if _, more, err := d.SeenFiles(ctx, id); err != nil || len(more) != 0 {
		t.Error("the person left it out", more, err)
	}
}

func TestWhatIsNotOnTheList(t *testing.T) {
	keep := false
	d, _ := desk(t, &keep)
	ctx := t.Context()
	show(t, d, "kinh-doanh", "/a", sales(1), reports.Query{})
	keep = true
	o, err := d.Sample(ctx, "kinh-doanh")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.View(ctx, o.Session, reports.Query{}); err != nil {
		t.Fatal(err)
	}
	if l := seen(t, d); len(l) != 0 {
		t.Fatalf("neither what is not to be kept nor invented data: %+v", l)
	}

	mine, err := d.Copy(ctx, "kinh-doanh")
	if err != nil {
		t.Fatal(err)
	}
	show(t, d, mine.ID, "/a", sales(1), reports.Query{})
	o = show(t, d, "kinh-doanh", "/a", sales(1), reports.Query{})
	if o, err = d.Switch(ctx, o.Session, "bang-bat-ky"); err != nil { // the same open file with another template is a report of its own
		t.Fatal(err)
	}
	if _, err := d.View(ctx, o.Session, reports.Query{}); err != nil {
		t.Fatal(err)
	}
	if l := seen(t, d); len(l) != 3 {
		t.Errorf("%+v", l)
	}
	if err := d.Delete(ctx, mine.ID); err != nil {
		t.Fatal(err)
	}
	l := seen(t, d)
	i := slices.IndexFunc(l, func(x reports.Seen) bool { return x.Gone })
	if i != len(l)-1 || l[i].Template != mine.Name {
		t.Fatalf("the name of a deleted template is still known: %+v", l)
	}
	if _, err := d.Reopen(ctx, l[i].ID, loaded("/a", "1", sales(1)), nil); !errors.Is(err, reports.ErrGone) {
		t.Error(err)
	}
	for i := range 203 {
		show(t, d, "kinh-doanh", fmt.Sprintf("/%d", i), sales(1), reports.Query{})
	}
	if l := seen(t, d); len(l) != 200 || l[0].File != "202" {
		t.Error(len(l), l[0])
	}
}
