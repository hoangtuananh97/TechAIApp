package idcard_test

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"localai/internal/idcard"
	"localai/internal/lang"
)

const fake = "000190000018" // 4th digit 1: a woman born in the 1900s

// front and back are the two sides of one old card, as Read gives them.
func front() *idcard.Side {
	return &idcard.Side{Front: true, Values: map[idcard.Field]string{
		idcard.Number: fake, idcard.Name: "NGUYỄN THỊ MẪU", idcard.Born: "1990-01-15", idcard.Sex: "Nữ", idcard.Nation: "Việt Nam",
		idcard.Origin: "Xã Mẫu, Hà Nội", idcard.Home: "Số 1 Đường Mẫu, Hà Nội", idcard.Expires: "2030-01-15",
	}}
}

func back() *idcard.Side {
	return &idcard.Side{Back: true, Values: map[idcard.Field]string{idcard.Issued: "2021-03-04"},
		Zone: &idcard.Zone{Number: fake, Born: "1990-01-15", Sex: "Nữ", Expires: "2030-01-15", Name: "NGUYEN THI MAU"}}
}

// both is one picture with the two sides.
func both() *idcard.Side {
	s := front()
	b := back()
	s.Back, s.Zone, s.Values[idcard.Issued] = true, b.Zone, b.Values[idcard.Issued]
	return s
}

// altered is a side with one printed value different, or missing when it is "".
func altered(s *idcard.Side, f idcard.Field, value string) *idcard.Side {
	if s.Values[f] = value; value == "" {
		delete(s.Values, f)
	}
	return s
}

func one(t *testing.T, shots ...idcard.Shot) idcard.Row {
	t.Helper()
	rows := idcard.Merge(shots)
	if len(rows) != 1 {
		t.Fatalf("%d rows: %q", len(rows), rows)
	}
	return rows[0]
}

func looks(t *testing.T, r idcard.Row, want ...string) {
	t.Helper()
	if !slices.Equal(r.Look, want) {
		t.Fatalf("Look is %q, want %q", r.Look, want)
	}
}

var allChecked = []string{"số căn cước", "họ tên (chưa đối chiếu dấu)", "ngày sinh", "giới tính", "ngày hết hạn"}

func TestTwoSidesBecomeOneRow(t *testing.T) {
	r := one(t, idcard.Shot{File: "b.jpg", Side: back()}, idcard.Shot{File: "a.jpg", Side: front()})
	looks(t, r)
	want := maps.Clone(front().Values)
	want[idcard.Issued] = "2021-03-04"
	if !maps.Equal(r.Values, want) || len(r.Values) != len(idcard.Fields) || !slices.Equal(r.Checked, allChecked) || !slices.Equal(r.Files, []string{"a.jpg", "b.jpg"}) {
		t.Fatalf("%q", r)
	}
}

func TestTheZoneWins(t *testing.T) {
	r := one(t, idcard.Shot{File: "a.jpg", Side: altered(both(), idcard.Born, "1990-01-16")})
	looks(t, r, "Chữ in và dòng máy đọc khác nhau: Ngày sinh")
	if r.Values[idcard.Born] != "1990-01-15" || slices.Contains(r.Checked, "ngày sinh") {
		t.Fatalf("%q", r)
	}
}

func TestTheFirstDigitsHaveNoCheck(t *testing.T) {
	s := both()
	s.Zone.Number = "008190000018"
	r := one(t, idcard.Shot{File: "a.jpg", Side: s})
	looks(t, r, "Số căn cước chưa được xác nhận", "Chữ in và dòng máy đọc khác nhau: Số căn cước")
	if r.Values[idcard.Number] != fake || slices.Contains(r.Checked, "số căn cước") {
		t.Fatalf("%q", r)
	}
}

func TestTheLastDigitsFollowTheZone(t *testing.T) {
	r := one(t, idcard.Shot{File: "a.jpg", Side: altered(both(), idcard.Number, "000190000019")})
	looks(t, r, "Số căn cước chưa được xác nhận", "Chữ in và dòng máy đọc khác nhau: Số căn cước")
	if r.Values[idcard.Number] != fake {
		t.Fatalf("%q", r)
	}
}

func TestAWrongPrintedNumberIsNeverClean(t *testing.T) {
	rows := idcard.Merge([]idcard.Shot{{File: "a.jpg", Side: altered(front(), idcard.Number, "000190000019")}, {File: "b.jpg", Side: back()}})
	if len(rows) != 2 || len(rows[0].Look) == 0 || len(rows[1].Look) == 0 {
		t.Fatalf("%q", rows)
	}
}

func TestAForeignBackStaysAlone(t *testing.T) {
	b := back()
	b.Zone = nil
	rows := idcard.Merge([]idcard.Shot{{File: "a.jpg", Side: front()}, {File: "b.jpg", Side: b}})
	if len(rows) != 2 {
		t.Fatalf("%q", rows)
	}
	looks(t, rows[0], "Thiếu mặt sau", "Số căn cước chưa được xác nhận")
	looks(t, rows[1], "Không biết của ai")
	if rows[1].Values[idcard.Issued] != "2021-03-04" {
		t.Fatalf("%q", rows[1])
	}
}

func TestAFrontWithoutANumber(t *testing.T) {
	rows := idcard.Merge([]idcard.Shot{{File: "a.jpg", Side: altered(front(), idcard.Number, "")}, {File: "b.jpg", Side: altered(front(), idcard.Number, "")}})
	if len(rows) != 2 {
		t.Fatalf("%q", rows)
	}
	for _, r := range rows {
		looks(t, r, "Không đọc được đủ 12 số căn cước")
	}
}

// A picture where only a few labels were read is taken for a front, and one with both sides is not only a back.
func TestAPictureWithoutASide(t *testing.T) {
	r := one(t, idcard.Shot{File: "a.jpg", Side: &idcard.Side{Values: map[idcard.Field]string{idcard.Number: fake}}}, idcard.Shot{File: "b.jpg", Side: back()})
	looks(t, r, "Chưa đọc được: Họ tên, Quốc tịch, Quê quán / Nơi đăng ký khai sinh, Nơi thường trú / Nơi cư trú, Ngày hết hạn")
	rows := idcard.Merge([]idcard.Shot{{File: "a.jpg", Side: &idcard.Side{Values: map[idcard.Field]string{}}}})
	looks(t, rows[0], "Không đọc được đủ 12 số căn cước")
}

func TestOnlyTheZoneHasTheNumber(t *testing.T) {
	r := one(t, idcard.Shot{File: "a.jpg", Side: back()})
	looks(t, r, "Thiếu mặt trước", "Số căn cước chưa được xác nhận")
	// Born and sex come from the zone, the last day and the name do not.
	want := map[idcard.Field]string{idcard.Number: fake, idcard.Born: "1990-01-15", idcard.Sex: "Nữ", idcard.Issued: "2021-03-04"}
	if !maps.Equal(r.Values, want) || r.Checked != nil {
		t.Fatalf("%q", r)
	}
}

func TestTheName(t *testing.T) {
	long := "NGUYEN THI MAU VAN THU HAI BA" // 29 letters and spaces: the zone may have cut it
	for _, c := range []struct {
		print, zone string
		same        bool
	}{
		{"Nguyễn  Thị-Mẫu", "NGUYEN THI MAU", true},
		{"NGUYỄN THỊ MẪU ANH", "NGUYEN THI MAU", false},
		{"NGUYỄN THỊ MẪU VĂN THỨ HAI BẢY", long, true},
		{"NGUYỄN THỊ MẪU", long, false},
	} {
		s := altered(both(), idcard.Name, c.print)
		s.Zone.Name = c.zone
		r := one(t, idcard.Shot{File: "a.jpg", Side: s})
		if r.Values[idcard.Name] != c.print || slices.Contains(r.Checked, "họ tên (chưa đối chiếu dấu)") != c.same {
			t.Fatalf("%q %q: %q", c.print, c.zone, r)
		}
		if !c.same {
			looks(t, r, "Chữ in và dòng máy đọc khác nhau: Họ tên")
		} else {
			looks(t, r)
		}
	}
}

func TestTheSamePhotoTwice(t *testing.T) {
	rows := idcard.Merge([]idcard.Shot{{File: "a.jpg", Side: front()}, {File: "a (1).jpg", Side: front()}, {File: "b.jpg", Side: back()}})
	if len(rows) != 1 {
		t.Fatalf("%q", rows)
	}
	looks(t, rows[0], "Có ảnh trùng")
	if !slices.Equal(rows[0].Files, []string{"a (1).jpg", "a.jpg", "b.jpg"}) {
		t.Fatalf("%q", rows[0])
	}
}

func TestTheFullerPhotoIsUsed(t *testing.T) {
	poor := altered(altered(front(), idcard.Name, "NGUYỄN THỊ MÂU"), idcard.Home, "")
	r := one(t, idcard.Shot{File: "a.jpg", Side: poor}, idcard.Shot{File: "b.jpg", Side: front()}, idcard.Shot{File: "c.jpg", Side: back()})
	looks(t, r, "Các ảnh trùng khác nhau: Họ tên")
	if r.Values[idcard.Name] != "NGUYỄN THỊ MẪU" || r.Values[idcard.Home] == "" {
		t.Fatalf("%q", r)
	}
	// On a tie the first by name, and what differs in the zone is named too.
	other := back()
	other.Zone.Born = "1990-01-16"
	r = one(t, idcard.Shot{File: "a.jpg", Side: front()}, idcard.Shot{File: "c10.jpg", Side: other}, idcard.Shot{File: "c2.jpg", Side: back()})
	looks(t, r, "Các ảnh trùng khác nhau: Ngày sinh")
	if r.Values[idcard.Born] != "1990-01-15" {
		t.Fatalf("%q", r)
	}
	// A picture with both sides counts for both.
	looks(t, one(t, idcard.Shot{File: "a.jpg", Side: both()}, idcard.Shot{File: "b.jpg", Side: back()}), "Có ảnh trùng")
}

func TestTheTwoSidesReadDifferently(t *testing.T) {
	other := altered(back(), idcard.Home, "Thôn Khác, Hà Nội")
	r := one(t, idcard.Shot{File: "a.jpg", Side: other}, idcard.Shot{File: "b.jpg", Side: front()})
	looks(t, r, "Các ảnh trùng khác nhau: Nơi thường trú / Nơi cư trú")
	if r.Values[idcard.Home] != front().Values[idcard.Home] {
		t.Fatalf("%q", r)
	}
	// Named once, however many pictures differ, and also when the pictures of each side agree.
	for _, shots := range [][]idcard.Shot{
		{{File: "a.jpg", Side: front()}, {File: "b.jpg", Side: other}, {File: "c.jpg", Side: altered(back(), idcard.Home, "Thôn Lạ")}},
		{{File: "a.jpg", Side: front()}, {File: "b.jpg", Side: other}, {File: "c.jpg", Side: other}},
	} {
		looks(t, one(t, shots...), "Các ảnh trùng khác nhau: Nơi thường trú / Nơi cư trú")
	}
	// The same reading written another way is not a difference.
	looks(t, one(t, idcard.Shot{File: "a.jpg", Side: front()}, idcard.Shot{File: "b.jpg", Side: altered(back(), idcard.Home, "SỐ 1 ĐƯỜNG MẪU HÀ NỘI")}))
}

func TestTwoCardsOfOnePerson(t *testing.T) {
	old, fresh := both(), altered(both(), idcard.Home, "Thôn Mới, Hà Nội")
	fresh.New = true
	rows := idcard.Merge([]idcard.Shot{{File: "a.jpg", Side: old}, {File: "b.jpg", Side: fresh}})
	if len(rows) != 2 {
		t.Fatalf("%q", rows)
	}
	for _, r := range rows {
		looks(t, r, "Người này có hai thẻ")
	}
	if rows[0].Values[idcard.Home] != "Số 1 Đường Mẫu, Hà Nội" || rows[1].Values[idcard.Home] != "Thôn Mới, Hà Nội" {
		t.Fatalf("%q", rows)
	}
	// Each still names the side it does not have.
	b := back()
	b.New = true
	rows = idcard.Merge([]idcard.Shot{{File: "a.jpg", Side: front()}, {File: "b.jpg", Side: b}})
	looks(t, rows[0], "Thiếu mặt sau", "Số căn cước chưa được xác nhận", "Người này có hai thẻ")
	looks(t, rows[1], "Thiếu mặt trước", "Số căn cước chưa được xác nhận", "Người này có hai thẻ")
}

func TestSexAndYearMustSuitTheNumber(t *testing.T) {
	s := altered(both(), idcard.Sex, "Nam")
	s.Zone.Sex = "Nam"
	looks(t, one(t, idcard.Shot{File: "a.jpg", Side: s}), "Giới tính không khớp số căn cước")
	// Also without a confirmed number. 2 in the 4th place is a man born in 2000 or later.
	f := altered(front(), idcard.Number, "000205000018")
	rows := idcard.Merge([]idcard.Shot{{File: "a.jpg", Side: f}})
	looks(t, rows[0], "Thiếu mặt sau", "Số căn cước chưa được xác nhận", "Năm sinh không khớp số căn cước", "Giới tính không khớp số căn cước")
}

func TestForeverIsNotCompared(t *testing.T) {
	r := one(t, idcard.Shot{File: "a.jpg", Side: altered(both(), idcard.Expires, idcard.Forever)})
	looks(t, r)
	if r.Values[idcard.Expires] != idcard.Forever || slices.Contains(r.Checked, "ngày hết hạn") {
		t.Fatalf("%q", r)
	}
}

func TestTroubleStaysVisible(t *testing.T) {
	many := both() // the zone was read, but it is not used
	many.Trouble, many.Values = idcard.ManyCards, map[idcard.Field]string{}
	rows := idcard.Merge([]idcard.Shot{{File: "a.jpg", Side: nil}, {File: "b.jpg", Side: &idcard.Side{Trouble: idcard.NotACard}}, {File: "c.jpg", Side: many},
		{File: "d.jpg", Side: &idcard.Side{Trouble: idcard.Unreadable}}})
	if len(rows) != 4 {
		t.Fatalf("%q", rows)
	}
	for i, want := range []string{"Không đọc được ảnh", "Không phải căn cước", "Có nhiều thẻ trong một ảnh", "Không đọc được ảnh"} {
		looks(t, rows[i], want)
		if len(rows[i].Values) != 0 || rows[i].Checked != nil || len(rows[i].Files) != 1 {
			t.Fatalf("%q", rows[i])
		}
	}
}

func TestRowsFollowTheNames(t *testing.T) {
	shots := []idcard.Shot{{File: "anh10.jpg", Side: nil}, {File: "anh2.jpg", Side: nil}}
	rows := idcard.Merge(shots)
	if rows[0].Files[0] != "anh2.jpg" || rows[1].Files[0] != "anh10.jpg" || shots[0].File != "anh10.jpg" {
		t.Fatalf("%q %v", rows, shots)
	}
}

// Photos from two folders can have the same name. They stay in the order they came, and are never taken for one.
func TestPhotosWithTheSameName(t *testing.T) {
	var shots []idcard.Shot
	want := map[string][]string{}
	for i := range 50 {
		file, number := fmt.Sprintf("%d.jpg", i*7%5), fmt.Sprintf("0001900000%02d", i)
		shots = append(shots, idcard.Shot{File: file, Side: altered(front(), idcard.Number, number)})
		want[file] = append(want[file], number)
	}
	got := map[string][]string{}
	for _, r := range idcard.Merge(shots) {
		got[r.Files[0]] = append(got[r.Files[0]], r.Values[idcard.Number])
	}
	if !maps.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("got %q, want %q", got, want)
	}
	if r := one(t, idcard.Shot{File: "a.jpg", Side: back()}, idcard.Shot{File: "a.jpg", Side: front()}); !slices.Equal(r.Files, []string{"a.jpg", "a.jpg"}) || r.Look != nil {
		t.Fatalf("%q", r)
	}
}

func TestTheWordsInEnglish(t *testing.T) {
	lang.Set(lang.English)
	t.Cleanup(func() { lang.Set(lang.Vietnamese) })
	r := one(t, idcard.Shot{File: "a.jpg", Side: altered(both(), idcard.Born, "1990-01-16")})
	looks(t, r, "The print and the machine-readable lines differ: Date of birth")
	if idcard.Title(idcard.Number) != "ID number" || !strings.Contains(strings.Join(r.Checked, "; "), "name (accents not checked)") {
		t.Fatalf("%q %q", idcard.Title(idcard.Number), r.Checked)
	}
}

func TestSmallLettersAreToldInTheRow(t *testing.T) {
	small := func(s *idcard.Side) *idcard.Side { s.Small = true; return s }
	want := "Chữ trên ảnh nhỏ, xem lại tên và địa chỉ"
	looks(t, one(t, idcard.Shot{File: "a.jpg", Side: small(front())}, idcard.Shot{File: "b.jpg", Side: back()}), want)
	looks(t, one(t, idcard.Shot{File: "a.jpg", Side: front()}, idcard.Shot{File: "b.jpg", Side: small(back())})) // no name or address on this back
}
