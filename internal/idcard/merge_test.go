package idcard

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"localai/internal/lang"
)

const fake = "000190000018" // 4th digit 1: a woman born in the 1900s

// front and back are the two sides of one old card, as Read gives them.
func front() *Side {
	return &Side{Front: true, Values: map[Field]string{
		Number: fake, Name: "NGUYỄN THỊ MẪU", Born: "1990-01-15", Sex: "Nữ", Nation: "Việt Nam",
		Origin: "Xã Mẫu, Hà Nội", Home: "Số 1 Đường Mẫu, Hà Nội", Expires: "2030-01-15",
	}}
}

func back() *Side {
	return &Side{Back: true, Values: map[Field]string{Issued: "2021-03-04"},
		Zone: &Zone{Number: fake, Born: "1990-01-15", Sex: "Nữ", Expires: "2030-01-15", Name: "NGUYEN THI MAU"}}
}

// both is one picture with the two sides.
func both() *Side {
	s := front()
	b := back()
	s.Back, s.Zone, s.Values[Issued] = true, b.Zone, b.Values[Issued]
	return s
}

// altered is a side with one printed value different, or missing when it is "".
func altered(s *Side, f Field, value string) *Side {
	if s.Values[f] = value; value == "" {
		delete(s.Values, f)
	}
	return s
}

func one(t *testing.T, shots ...Shot) Row {
	t.Helper()
	rows := Merge(shots)
	if len(rows) != 1 {
		t.Fatalf("%d rows: %q", len(rows), rows)
	}
	return rows[0]
}

func looks(t *testing.T, r Row, want ...string) {
	t.Helper()
	if !slices.Equal(r.Look, want) {
		t.Fatalf("Look is %q, want %q", r.Look, want)
	}
}

var allChecked = []string{"số căn cước", "họ tên (chưa đối chiếu dấu)", "ngày sinh", "giới tính", "ngày hết hạn"}

func TestTwoSidesBecomeOneRow(t *testing.T) {
	r := one(t, Shot{"b.jpg", back()}, Shot{"a.jpg", front()})
	looks(t, r)
	want := maps.Clone(front().Values)
	want[Issued] = "2021-03-04"
	if !maps.Equal(r.Values, want) || len(r.Values) != len(Fields) || !slices.Equal(r.Checked, allChecked) || !slices.Equal(r.Files, []string{"a.jpg", "b.jpg"}) {
		t.Fatalf("%q", r)
	}
}

func TestTheZoneWins(t *testing.T) {
	r := one(t, Shot{"a.jpg", altered(both(), Born, "1990-01-16")})
	looks(t, r, "Chữ in và dòng máy đọc khác nhau: Ngày sinh")
	if r.Values[Born] != "1990-01-15" || slices.Contains(r.Checked, "ngày sinh") {
		t.Fatalf("%q", r)
	}
}

func TestTheFirstDigitsHaveNoCheck(t *testing.T) {
	s := both()
	s.Zone.Number = "008190000018"
	r := one(t, Shot{"a.jpg", s})
	looks(t, r, "Số căn cước chưa được xác nhận", "Chữ in và dòng máy đọc khác nhau: Số căn cước")
	if r.Values[Number] != fake || slices.Contains(r.Checked, "số căn cước") {
		t.Fatalf("%q", r)
	}
}

func TestTheLastDigitsFollowTheZone(t *testing.T) {
	r := one(t, Shot{"a.jpg", altered(both(), Number, "000190000019")})
	looks(t, r, "Số căn cước chưa được xác nhận", "Chữ in và dòng máy đọc khác nhau: Số căn cước")
	if r.Values[Number] != fake {
		t.Fatalf("%q", r)
	}
}

func TestAWrongPrintedNumberIsNeverClean(t *testing.T) {
	rows := Merge([]Shot{{"a.jpg", altered(front(), Number, "000190000019")}, {"b.jpg", back()}})
	if len(rows) != 2 || len(rows[0].Look) == 0 || len(rows[1].Look) == 0 {
		t.Fatalf("%q", rows)
	}
}

func TestAForeignBackStaysAlone(t *testing.T) {
	b := back()
	b.Zone = nil
	rows := Merge([]Shot{{"a.jpg", front()}, {"b.jpg", b}})
	if len(rows) != 2 {
		t.Fatalf("%q", rows)
	}
	looks(t, rows[0], "Thiếu mặt sau", "Số căn cước chưa được xác nhận")
	looks(t, rows[1], "Không biết của ai")
	if rows[1].Values[Issued] != "2021-03-04" {
		t.Fatalf("%q", rows[1])
	}
}

func TestAFrontWithoutANumber(t *testing.T) {
	rows := Merge([]Shot{{"a.jpg", altered(front(), Number, "")}, {"b.jpg", altered(front(), Number, "")}})
	if len(rows) != 2 {
		t.Fatalf("%q", rows)
	}
	for _, r := range rows {
		looks(t, r, "Không đọc được đủ 12 số căn cước")
	}
}

// A picture where only a few labels were read is taken for a front, and one with both sides is not only a back.
func TestAPictureWithoutASide(t *testing.T) {
	r := one(t, Shot{"a.jpg", &Side{Values: map[Field]string{Number: fake}}}, Shot{"b.jpg", back()})
	looks(t, r, "Chưa đọc được: Họ tên, Quốc tịch, Quê quán / Nơi đăng ký khai sinh, Nơi thường trú / Nơi cư trú, Ngày hết hạn")
	rows := Merge([]Shot{{"a.jpg", &Side{Values: map[Field]string{}}}})
	looks(t, rows[0], "Không đọc được đủ 12 số căn cước")
}

func TestOnlyTheZoneHasTheNumber(t *testing.T) {
	r := one(t, Shot{"a.jpg", back()})
	looks(t, r, "Thiếu mặt trước", "Số căn cước chưa được xác nhận")
	// Born and sex come from the zone, the last day and the name do not.
	want := map[Field]string{Number: fake, Born: "1990-01-15", Sex: "Nữ", Issued: "2021-03-04"}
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
		s := altered(both(), Name, c.print)
		s.Zone.Name = c.zone
		r := one(t, Shot{"a.jpg", s})
		if r.Values[Name] != c.print || slices.Contains(r.Checked, "họ tên (chưa đối chiếu dấu)") != c.same {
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
	rows := Merge([]Shot{{"a.jpg", front()}, {"a (1).jpg", front()}, {"b.jpg", back()}})
	if len(rows) != 1 {
		t.Fatalf("%q", rows)
	}
	looks(t, rows[0], "Có ảnh trùng")
	if !slices.Equal(rows[0].Files, []string{"a (1).jpg", "a.jpg", "b.jpg"}) {
		t.Fatalf("%q", rows[0])
	}
}

func TestTheFullerPhotoIsUsed(t *testing.T) {
	poor := altered(altered(front(), Name, "NGUYỄN THỊ MÂU"), Home, "")
	r := one(t, Shot{"a.jpg", poor}, Shot{"b.jpg", front()}, Shot{"c.jpg", back()})
	looks(t, r, "Các ảnh trùng khác nhau: Họ tên")
	if r.Values[Name] != "NGUYỄN THỊ MẪU" || r.Values[Home] == "" {
		t.Fatalf("%q", r)
	}
	// On a tie the first by name, and what differs in the zone is named too.
	other := back()
	other.Zone.Born = "1990-01-16"
	r = one(t, Shot{"a.jpg", front()}, Shot{"c10.jpg", other}, Shot{"c2.jpg", back()})
	looks(t, r, "Các ảnh trùng khác nhau: Ngày sinh")
	if r.Values[Born] != "1990-01-15" {
		t.Fatalf("%q", r)
	}
	// A picture with both sides counts for both.
	looks(t, one(t, Shot{"a.jpg", both()}, Shot{"b.jpg", back()}), "Có ảnh trùng")
}

func TestTheTwoSidesReadDifferently(t *testing.T) {
	other := altered(back(), Home, "Thôn Khác, Hà Nội")
	r := one(t, Shot{"a.jpg", other}, Shot{"b.jpg", front()})
	looks(t, r, "Các ảnh trùng khác nhau: Nơi thường trú / Nơi cư trú")
	if r.Values[Home] != front().Values[Home] {
		t.Fatalf("%q", r)
	}
	// Named once, however many pictures differ, and also when the pictures of each side agree.
	for _, shots := range [][]Shot{
		{{"a.jpg", front()}, {"b.jpg", other}, {"c.jpg", altered(back(), Home, "Thôn Lạ")}},
		{{"a.jpg", front()}, {"b.jpg", other}, {"c.jpg", other}},
	} {
		looks(t, one(t, shots...), "Các ảnh trùng khác nhau: Nơi thường trú / Nơi cư trú")
	}
	// The same reading written another way is not a difference.
	looks(t, one(t, Shot{"a.jpg", front()}, Shot{"b.jpg", altered(back(), Home, "SỐ 1 ĐƯỜNG MẪU HÀ NỘI")}))
}

func TestTwoCardsOfOnePerson(t *testing.T) {
	old, fresh := both(), altered(both(), Home, "Thôn Mới, Hà Nội")
	fresh.New = true
	rows := Merge([]Shot{{"a.jpg", old}, {"b.jpg", fresh}})
	if len(rows) != 2 {
		t.Fatalf("%q", rows)
	}
	for _, r := range rows {
		looks(t, r, "Người này có hai thẻ")
	}
	if rows[0].Values[Home] != "Số 1 Đường Mẫu, Hà Nội" || rows[1].Values[Home] != "Thôn Mới, Hà Nội" {
		t.Fatalf("%q", rows)
	}
	// Each still names the side it does not have.
	b := back()
	b.New = true
	rows = Merge([]Shot{{"a.jpg", front()}, {"b.jpg", b}})
	looks(t, rows[0], "Thiếu mặt sau", "Số căn cước chưa được xác nhận", "Người này có hai thẻ")
	looks(t, rows[1], "Thiếu mặt trước", "Số căn cước chưa được xác nhận", "Người này có hai thẻ")
}

func TestSexAndYearMustSuitTheNumber(t *testing.T) {
	s := altered(both(), Sex, "Nam")
	s.Zone.Sex = "Nam"
	looks(t, one(t, Shot{"a.jpg", s}), "Giới tính không khớp số căn cước")
	// Also without a confirmed number. 2 in the 4th place is a man born in 2000 or later.
	f := altered(front(), Number, "000205000018")
	rows := Merge([]Shot{{"a.jpg", f}})
	looks(t, rows[0], "Thiếu mặt sau", "Số căn cước chưa được xác nhận", "Năm sinh không khớp số căn cước", "Giới tính không khớp số căn cước")
}

func TestForeverIsNotCompared(t *testing.T) {
	r := one(t, Shot{"a.jpg", altered(both(), Expires, Forever)})
	looks(t, r)
	if r.Values[Expires] != Forever || slices.Contains(r.Checked, "ngày hết hạn") {
		t.Fatalf("%q", r)
	}
}

func TestTroubleStaysVisible(t *testing.T) {
	many := both() // the zone was read, but it is not used
	many.Trouble, many.Values = ManyCards, map[Field]string{}
	rows := Merge([]Shot{{"a.jpg", nil}, {"b.jpg", &Side{Trouble: NotACard}}, {"c.jpg", many}})
	if len(rows) != 3 {
		t.Fatalf("%q", rows)
	}
	for i, want := range []string{"Không đọc được ảnh", "Không phải căn cước", "Có nhiều thẻ trong một ảnh"} {
		looks(t, rows[i], want)
		if len(rows[i].Values) != 0 || rows[i].Checked != nil || len(rows[i].Files) != 1 {
			t.Fatalf("%q", rows[i])
		}
	}
}

func TestRowsFollowTheNames(t *testing.T) {
	shots := []Shot{{"anh10.jpg", nil}, {"anh2.jpg", nil}}
	rows := Merge(shots)
	if rows[0].Files[0] != "anh2.jpg" || rows[1].Files[0] != "anh10.jpg" || shots[0].File != "anh10.jpg" {
		t.Fatalf("%q %v", rows, shots)
	}
}

func TestTheWordsInEnglish(t *testing.T) {
	lang.Set(lang.English)
	t.Cleanup(func() { lang.Set(lang.Vietnamese) })
	r := one(t, Shot{"a.jpg", altered(both(), Born, "1990-01-16")})
	looks(t, r, "The print and the machine-readable lines differ: Date of birth")
	if Title(Number) != "ID number" || !strings.Contains(strings.Join(r.Checked, "; "), "name (accents not checked)") {
		t.Fatalf("%q %q", Title(Number), r.Checked)
	}
}
