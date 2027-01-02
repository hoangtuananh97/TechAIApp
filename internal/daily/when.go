package daily

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// Due is a day, such as 2027-01-05, and an hour of it, such as 15:00. Either may be empty.
type Due struct{ Day, Time string }

const (
	dayForm  = "2006-01-02"
	hourForm = "15:04"
	longAgo  = 30 // days; a date without a year that is longer gone means the next one
)

// whole finds a pattern that stands between other words, not inside one. Go's own \b knows no Vietnamese letters.
func whole(pattern string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)(?:^|[^\pL\pN/])(?:` + pattern + `)(?:$|[^\pL\pN/])`)
}

const (
	count  = `(\d{1,2}|một|hai|ba|bốn|tư|năm|sáu|bảy|tám|chín|mười một|mười hai|mười|one|two|three|four|five|six|seven|eight|nine|ten|eleven|twelve|a|an)`
	months = `(jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)[a-z]*`

	partName = `(sáng|trưa|chiều|tối|đêm|morning|noon|afternoon|evening|night|tonight)`
	dayName  = `hôm nay|ngày mai|nay|mai|ngày kia|ngày mốt|kia|mốt|thứ\s+\pL+|thứ\s+[2-7]|chủ nhật|this|tomorrow|(?:on\s+)?(?:mon|tues|wednes|thurs|fri|satur|sun)day`
)

var numbers = map[string]int{
	"một": 1, "hai": 2, "ba": 3, "bốn": 4, "tư": 4, "năm": 5, "sáu": 6, "bảy": 7, "tám": 8, "chín": 9, "mười": 10, "mười một": 11, "mười hai": 12,
	"one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10, "eleven": 11, "twelve": 12, "a": 1, "an": 1,
}

func numberOf(s string) int {
	if n, ok := numbers[strings.ToLower(s)]; ok {
		return n
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return -1
	}
	return n
}

var (
	isoDate   = whole(`(\d{4})-(\d{2})-(\d{2})`)
	slashDate = whole(`(\d{1,2})/(\d{1,2})(?:/(\d{4}))?`)
	dashDate  = whole(`(\d{1,2})[-.](\d{1,2})[-.](\d{4})`)
	wordDate  = whole(`(?:ngày|mùng|mồng)\s+(\d{1,2})\s+tháng\s+(\d{1,2})(?:\s+năm\s+(\d{4}))?`)
	onlyDay   = whole(`(?:ngày|mùng|mồng)\s+(\d{1,2})`)
	monthDay  = whole(months + `\.?\s+(\d{1,2})(?:st|nd|rd|th)?(?:,?\s+(\d{4}))?`)
	dayMonth  = whole(`(\d{1,2})(?:st|nd|rd|th)?\s+` + months + `(?:\s+(\d{4}))?`)

	soonTime = whole(count + `\s+(giờ|tiếng|phút|hours?|minutes?)\s+nữa|(?:sau|in)\s+` + count + `\s+(giờ|tiếng|phút|hours?|minutes?)`)
	clockDay = []*regexp.Regexp{
		whole(`(\d{1,2})(?::(\d{2}))?\s*(am|pm|a\.m\.?|p\.m\.?)`),
		whole(`(\d{1,2}):(\d{2})()`),
		whole(`(\d{1,2})\s*(?:giờ|h)\s*(\d{1,2}|rưỡi)?(?:\s*phút)?()`),
		whole(`(\d{1,2})g(\d{2})()`),
		whole(count + `\s+giờ(?:\s+(\d{1,2}|rưỡi))?()`),
		whole(`(\d{1,2})\s+(rưỡi)()`),
		whole(`at\s+(\d{1,2})()()`),
	}
	lasts  = regexp.MustCompile(`(?i)(?:^|[^\pL])(?:trong|mất|suốt|kéo dài|for)\s*$`) // what follows is how long something takes
	partOf = whole(partName)
	behind = regexp.MustCompile(`(?i)^\s*(?:giờ|h|g|phút)?(?:\s+(?:in the|` + dayName + `))*(?:\s*,?\s+buổi)?\s*` + partName + `(?:$|[^\pL\pN])`) // right behind an hour
	ahead  = regexp.MustCompile(`(?i)(?:^|[^\pL\pN])` + partName + `(?:\s+(?:` + dayName + `))?\s*,\s*(?:lúc|vào|khoảng|at)?\s*$`)                // "tối mai, lúc" before one
	stop   = regexp.MustCompile(`[,;.!?]\s`)

	nextWeek = whole(`tuần sau|tuần tới|next week`)
	thisWeek = whole(`tuần này|this week`)
	mai      = whole(`(mai)`)
	called   = regexp.MustCompile(`(?i)(?:^|[^\pL])(?:anh|chị|em|cô|chú|bác|dì|ông|bà|bạn|cháu|hoa|ms\.?|mrs\.?|miss)\s*$`) // a name follows
	which    = regexp.MustCompile(`(?i)(?:^|[^\pL])(?:lần|bản|người|cái|vòng|đợt|phần|bước|câu|tập|quyển|chương)\s*$`)      // thứ hai is then the second
)

var weekdays = map[string]int{ // days after Monday
	"hai": 0, "2": 0, "ba": 1, "3": 1, "tư": 2, "4": 2, "năm": 3, "5": 3, "sáu": 4, "6": 4, "bảy": 5, "7": 5,
	"monday": 0, "tuesday": 1, "wednesday": 2, "thursday": 3, "friday": 4, "saturday": 5, "sunday": 6,
}

// relative are ways to name a day without a date. The first one in a text counts, and of two at the same place the one that stands first here.
var relative = []struct {
	words *regexp.Regexp
	day   func(d days, said []string) time.Time
}{
	{whole(`hôm nay|bữa nay|(?:sáng|trưa|chiều|tối|đêm) nay|today|tonight|this (?:morning|afternoon|evening)`), func(d days, _ []string) time.Time { return d.today }},
	{whole(`ngày mai|(?:sáng|trưa|chiều|tối|đêm) mai|tomorrow`), func(d days, _ []string) time.Time { return d.in(1) }},
	{whole(`ngày kia|ngày mốt|(?:sáng|trưa|chiều|tối) (?:mốt|kia)|the day after tomorrow`), func(d days, _ []string) time.Time { return d.in(2) }},
	{whole(count + `\s+(ngày|tuần|days?|weeks?)\s+nữa|(?:sau|in)\s+` + count + `\s+(ngày|tuần|days?|weeks?)`), func(d days, said []string) time.Time {
		n, unit := numberOf(said[1]+said[3]), strings.ToLower(said[2]+said[4])
		if unit == "tuần" || strings.HasPrefix(unit, "week") {
			n *= 7
		}
		return d.in(n)
	}},
	{whole(`cuối tuần (?:sau|tới)|next weekend`), func(d days, _ []string) time.Time { return d.weekday(12) }},
	{whole(`cuối tuần(?: này)?|(?:this |the )?weekend`), func(d days, _ []string) time.Time {
		return d.weekday(max(5, d.past))
	}},
	{whole(`cuối tháng (?:sau|tới)|end of next month`), func(d days, _ []string) time.Time { return d.month(2).AddDate(0, 0, -1) }},
	{whole(`cuối tháng(?: này)?|end of (?:the|this) month`), func(d days, _ []string) time.Time { return d.month(1).AddDate(0, 0, -1) }},
	{whole(`đầu tháng (?:sau|tới)|start of next month`), func(d days, _ []string) time.Time { return d.month(1) }},
	{whole(`cuối năm(?: nay)?|end of (?:the|this) year`), func(d days, _ []string) time.Time {
		return time.Date(d.today.Year(), 12, 31, 0, 0, 0, 0, time.UTC)
	}},
}

// days counts from a day. It uses UTC, in which every day has 24 hours.
type days struct {
	today time.Time
	past  int // days since Monday
}

func daysFrom(now time.Time) days {
	y, m, d := now.Date()
	return days{time.Date(y, m, d, 0, 0, 0, 0, time.UTC), (int(now.Weekday()) + 6) % 7}
}

func (d days) in(n int) time.Time { return d.today.AddDate(0, 0, n) }

// weekday counts from Monday of this week, so 7 is Monday of the next one.
func (d days) weekday(n int) time.Time { return d.in(n - d.past) }

// month is the first day of a month after this one.
func (d days) month(n int) time.Time {
	return time.Date(d.today.Year(), d.today.Month()+time.Month(n), 1, 0, 0, 0, 0, time.UTC)
}

// ReadDue finds the day and the hour that a text names. Days count from now. A text that names only an hour means the next time it is that late.
func ReadDue(text string, now time.Time) Due {
	text = norm.NFC.String(text)
	if at, ok := readSoon(text, now); ok {
		return Due{at.Format(dayForm), at.Format(hourForm)}
	}
	d := daysFrom(now)
	day, named := readDay(text, d)
	hour := readHour(text)
	if !named && hour == "" {
		return Due{}
	}
	if !named {
		day = d.today
		if hour < now.Format(hourForm) {
			day = d.in(1)
		}
	}
	return Due{day.Format(dayForm), hour}
}

func readSoon(text string, now time.Time) (time.Time, bool) {
	m := soonTime.FindStringSubmatch(text)
	if m == nil {
		return now, false
	}
	n, unit := time.Duration(numberOf(m[1]+m[3])), strings.ToLower(m[2]+m[4])
	if unit == "phút" || strings.HasPrefix(unit, "min") {
		return now.Add(n * time.Minute), true
	}
	return now.Add(n * time.Hour), true
}

func readDay(text string, d days) (time.Time, bool) {
	if day, ok := readDate(text, d); ok {
		return day, true
	}
	first, found := len(text), time.Time{}
	take := func(at int, day time.Time) {
		if at < first {
			first, found = at, day
		}
	}
	for _, r := range relative {
		if at := r.words.FindStringSubmatchIndex(text); at != nil {
			take(at[0], r.day(d, parts(text, at)))
		}
	}
	each(mai, text, func(at []int) bool {
		if isTomorrow(text, at[2]) {
			take(at[0], d.in(1))
			return false
		}
		return true
	})
	each(weekdayName, text, func(at []int) bool {
		if which.MatchString(text[:at[2]]) {
			return true
		}
		take(at[0], d.named(text, parts(text, at)))
		return false
	})
	if first == len(text) { // a week alone: until its last working day
		switch {
		case nextWeek.MatchString(text):
			return d.weekday(11), true
		case thisWeek.MatchString(text) && d.past > 4:
			return d.weekday(6), true
		case thisWeek.MatchString(text):
			return d.weekday(4), true
		}
		return found, false
	}
	return found, true
}

var weekdayName = whole(`((?:(next|this)\s+)?(?:thứ\s+(hai|ba|tư|năm|sáu|bảy|[2-7])|(chủ nhật)|(monday|tuesday|wednesday|thursday|friday|saturday|sunday)))`)

// named is a weekday that a text names: the next one, or that of a week the text says.
func (d days) named(text string, said []string) time.Time {
	n := 6
	if name := strings.ToLower(said[3] + said[5]); name != "" {
		n = weekdays[name]
	}
	switch {
	case strings.EqualFold(said[2], "next") || nextWeek.MatchString(text):
		n += 7
	case strings.EqualFold(said[2], "this") || thisWeek.MatchString(text):
	case n <= d.past:
		n += 7
	}
	return d.weekday(n)
}

// isTomorrow tells mai from the name Mai: that one follows a word for a person, or has a large letter inside a sentence.
func isTomorrow(text string, at int) bool {
	before := strings.TrimRightFunc(text[:at], unicode.IsSpace)
	if called.MatchString(before + " ") {
		return false
	}
	last, _ := utf8.DecodeLastRuneInString(before)
	return text[at] == 'm' || before == "" || !unicode.IsLetter(last) && !unicode.IsDigit(last)
}

func readDate(text string, d days) (time.Time, bool) {
	if m := isoDate.FindStringSubmatch(text); m != nil {
		return d.date(m[3], m[2], m[1])
	}
	for _, form := range []*regexp.Regexp{dashDate, wordDate, slashDate} {
		if m := form.FindStringSubmatch(text); m != nil && (m[1] != "24" || m[2] != "7") { // 24/7 is always
			return d.date(m[1], m[2], m[3])
		}
	}
	if m := monthDay.FindStringSubmatch(text); m != nil {
		return d.date(m[2], monthOf(m[1]), m[3])
	}
	if m := dayMonth.FindStringSubmatch(text); m != nil {
		return d.date(m[1], monthOf(m[2]), m[3])
	}
	if m := onlyDay.FindStringSubmatch(text); m != nil {
		n := numberOf(m[1])
		for i := range 3 { // the next month that has such a day
			if day := d.month(i).AddDate(0, 0, n-1); n > 0 && day.Day() == n && !day.Before(d.today) {
				return day, true
			}
		}
	}
	return time.Time{}, false
}

func monthOf(name string) string {
	return strconv.Itoa(strings.Index("janfebmaraprmayjunjulaugsepoctnovdec", strings.ToLower(name[:3]))/3 + 1)
}

// date gives a day without a year the one that is nearest, a little in the past or else to come.
func (d days) date(day, month, year string) (time.Time, bool) {
	first, last := d.today.Year()-1, d.today.Year()+1
	if year != "" {
		first = numberOf(year)
		last = first
	}
	for y := first; y <= last; y++ {
		at, err := time.Parse("2006-1-2", fmt.Sprintf("%04d-%d-%d", y, numberOf(month), numberOf(day)))
		if err == nil && (year != "" || !at.Before(d.in(-longAgo))) {
			return at, true
		}
	}
	return time.Time{}, false
}

func readHour(text string) (out string) {
	for _, form := range clockDay {
		each(form, text, func(at []int) bool {
			if !lasts.MatchString(text[:at[2]]) {
				out = hourOf(text, at)
			}
			return out == ""
		})
		if out != "" {
			return out
		}
	}
	return ""
}

func hourOf(text string, at []int) string {
	m := parts(text, at)
	hour, minute := numberOf(m[1]), 0
	switch {
	case strings.EqualFold(m[2], "rưỡi"):
		minute = 30
	case m[2] != "":
		minute = numberOf(m[2])
	}
	part := strings.ToLower(m[3])
	if part == "" {
		end := at[3]
		if at[5] > end {
			end = at[5]
		}
		part = partNear(text[:at[2]], text[end:])
	}
	switch part {
	case "pm", "p.m", "p.m.", "chiều", "tối", "afternoon", "evening":
		if hour < 12 {
			hour += 12
		}
	case "am", "a.m", "a.m.":
		hour %= 12
	case "đêm", "night", "tonight":
		if hour >= 6 && hour < 12 {
			hour += 12
		}
	case "trưa", "noon":
		if hour < 4 {
			hour += 12
		}
	case "": // nobody works at three in the night, unless it is written as 03:00
		if hour > 0 && hour < 6 && m[1][0] != '0' {
			hour += 12
		}
	}
	if hour < 0 || hour > 23 || minute < 0 || minute > 59 {
		return ""
	}
	return fmt.Sprintf("%02d:%02d", hour, minute)
}

// partNear finds the part of the day that an hour belongs to: the one right behind it, or else the last one before. That of another task is not its own.
func partNear(before, after string) string {
	if m := behind.FindStringSubmatch(after); m != nil {
		return strings.ToLower(m[1])
	}
	if m := ahead.FindStringSubmatch(before); m != nil {
		return strings.ToLower(m[1])
	}
	if all := stop.FindAllStringIndex(before, -1); all != nil {
		before = before[all[len(all)-1][1]:]
	}
	if all := partOf.FindAllStringSubmatch(before, -1); all != nil {
		return strings.ToLower(all[len(all)-1][1])
	}
	return ""
}

// sameClock says whether two hours look the same on a clock with twelve hours.
func sameClock(a, b string) bool {
	x, err := time.Parse(hourForm, a)
	y, err2 := time.Parse(hourForm, b)
	return err == nil && err2 == nil && x.Hour()%12 == y.Hour()%12 && x.Minute() == y.Minute()
}

// each goes through the places of a pattern until do says false. Two places may share the letter between them.
func each(r *regexp.Regexp, text string, do func(at []int) bool) {
	for from := 0; from <= len(text); {
		at := r.FindStringSubmatchIndex(text[from:])
		if at == nil {
			return
		}
		for i := range at {
			if at[i] >= 0 {
				at[i] += from
			}
		}
		if !do(at) {
			return
		}
		from = max(at[3], from+1) // behind the word, before what follows it
	}
}

func parts(text string, at []int) []string {
	out := make([]string, len(at)/2)
	for i := range out {
		if at[2*i] >= 0 {
			out[i] = text[at[2*i]:at[2*i+1]]
		}
	}
	return out
}
