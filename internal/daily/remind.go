package daily

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"localai/internal/lang"
)

const (
	lateNotice = time.Hour // a computer that slept still tells what is less late than this
	momentForm = dayForm + " " + hourForm
	reportID   = "report "
)

// Notice is something the system tells the person outside the window.
type Notice struct {
	ID    string // also says what a click opens, see Opens
	Title string
	Text  string
}

// Opens returns the day of the report that a click on a notice opens, or nothing for the tasks. The system hands the ID back, so it is checked.
func Opens(id string) string {
	day, ok := strings.CutPrefix(id, reportID)
	if _, err := time.Parse(dayForm, day); !ok || err != nil {
		return ""
	}
	return day
}

// Notices returns what the person should be told now, and remembers it: everything is told once. Morning is an hour such as 08:30; before is how
// long before its hour a task is told.
func (d *Desk) Notices(ctx context.Context, morning string, before time.Duration) ([]Notice, error) {
	now := d.o.Now()
	var out []Notice
	tasks, err := d.tasks(ctx, `t.state <> 'done'`)
	if err != nil {
		return nil, err
	}
	err = d.change(ctx, func(tx *sql.Tx) error {
		out = nil
		// due says whether the time for something has come, for the first time.
		due := func(what, at string, before time.Duration) (bool, error) {
			moment, err := time.ParseInLocation(momentForm, at, now.Location())
			if err != nil || now.Before(moment.Add(-before)) || !now.Before(moment.Add(lateNotice)) {
				return false, nil
			}
			r, err := tx.ExecContext(ctx, `INSERT INTO daily_told (what, at) VALUES (?, ?) ON CONFLICT DO NOTHING`, what, at)
			if err != nil {
				return false, err
			}
			n, err := r.RowsAffected()
			return n > 0, err
		}

		// It counts as told even when nothing comes first: a task that is added later in the morning is no news to the person.
		ok, err := due("morning", now.Format(dayForm)+" "+morning, 0)
		if err != nil {
			return err
		}
		if n := firstCount(tasks, now); ok && n > 0 {
			out = append(out, Notice{"morning " + now.Format(dayForm), lang.T("Hôm nay bạn có %d %s cần làm trước", n, lang.Count(n, "việc")), lang.T("Bấm để xem.")})
		}
		for _, t := range Order(tasks, now) {
			if t.DueBy == ai || t.Time == "" {
				continue
			}
			at := t.Day + " " + t.Time
			if ok, err := due(fmt.Sprintf("task %d", t.ID), at, before); err != nil {
				return err
			} else if ok {
				out = append(out, Notice{fmt.Sprintf("task %d %s", t.ID, at), t.Time + " " + t.Title, t.Reason})
			}
		}

		var day string
		var made int64
		err = tx.QueryRowContext(ctx, `SELECT day, made_at FROM daily_report WHERE NOT seen ORDER BY day DESC LIMIT 1`).Scan(&day, &made)
		if err == sql.ErrNoRows {
			return nil
		} else if err != nil {
			return err
		}
		if ok, err := due(reportID+day, time.UnixMilli(made).In(now.Location()).Format(momentForm), 0); err != nil || !ok {
			return err
		}
		title := lang.T("Báo cáo hôm nay đã sẵn sàng")
		if day != now.Format(dayForm) {
			of, _ := time.Parse(dayForm, day)
			title = lang.T("Báo cáo %s đã sẵn sàng", lang.Weekday(of)+" "+lang.ShortDay(of))
		}
		out = append(out, Notice{reportID + day, title, lang.T("Bấm để xem.")})
		return nil
	})
	return out, err
}

func firstCount(tasks []Task, at time.Time) (n int) {
	for _, t := range tasks {
		if group, _ := judge(t, at); group == now {
			n++
		}
	}
	return n
}
