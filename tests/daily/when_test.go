package daily_test

import (
	"testing"
	"time"

	"localai/internal/daily"
)

// monday is a working day at nine in the morning.
var monday = time.Date(2027, 1, 4, 9, 0, 0, 0, time.FixedZone("", 7*3600))

func TestReadDue(t *testing.T) {
	for _, c := range []struct{ text, day, hour string }{
		{"mai", "2027-01-05", ""}, {"Mai", "2027-01-05", ""}, {"sáng mai lúc 8 rưỡi", "2027-01-05", "08:30"},
		{"3 giờ chiều nay", "2027-01-04", "15:00"}, {"hai giờ chiều mai", "2027-01-05", "14:00"}, {"15h30 hôm nay", "2027-01-04", "15:30"},
		{"chiều mai lúc 3 giờ", "2027-01-05", "15:00"}, {"mai lúc 3 giờ", "2027-01-05", "15:00"}, {"mai 08:00", "2027-01-05", "08:00"},
		{"8 giờ rưỡi tối nay", "2027-01-04", "20:30"}, {"9 giờ 15 sáng mai", "2027-01-05", "09:15"}, {"12 giờ trưa nay", "2027-01-04", "12:00"}, {"năm giờ chiều nay", "2027-01-04", "17:00"},
		{"ngày kia", "2027-01-06", ""}, {"ngày mốt", "2027-01-06", ""}, {"3 ngày nữa", "2027-01-07", ""}, {"hai tuần nữa", "2027-01-18", ""},
		{"thứ sáu", "2027-01-08", ""}, {"thứ 6", "2027-01-08", ""}, {"Thứ Năm", "2027-01-07", ""}, {"chủ nhật", "2027-01-10", ""},
		{"thứ hai", "2027-01-11", ""}, {"thứ ba tuần sau", "2027-01-12", ""}, {"thứ sáu tuần này", "2027-01-08", ""},
		{"cuối tuần", "2027-01-09", ""}, {"cuối tuần sau", "2027-01-16", ""}, {"trong tuần này", "2027-01-08", ""}, {"tuần sau", "2027-01-15", ""},
		{"cuối tháng", "2027-01-31", ""}, {"cuối tháng sau", "2027-02-28", ""}, {"đầu tháng sau", "2027-02-01", ""},
		{"5/1", "2027-01-05", ""}, {"2/1", "2027-01-02", ""}, {"1/11", "2027-11-01", ""}, {"20/12", "2026-12-20", ""}, {"31/2", "", ""}, {"5/3/2028", "2028-03-05", ""},
		{"ngày 8 tháng 1", "2027-01-08", ""}, {"ngày 20", "2027-01-20", ""}, {"ngày 2", "2027-02-02", ""}, {"thứ sáu ngày 15/1 lúc 10h", "2027-01-15", "10:00"},
		{"10h", "2027-01-04", "10:00"}, {"8h", "2027-01-05", "08:00"}, {"2 tiếng nữa", "2027-01-04", "11:00"},
		{"tomorrow at 3pm", "2027-01-05", "15:00"}, {"tomorrow at 9:30 am", "2027-01-05", "09:30"}, {"next Tuesday", "2027-01-12", ""}, {"Friday", "2027-01-08", ""}, {"Jan 8", "2027-01-08", ""}, {"8 January", "2027-01-08", ""}, {"today", "2027-01-04", ""}, {"in 3 days", "2027-01-07", ""}, {"2027-01-09", "2027-01-09", ""},
		// The part of the day belongs to its own hour, not to another task.
		{"Sáng mai 9 giờ họp, chiều gửi báo cáo", "2027-01-05", "09:00"}, {"Họp giao ban 9h, tối ăn cơm với khách", "2027-01-04", "09:00"}, {"9h chuẩn bị tiệc tối", "2027-01-04", "09:00"}, {"chiều gửi báo cáo, 9h họp", "2027-01-04", "09:00"},
		{"tối mai, lúc 8 giờ", "2027-01-05", "20:00"}, {"tối thứ sáu, 8h ăn cơm", "2027-01-08", "20:00"}, {"8 giờ thứ sáu buổi tối", "2027-01-08", "20:00"}, {"8 giờ ngày mai, buổi tối", "2027-01-05", "20:00"}, {"at 8 tomorrow evening", "2027-01-05", "20:00"}, {"at 3 in the afternoon", "2027-01-04", "15:00"},
		// A name, a count and a room are no days.
		{"gọi chị Mai", "", ""}, {"gọi chị mai", "", ""}, {"gửi thư cho Mai", "", ""}, {"năm việc", "", ""}, {"phòng 302", "", ""}, {"chiều", "", ""}, {"", "", ""},
		{"bản thứ hai", "", ""}, {"hỗ trợ 24/7", "", ""}, {"họp trong 2 giờ", "", ""}, {"25 giờ", "", ""}, {"khuyến mại", "", ""}, {"I may call", "", ""}, {"ngày 45", "", ""},
		{"gọi chị Mai ngày mai", "2027-01-05", ""},
	} {
		if got := daily.ReadDue(c.text, monday); got != (daily.Due{Day: c.day, Time: c.hour}) {
			t.Errorf("%q: %+v, want %s %s", c.text, got, c.day, c.hour)
		}
	}
}

func TestReadDueNearTheEndOfAWeek(t *testing.T) {
	saturday, sunday := monday.AddDate(0, 0, 5), monday.AddDate(0, 0, 6)
	for _, c := range []struct {
		text string
		now  time.Time
		day  string
	}{
		{"cuối tuần", saturday, "2027-01-09"}, {"cuối tuần", sunday, "2027-01-10"}, {"trong tuần này", saturday, "2027-01-10"},
		{"thứ hai", sunday, "2027-01-11"}, {"thứ hai tuần sau", sunday, "2027-01-11"}, {"chủ nhật", saturday, "2027-01-10"},
		{"cuối tháng sau", time.Date(2027, 1, 31, 9, 0, 0, 0, time.UTC), "2027-02-28"},
	} {
		if got := daily.ReadDue(c.text, c.now); got.Day != c.day {
			t.Errorf("%q on %s: %+v, want %s", c.text, c.now.Weekday(), got, c.day)
		}
	}
}
