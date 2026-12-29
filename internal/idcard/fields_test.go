package idcard

import (
	"encoding/json"
	"maps"
	"math"
	"slices"
	"strings"
	"testing"

	"localai/internal/parsers"
)

// at is a line 30 dots high.
func at(text string, left, top, right float64) parsers.Spot {
	return parsers.Spot{Text: text, Left: left, Top: top, Right: right, Bottom: top + 30}
}

var oldFront = []parsers.Spot{
	at("CĂN CƯỚC CÔNG DÂN", 450, 110, 950), at("Số / No.: 000190000018", 400, 180, 900),
	at("Họ và tên / Full name:", 400, 230, 700), at("NGUYỄN THỊ MẪU", 400, 270, 720),
	at("Ngày sinh / Date of birth: 15/01/1990", 400, 310, 950),
	at("Giới tính / Sex: Nữ", 400, 350, 620), at("Quốc tịch / Nationality: Việt Nam", 640, 350, 1050),
	at("Quê quán / Place of origin:", 400, 390, 760), at("Xã Mẫu, Huyện Thử, Hà Nội", 400, 430, 850),
	at("Nơi thường trú / Place of residence: Số 1", 400, 470, 980),
	at("Có giá trị đến: 15/01/2030", 40, 505, 360), at("Đường Mẫu, Phường Thử, Hà Nội", 400, 510, 900),
}

var oldValues = map[Field]string{
	Number: "000190000018", Name: "NGUYỄN THỊ MẪU", Born: "1990-01-15", Sex: "Nữ", Nation: "Việt Nam",
	Origin: "Xã Mẫu, Huyện Thử, Hà Nội", Home: "Số 1 Đường Mẫu, Phường Thử, Hà Nội", Expires: "2030-01-15",
}

// with is the old front with the line that has this text replaced by others.
func with(text string, others ...parsers.Spot) []parsers.Spot {
	i := slices.IndexFunc(oldFront, func(s parsers.Spot) bool { return strings.Contains(s.Text, text) })
	return slices.Replace(slices.Clone(oldFront), i, i+1, others...)
}

// but is the values of the old front with one of them different, or missing when it is "".
func but(f Field, value string) map[Field]string {
	out := maps.Clone(oldValues)
	if out[f] = value; value == "" {
		delete(out, f)
	}
	return out
}

func same(t *testing.T, lines []parsers.Spot, values map[Field]string) {
	t.Helper()
	if s := Read(lines); s.Trouble != "" || !maps.Equal(s.Values, values) {
		t.Fatalf("%q %q", s.Trouble, s.Values)
	}
}

func TestTheFrontOfAChipCard(t *testing.T) {
	s := Read(oldFront)
	if !s.Front || s.Back || s.New || s.Zone != nil || !s.Known() {
		t.Fatal(s)
	}
	same(t, oldFront, oldValues)
}

func TestTheOrderOfTheLinesDoesNotMatter(t *testing.T) {
	lines := slices.Clone(oldFront)
	slices.Reverse(lines)
	same(t, lines, oldValues)
}

func TestTheBackOfAChipCard(t *testing.T) {
	s := Read([]parsers.Spot{
		at("Ngày, tháng, năm / Date, month, year: 01/06/2021", 400, 100, 1000),
		at(zone[0], 50, 500, 1000), at(zone[1], 50, 540, 1000), at(zone[2], 50, 580, 1000),
	})
	if s.Front || !s.Back || s.New || s.Zone == nil || s.Zone.Number != "000190000018" {
		t.Fatal(s)
	}
	if !maps.Equal(s.Values, map[Field]string{Issued: "2021-06-01"}) {
		t.Fatal(s.Values)
	}
}

var newBack = []parsers.Spot{
	at("Nơi cư trú / Place of residence:", 100, 100, 500), at("Số 1 Đường Mẫu, Hà Nội", 100, 140, 450),
	at("Nơi đăng ký khai sinh / Place of birth:", 100, 180, 600), at("Phường Thử, Hà Nội", 100, 220, 400),
	at("Ngày, tháng, năm cấp / Date of issue: 01/08/2024", 100, 260, 700),
	at("Ngày, tháng, năm hết hạn / Date of expiry: 15/01/2030", 100, 300, 750),
}

func TestTheBackOfTheNewCard(t *testing.T) {
	if s := Read(newBack); s.Front || !s.Back || !s.New {
		t.Fatal(s)
	}
	same(t, newBack, map[Field]string{Home: "Số 1 Đường Mẫu, Hà Nội", Origin: "Phường Thử, Hà Nội", Issued: "2024-08-01", Expires: "2030-01-15"})
}

func TestTheFrontOfTheNewCard(t *testing.T) {
	lines := []parsers.Spot{
		at("Số định danh cá nhân / Personal identification number", 400, 180, 1000), at("000190000018", 400, 220, 700),
		at("Họ, chữ đệm và tên khai sinh / Full name", 400, 260, 900), at("NGUYỄN THỊ MẪU", 400, 300, 720),
		at("Ngày, tháng, năm sinh / Date of birth", 400, 340, 760), at("Giới tính / Sex", 800, 340, 950),
		at("15/01/1990", 400, 380, 560), at("Nữ", 800, 380, 840),
		at("Quốc tịch / Nationality", 400, 420, 650), at("Việt Nam", 400, 460, 520),
	}
	if s := Read(lines); !s.Front || s.Back || !s.New {
		t.Fatal(s)
	}
	values := map[Field]string{Number: "000190000018", Name: "NGUYỄN THỊ MẪU", Born: "1990-01-15", Sex: "Nữ", Nation: "Việt Nam"}
	same(t, lines, values)
	// The two labels next to each other may come as one line.
	lines[4] = at("Ngày, tháng, năm sinh / Date of birth Giới tính / Sex", 400, 340, 950)
	same(t, slices.Delete(lines, 5, 6), values)
}

func TestAValueStandsUnderItsOwnLabel(t *testing.T) {
	same(t, []parsers.Spot{at("Quốc tịch / Nationality Giới tính / Sex", 400, 100, 800), at("Nữ", 700, 140, 740)}, map[Field]string{Sex: "Nữ"})
}

func TestAMachineLineIsNotAnAddress(t *testing.T) {
	for _, l := range zone { // alone it is no zone
		same(t, []parsers.Spot{at("Nơi cư trú:", 100, 100, 500), at("Số 1", 100, 140, 200), at(l, 100, 180, 900)}, map[Field]string{Home: "Số 1"})
	}
}

func TestLabelsWithReadingMistakes(t *testing.T) {
	lines := with("Họ và tên", at("Ho và tên / Fu11 name:", 400, 230, 700))
	lines[7] = at("Quê quan / Place of orlgin:", 400, 390, 760)
	same(t, lines, oldValues)
	same(t, with("Họ và tên", at("Họ và tên | Full name:", 400, 230, 700)), oldValues) // the "/" too
	same(t, with("Họ và tên", at("Họ và tên I Full name", 400, 230, 700)), oldValues)
	// Without the ":" nobody knows where the spoiled half of the label ends.
	same(t, with("Quê quán", at("Quê quán / P1aoe 0f 0r1g1n", 400, 390, 760)), but(Origin, ""))
}

func TestNothingIsGuessed(t *testing.T) {
	for _, number := range []string{"00019000O018", "00019000001", "0001900000180", "000190000018 1"} {
		same(t, with("Số / No", at("Số / No.: "+number, 400, 180, 900)), but(Number, ""))
	}
	for _, day := range []string{"35/01/1990", "15/01/19", "5/01/1990", "15/01/199O", "Không thời hạn"} {
		same(t, with("Ngày sinh", at("Ngày sinh / Date of birth: "+day, 400, 310, 950)), but(Born, ""))
	}
	same(t, with("Giới tính", at("Giới tính / Sex: Nir", 400, 350, 620)), but(Sex, ""))
	same(t, append(with("Số / No"), oldFront[1], at("Họ và tên: TRẦN VĂN THỬ", 400, 700, 900)), but(Name, "")) // two names, no telling which
}

func TestSpacesInTheNumber(t *testing.T) {
	same(t, with("Số / No", at("Số: 0001 9000 0018.", 400, 180, 900)), oldValues)
}

func TestACardWithoutAnEnd(t *testing.T) {
	for _, text := range []string{"Có giá trị đến: Không thời hạn", "Có giá trị đến: KHONG THOI HAN"} {
		same(t, with("Có giá trị đến", at(text, 40, 505, 360)), but(Expires, Forever))
	}
}

func TestAValueBesideItsLabel(t *testing.T) {
	number := parsers.Spot{Text: "000190000018", Left: 560, Top: 170, Right: 900, Bottom: 220} // larger type
	same(t, with("Số / No", at("Số / No.:", 400, 180, 550), number), oldValues)
	same(t, with("NGUYỄN", at("NGUYỄN THỊ", 720, 228, 900), at("MẪU", 400, 270, 480)), oldValues) // beside the label and below it
	// The two halves of a label may come apart too.
	same(t, with("Nơi thường trú", at("Nơi thường trú /", 400, 470, 600), at("Place of residence: Số 1", 610, 470, 980)), oldValues)
	same(t, with("Họ và tên", at("Họ và tên /", 400, 230, 540), at("Fu11 name:", 550, 230, 700)), oldValues)
}

func TestTheNearestLineBelowOnly(t *testing.T) {
	lines := with("Ngày sinh", at("Ngày sinh / Date of birth:", 400, 310, 750))
	same(t, lines, but(Born, "")) // the next label comes first
	same(t, []parsers.Spot{at("Ngày sinh:", 400, 100, 700), at("x", 400, 140, 500), at("15/01/1990", 400, 180, 600)}, nil)
	same(t, []parsers.Spot{at("Ngày sinh: 35/01/1990", 400, 100, 700), at("15/01/1990", 400, 140, 600)}, nil) // something was on the row
}

func TestAnAddressIsNotANumber(t *testing.T) {
	for _, street := range []string{"Số 1 Đường Mẫu", "Số 12/34/56 Đường 3/2, Phường 12, Quận 10"} {
		lines := with("Nơi thường trú", at("Nơi thường trú / Place of residence:", 400, 440, 980), at(street, 400, 475, 800))
		same(t, lines, but(Home, street+" Đường Mẫu, Phường Thử, Hà Nội"))
	}
}

func TestAWideAddressUnderAShortLabel(t *testing.T) {
	wide := "Thôn Mẫu, Xã Mẫu, Huyện Thử,"
	same(t, with("Xã Mẫu", at(wide, 400, 420, 1200), at("Hà Nội", 400, 450, 500)), but(Origin, wide+" Hà Nội"))
}

func TestSeveralLabelsInALine(t *testing.T) {
	lines := with("Giới tính", at("Giới tính / Sex: Nữ Quốc tịch / Nationality: Việt Nam", 400, 350, 1050))
	same(t, slices.Delete(lines, 6, 7), oldValues)
	same(t, slices.Replace(lines, 5, 6, at("Giới tính / Sex:", 400, 350, 560), at("Nữ Quốc tịch / Nationality: Việt Nam", 570, 350, 1050)), oldValues)
}

func TestALabelIsWholeWords(t *testing.T) {
	if s := Read([]parsers.Spot{at("Sexton Unisex", 0, 0, 500)}); s.Known() {
		t.Fatal(s)
	}
}

func TestANameLikeALabel(t *testing.T) {
	name := "TRẦN QUỐC BÍCH" // one letter away from "quoc tich"
	same(t, with("NGUYỄN", at(name, 400, 270, 720)), but(Name, name))
	same(t, []parsers.Spot{at("Họ và tên: "+name, 0, 0, 500)}, map[Field]string{Name: name})
}

func TestOtherPictures(t *testing.T) {
	for _, lines := range [][]parsers.Spot{nil, {at("HOÁ ĐƠN", 0, 0, 100)}, {at("Số 1 Đường Mẫu", 0, 0, 100)}} {
		if s := Read(lines); s.Trouble != NotACard || s.Known() || len(s.Values) != 0 {
			t.Fatal(s)
		}
	}
	for _, label := range []string{"Ngày sinh", "Đặc điểm nhân dạng / Personal identification:"} {
		if s := Read([]parsers.Spot{at(label, 0, 0, 100)}); !s.Known() || s.Trouble != "" {
			t.Fatal(s)
		}
	}
	two := append(slices.Clone(oldFront), at("Số / No.: 000190000019", 400, 800, 900))
	if s := Read(two); s.Trouble != ManyCards || !s.Known() || len(s.Values) != 0 {
		t.Fatal(s)
	}
	same(t, append(slices.Clone(oldFront), at("Số / No.: 000190000018", 400, 800, 900)), oldValues) // twice the same
}

func TestASideIsKeptAsJSON(t *testing.T) {
	raw, err := json.Marshal(Side{Front: true, Values: map[Field]string{Sex: "Nam"}, Zone: &Zone{Number: "000190000018"}})
	want := `{"front":true,"back":false,"new":false,"values":{"sex":"Nam"},"zone":{"number":"000190000018","born":"","sex":"","expires":"","name":""},"trouble":""}`
	if err != nil || string(raw) != want {
		t.Fatal(string(raw), err)
	}
}

func TestAnyLinesAreSafe(t *testing.T) {
	nan, long := math.NaN(), strings.Repeat("ữ số Họ và tên: ", 20000)
	for _, text := range []string{"", " ", "\xff\xfe", "́", "Họ và tên:\xff", "Họ và tên", "Số", long, strings.Repeat("ẫ", 100000)} {
		for _, s := range []parsers.Spot{{}, {Left: nan, Top: nan, Right: nan, Bottom: nan}, {Left: math.Inf(-1), Right: math.Inf(1)}, at("", 5, 5, 5)} {
			s.Text = text
			for f, v := range Read([]parsers.Spot{s, at("Họ và tên", 0, 0, 0), s, at("x", 0, 40, 0)}).Values {
				if n := len([]rune(v)); n > 300 {
					t.Fatal(f, n)
				}
			}
		}
	}
	if v := Read([]parsers.Spot{at("Họ và tên: "+strings.Repeat("ẫ", 500), 0, 0, 100)}).Values[Name]; v != strings.Repeat("ẫ", 300) {
		t.Fatal(len([]rune(v)))
	}
}

func TestMarksTypedApart(t *testing.T) {
	// "ê", "ọ" and "à" as a letter and a mark
	same(t, []parsers.Spot{at("Ho\u0323 va\u0300 te\u0302n\u0301: MAU", 0, 0, 100)}, map[Field]string{Name: "MAU"})
}
