package daily

import (
	"cmp"
	"slices"
	"time"

	"localai/internal/lang"
)

const (
	soon = 2 // days in which something of high priority comes first
	week = 7
)

// The groups of what is not done.
const (
	now   = "now"
	next  = "next"
	later = "later"
)

// Order returns the tasks in the order in which to do them, with the group and the reason of each. What is done comes last, the newest first.
func Order(tasks []Task, at time.Time) []Task {
	out := slices.Clone(tasks)
	for i := range out {
		out[i].Group, out[i].Reason = judge(out[i], at)
		out[i].Late = broken(out[i], at)
	}
	groups := []string{now, next, later, ""}
	slices.SortStableFunc(out, func(a, b Task) int {
		if c := cmp.Compare(slices.Index(groups, a.Group), slices.Index(groups, b.Group)); c != 0 {
			return c
		}
		if a.DoneAt != nil && b.DoneAt != nil {
			return b.DoneAt.Compare(*a.DoneAt)
		}
		return cmp.Or(cmp.Compare(slices.Index(levels, a.Level), slices.Index(levels, b.Level)), cmp.Compare(dueKey(a), dueKey(b)), a.CreatedAt.Compare(b.CreatedAt), cmp.Compare(a.ID, b.ID))
	})
	return out
}

// dueKey puts an hour before the rest of its day, and any day before none.
func dueKey(t Task) string {
	return cmp.Or(t.Day, "9999") + " " + cmp.Or(t.Time, "99")
}

func judge(t Task, at time.Time) (group, reason string) {
	if t.State == Done {
		if t.DoneAt != nil {
			reason = lang.T("Xong lúc %s", t.DoneAt.In(at.Location()).Format(hourForm))
		}
		return "", reason
	}
	d := daysFrom(at)
	day, err := time.Parse(dayForm, t.Day)
	if err != nil { // none
		switch t.Level {
		case Urgent:
			return now, ""
		case High:
			return next, ""
		}
		return later, ""
	}
	left := int(day.Sub(d.today).Hours() / 24)
	late := isLate(t, at)
	switch {
	case t.Level == Urgent, late, left == 0, t.Level == High && left <= soon:
		group = now
	case left <= week:
		group = next
	default:
		group = later
	}
	return group, why(t, day, left, late)
}

// isLate says whether the day of a task has passed, or its hour today.
func isLate(t Task, at time.Time) bool {
	today := at.Format(dayForm)
	return t.Day != "" && (t.Day < today || t.Day == today && t.Time != "" && t.Time < at.Format(hourForm))
}

// broken says whether that day was one the person named. An idea of the model is no promise.
func broken(t Task, at time.Time) bool { return t.State != Done && t.DueBy != ai && isLate(t, at) }

func why(t Task, day time.Time, left int, late bool) string {
	guess := t.DueBy == ai
	switch {
	case late && guess: // nobody promised that day
		return lang.T("Nên làm sớm")
	case left < -1:
		return lang.T("Quá hạn %d ngày", -left)
	case left == -1:
		return lang.T("Quá hạn từ hôm qua")
	case late:
		return lang.T("Quá hạn từ %s", t.Time)
	}
	name := lang.Weekday(day) + " " + lang.ShortDay(day)
	switch left {
	case 0:
		name = lang.T("hôm nay")
	case 1:
		name = lang.T("ngày mai")
	}
	if t.Time != "" {
		name += " " + t.Time
	}
	if guess {
		return lang.T("AI gợi ý: %s", name)
	}
	return lang.T("Hạn %s", name)
}
