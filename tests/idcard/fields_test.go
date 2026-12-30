package idcard_test

import (
	"encoding/json"
	"maps"
	"math"
	"slices"
	"strings"
	"testing"

	"localai/internal/idcard"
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

var oldValues = map[idcard.Field]string{
	idcard.Number: "000190000018", idcard.Name: "NGUYỄN THỊ MẪU", idcard.Born: "1990-01-15", idcard.Sex: "Nữ", idcard.Nation: "Việt Nam",
	idcard.Origin: "Xã Mẫu, Huyện Thử, Hà Nội", idcard.Home: "Số 1 Đường Mẫu, Phường Thử, Hà Nội", idcard.Expires: "2030-01-15",
}

// with is the old front with the line that has this text replaced by others.
func with(text string, others ...parsers.Spot) []parsers.Spot {
	i := slices.IndexFunc(oldFront, func(s parsers.Spot) bool { return strings.Contains(s.Text, text) })
	return slices.Replace(slices.Clone(oldFront), i, i+1, others...)
}

// but is the values of the old front with one of them different, or missing when it is "".
func but(f idcard.Field, value string) map[idcard.Field]string {
	out := maps.Clone(oldValues)
	if out[f] = value; value == "" {
		delete(out, f)
	}
	return out
}

func same(t *testing.T, lines []parsers.Spot, values map[idcard.Field]string) {
	t.Helper()
	if s := idcard.Read(lines); s.Trouble != "" || !maps.Equal(s.Values, values) {
		t.Fatalf("%q %q", s.Trouble, s.Values)
	}
}

func TestTheFrontOfAChipCard(t *testing.T) {
	s := idcard.Read(oldFront)
	if !s.Front || s.Back || s.New || s.Zone != nil || s.Trouble != "" {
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
	s := idcard.Read([]parsers.Spot{
		at("Ngày, tháng, năm / Date, month, year: 01/06/2021", 400, 100, 1000),
		at(zone[0], 50, 500, 1000), at(zone[1], 50, 540, 1000), at(zone[2], 50, 580, 1000),
	})
	if s.Front || !s.Back || s.New || s.Zone == nil || s.Zone.Number != "000190000018" {
		t.Fatal(s)
	}
	if !maps.Equal(s.Values, map[idcard.Field]string{idcard.Issued: "2021-06-01"}) {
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
	if s := idcard.Read(newBack); s.Front || !s.Back || !s.New {
		t.Fatal(s)
	}
	same(t, newBack, map[idcard.Field]string{idcard.Home: "Số 1 Đường Mẫu, Hà Nội", idcard.Origin: "Phường Thử, Hà Nội", idcard.Issued: "2024-08-01", idcard.Expires: "2030-01-15"})
}

func TestTheNewCardIsKnownByItsEnglishLabels(t *testing.T) {
	back := []parsers.Spot{at("Place of residence:", 100, 100, 500), at("Place of birth:", 100, 180, 600), at("Date of issue: 01/08/2024", 100, 260, 700)}
	if s := idcard.Read(back); !s.New {
		t.Error(s)
	}
}

func TestAMoleDoesNotMakeAChipCardNew(t *testing.T) {
	for _, text := range []string{"Đặc điểm nhân dạng / Personal identification: Nám má phải", "Đặc điểm nhân dạng / Personal identification: Nét ruồi C 1cm", "Personal identification: Nếp nhăn"} {
		if s := idcard.Read([]parsers.Spot{at(text, 100, 100, 900), at(zone[0], 50, 500, 1000), at(zone[1], 50, 540, 1000), at(zone[2], 50, 580, 1000)}); s.New || !s.Back {
			t.Error(text, s)
		}
	}
}

func TestTheFrontOfTheNewCard(t *testing.T) {
	lines := []parsers.Spot{
		at("Số định danh cá nhân / Personal identification number", 400, 180, 1000), at("000190000018", 400, 220, 700),
		at("Họ, chữ đệm và tên khai sinh / Full name", 400, 260, 900), at("NGUYỄN THỊ MẪU", 400, 300, 720),
		at("Ngày, tháng, năm sinh / Date of birth", 400, 340, 760), at("Giới tính / Sex", 800, 340, 950),
		at("15/01/1990", 400, 380, 560), at("Nữ", 800, 380, 840),
		at("Quốc tịch / Nationality", 400, 420, 650), at("Việt Nam", 400, 460, 520),
	}
	if s := idcard.Read(lines); !s.Front || s.Back || !s.New {
		t.Fatal(s)
	}
	values := map[idcard.Field]string{idcard.Number: "000190000018", idcard.Name: "NGUYỄN THỊ MẪU", idcard.Born: "1990-01-15", idcard.Sex: "Nữ", idcard.Nation: "Việt Nam"}
	same(t, lines, values)
	// The two labels next to each other may come as one line.
	lines[4] = at("Ngày, tháng, năm sinh / Date of birth Giới tính / Sex", 400, 340, 950)
	same(t, slices.Delete(lines, 5, 6), values)
}

func TestAValueStandsUnderItsOwnLabel(t *testing.T) {
	same(t, []parsers.Spot{at("Quốc tịch / Nationality Giới tính / Sex", 400, 100, 800), at("Nữ", 700, 140, 740)}, map[idcard.Field]string{idcard.Sex: "Nữ"})
}

func TestAMachineLineIsNotAnAddress(t *testing.T) {
	for _, l := range zone { // alone it is no zone
		same(t, []parsers.Spot{at("Nơi cư trú:", 100, 100, 500), at("Số 1", 100, 140, 200), at(l, 100, 180, 900)}, map[idcard.Field]string{idcard.Home: "Số 1"})
	}
}

func TestNothingIsGuessed(t *testing.T) {
	for _, number := range []string{"00019000O018", "00019000001", "0001900000180", "000190000018 1"} {
		same(t, with("Số / No", at("Số / No.: "+number, 400, 180, 900)), but(idcard.Number, ""))
	}
	for _, day := range []string{"35/01/1990", "15/01/19", "5/01/1990", "15/01/199O", "Không thời hạn"} {
		same(t, with("Ngày sinh", at("Ngày sinh / Date of birth: "+day, 400, 310, 950)), but(idcard.Born, ""))
	}
	same(t, with("Giới tính", at("Giới tính / Sex: Nir", 400, 350, 620)), but(idcard.Sex, ""))
	same(t, append(with("Số / No"), oldFront[1], at("Họ và tên: TRẦN VĂN THỬ", 400, 700, 900)), but(idcard.Name, "")) // two names, no telling which
}

func TestSpacesInTheNumber(t *testing.T) {
	same(t, with("Số / No", at("Số: 0001 9000 0018.", 400, 180, 900)), oldValues)
}

func TestACardWithoutAnEnd(t *testing.T) {
	for _, text := range []string{"Có giá trị đến: Không thời hạn", "Có giá trị đến: KHONG THOI HAN"} {
		same(t, with("Có giá trị đến", at(text, 40, 505, 360)), but(idcard.Expires, idcard.Forever))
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
	same(t, lines, but(idcard.Born, "")) // the next label comes first
	same(t, []parsers.Spot{at("Ngày sinh:", 400, 100, 700), at("x", 400, 140, 500), at("15/01/1990", 400, 180, 600)}, nil)
	same(t, []parsers.Spot{at("Ngày sinh: 35/01/1990", 400, 100, 700), at("15/01/1990", 400, 140, 600)}, nil) // something was on the row
}

func TestAnAddressIsNotANumber(t *testing.T) {
	for _, street := range []string{"Số 1 Đường Mẫu", "Số 12/34/56 Đường 3/2, Phường 12, Quận 10"} {
		lines := with("Nơi thường trú", at("Nơi thường trú / Place of residence:", 400, 440, 980), at(street, 400, 475, 800))
		same(t, lines, but(idcard.Home, street+" Đường Mẫu, Phường Thử, Hà Nội"))
	}
}

func TestAWideAddressUnderAShortLabel(t *testing.T) {
	wide := "Thôn Mẫu, Xã Mẫu, Huyện Thử,"
	same(t, with("Xã Mẫu", at(wide, 400, 420, 1200), at("Hà Nội", 400, 450, 500)), but(idcard.Origin, wide+" Hà Nội"))
}

func TestSeveralLabelsInALine(t *testing.T) {
	lines := with("Giới tính", at("Giới tính / Sex: Nữ Quốc tịch / Nationality: Việt Nam", 400, 350, 1050))
	same(t, slices.Delete(lines, 6, 7), oldValues)
	same(t, slices.Replace(lines, 5, 6, at("Giới tính / Sex:", 400, 350, 560), at("Nữ Quốc tịch / Nationality: Việt Nam", 570, 350, 1050)), oldValues)
}

func TestOtherPictures(t *testing.T) {
	for _, lines := range [][]parsers.Spot{nil, {at("HOÁ ĐƠN", 0, 0, 100)}, {at("Số 1 Đường Mẫu", 0, 0, 100)}} {
		if s := idcard.Read(lines); s.Trouble != idcard.NotACard || len(s.Values) != 0 {
			t.Fatal(s)
		}
	}
	for _, label := range []string{"Ngày sinh", "Đặc điểm nhân dạng / Personal identification:"} {
		if s := idcard.Read([]parsers.Spot{at(label, 0, 0, 100)}); s.Trouble != "" {
			t.Fatal(s)
		}
	}
	two := append(slices.Clone(oldFront), at("Số / No.: 000190000019", 400, 800, 900))
	if s := idcard.Read(two); s.Trouble != idcard.ManyCards || len(s.Values) != 0 {
		t.Fatal(s)
	}
	same(t, append(slices.Clone(oldFront), at("Số / No.: 000190000018", 400, 800, 900)), oldValues) // twice the same
}

func TestASideIsKeptAsJSON(t *testing.T) {
	raw, err := json.Marshal(idcard.Side{Front: true, Values: map[idcard.Field]string{idcard.Sex: "Nam"}, Zone: &idcard.Zone{Number: "000190000018"}})
	want := `{"front":true,"back":false,"new":false,"values":{"sex":"Nam"},"zone":{"number":"000190000018","born":"","sex":"","expires":"","name":""},"seen":"","small":false,"trouble":""}`
	if err != nil || string(raw) != want {
		t.Fatal(string(raw), err)
	}
}

func TestAnyLinesAreSafe(t *testing.T) {
	nan, long := math.NaN(), strings.Repeat("ữ số Họ và tên: ", 20000)
	for _, text := range []string{"", " ", "\xff\xfe", "́", "Họ và tên:\xff", "Họ và tên", "Số", long, strings.Repeat("ẫ", 100000)} {
		for _, s := range []parsers.Spot{{}, {Left: nan, Top: nan, Right: nan, Bottom: nan}, {Left: math.Inf(-1), Right: math.Inf(1)}, at("", 5, 5, 5)} {
			s.Text = text
			for f, v := range idcard.Read([]parsers.Spot{s, at("Họ và tên", 0, 0, 0), s, at("x", 0, 40, 0)}).Values {
				if n := len([]rune(v)); n > 300 {
					t.Fatal(f, n)
				}
			}
		}
	}
	if v := idcard.Read([]parsers.Spot{at("Họ và tên: "+strings.Repeat("ẫ", 500), 0, 0, 100)}).Values[idcard.Name]; v != strings.Repeat("ẫ", 300) {
		t.Fatal(len([]rune(v)))
	}
}

func TestAValueInSeveralPieces(t *testing.T) {
	name := with("NGUYỄN")
	i := 2 // the line of the Name label
	for _, pieces := range [][]parsers.Spot{
		{at("Họ và tên:", 400, 230, 540), at("NGUYỄN THỊ", 550, 230, 720), at("MẪU", 730, 230, 800)},
		{at("Họ và tên: NGUYỄN", 400, 230, 640), at("THỊ MẪU", 650, 230, 800)},
	} {
		same(t, slices.Replace(slices.Clone(name), i, i+1, pieces...), oldValues)
	}
	same(t, with("Quốc tịch", at("Quốc tịch / Nationality: Việt", 640, 350, 950), at("Nam", 960, 350, 1050)), oldValues)
	same(t, with("Nơi thường trú", at("Nơi thường trú / Place of residence: Số 1", 400, 470, 980), at("Tổ 2 Khu 3", 990, 470, 1150)),
		but(idcard.Home, "Số 1 Tổ 2 Khu 3 Đường Mẫu, Phường Thử, Hà Nội"))
	same(t, with("Xã Mẫu", at("Xã Mẫu,", 400, 430, 520), at("Huyện Thử, Hà Nội", 530, 430, 850)), oldValues)
	// A tilted card: each piece stands a little higher than the one before it.
	same(t, with("Xã Mẫu", at("Xã Mẫu,", 400, 436, 520), at("Huyện Thử,", 530, 424, 700), at("Hà Nội", 710, 412, 850)), oldValues)
	// Tilted the other way, until the last piece is no longer beside the first.
	same(t, []parsers.Spot{at("Quê quán:", 0, 0, 900), at("Xã Mẫu,", 0, 40, 200), at("Huyện Thử,", 210, 54, 400), at("Tỉnh Mẫu,", 410, 68, 600), at("Hà Nội", 0, 90, 100)}, map[idcard.Field]string{idcard.Origin: "Xã Mẫu, Huyện Thử, Tỉnh Mẫu, Hà Nội"})
	// What stands to the left is not part of the address, whatever its pieces are.
	same(t, with("Có giá trị đến", at("Có giá trị đến:", 40, 505, 220), at("15/01/2030", 230, 505, 360)), oldValues)
}

func TestAPieceBehindTheNextLabelIsNotTaken(t *testing.T) {
	for _, label := range []string{"Ngày, tháng, năm cấp:", "Ngàv cẩp / Date of issue:"} {
		same(t, []parsers.Spot{at("Quốc tịch:", 0, 0, 100), at("Việt Nam", 110, 0, 200), at(label, 210, 0, 400), at("x", 410, 0, 420)}, map[idcard.Field]string{idcard.Nation: "Việt Nam"})
	}
	same(t, []parsers.Spot{at("Nơi cư trú: Số 1", 0, 0, 200), at("Qu0c tjch: Việt Nam", 210, 0, 400)}, map[idcard.Field]string{idcard.Home: "Số 1"})
	same(t, []parsers.Spot{at("Quê quán:", 0, 0, 200), at("Hà Nội", 0, 40, 100), at("Qu0c tjch: Việt Nam", 110, 40, 300)}, nil) // the whole row is suspect
}

func TestOnlyWhatStandsNear(t *testing.T) {
	stranger := at("CỤC TRƯỞNG CỤC CẢNH SÁT", 1100, 230, 1500)
	same(t, append(slices.Clone(oldFront), stranger), oldValues)
	for _, text := range []string{"Nốt ruồi C: 1cm", "Scanned with CamApp"} {
		same(t, append(slices.Clone(oldFront), at(text, 400, 700, 800)), oldValues)
	}
	same(t, []parsers.Spot{at("Quốc tịch / Nationality:", 400, 100, 700), at("x", 400, 650, 500)}, nil)
	same(t, []parsers.Spot{at("Số định danh cá nhân:", 0, 0, 100), at("000190000018", 300, 0, 500)}, nil)

	// 30 dots high, so 90 to the right and 45 down; the taller of two lines counts.
	near := func(right, down, high float64) map[idcard.Field]string {
		below := at("Hà Nội", 0, 30+down, 100)
		below.Bottom = below.Top + high
		return idcard.Read([]parsers.Spot{at("Quê quán: Xã Mẫu,", 0, 0, 100), at("Huyện Thử,", 100+right, 0, 300+right), below}).Values
	}
	for _, c := range []struct {
		right, down, high float64
		want              string
	}{
		{90, 45, 30, "Xã Mẫu, Huyện Thử, Hà Nội"},
		{91, 45, 30, "Xã Mẫu, Hà Nội"},
		{90, 46, 30, "Xã Mẫu, Huyện Thử"},
		{90, 46, 40, "Xã Mẫu, Huyện Thử, Hà Nội"},
	} {
		if got := near(c.right, c.down, c.high)[idcard.Origin]; got != c.want {
			t.Fatal(c, got)
		}
	}
}

func TestALabelReadTooBadlyEndsTheValue(t *testing.T) {
	same(t, with("Ngày sinh", at("Ngàv sjnh / Dote of blrlh: 15/01/1990", 400, 310, 950)), but(idcard.Born, ""))
	same(t, with("Quốc tịch", at("Qu0c tjch: Việt Nam", 640, 350, 1050)), but(idcard.Nation, ""))
}

func TestWhatIsNotAName(t *testing.T) {
	for _, name := range []string{"NGUYỄN TH1 MẪU", "NGUYỄN/MẪU", "NGUYỄN: MẪU"} {
		same(t, []parsers.Spot{at("Họ và tên: "+name, 0, 0, 500)}, nil)
	}
	same(t, with("Ngày sinh", at("Ngàv sjnh 15/01/1990", 400, 310, 950)), func() map[idcard.Field]string {
		out := but(idcard.Born, "")
		delete(out, idcard.Name)
		return out
	}())
}

func TestALabelReadTooBadlyBesideAnEmptyOne(t *testing.T) {
	same(t, []parsers.Spot{at("Quê quán:", 0, 0, 100), at("Qu0c tjch: Việt Nam", 110, 0, 300)}, nil)
	same(t, []parsers.Spot{at("Quốc tịch:", 0, 0, 100), at("Gi0i tjnh: Nữ", 110, 0, 300)}, nil)
	same(t, []parsers.Spot{at("Quê quán:", 0, 0, 100), at("Qu0c tjch: Việt Nam", 110, 0, 300), at("Hà Nội", 0, 40, 100)}, map[idcard.Field]string{idcard.Origin: "Hà Nội"})
	same(t, []parsers.Spot{at("Họ và tên /", 0, 0, 100), at("Fu11 name:", 110, 0, 200), at("Qu0c tjch: Việt Nam", 210, 0, 400)}, nil)
	// A ":" in front of the value, or behind the other half of the label, is no other label.
	name := map[idcard.Field]string{idcard.Name: "NGUYỄN THỊ MẪU"}
	same(t, []parsers.Spot{at("Họ và tên", 0, 0, 100), at(": NGUYỄN THỊ MẪU", 110, 0, 300)}, name)
	same(t, []parsers.Spot{at("Họ và tên", 0, 0, 100), at("/ Fu11 name: NGUYỄN THỊ MẪU", 110, 0, 400)}, name)
	same(t, []parsers.Spot{at("Họ và tên /", 0, 0, 100), at("Fu11 name:", 110, 0, 200), at("NGUYỄN THỊ MẪU", 210, 0, 400)}, name)
}

func TestALabelInTheColumnEndsTheValue(t *testing.T) {
	home := at("Nơi thường trú / Place of residence:", 400, 100, 980)
	street := at("Đường Mẫu", 400, 140, 600)
	same(t, []parsers.Spot{home, street, at("Đặc điểm nhân dạng:", 610, 140, 900), at("Nốt ruồi C 1cm", 610, 180, 850)}, map[idcard.Field]string{idcard.Home: "Đường Mẫu"})
	same(t, []parsers.Spot{home, street, at("Ngày sinh:", 610, 140, 800), at("15/01/1990", 610, 180, 780)}, map[idcard.Field]string{idcard.Home: "Đường Mẫu", idcard.Born: "1990-01-15"})
	for _, label := range []string{"Ngày sinh:", "Ngàv sjnh:"} { // too far to the right for the value, but still a label
		same(t, []parsers.Spot{home, street, at(label, 700, 140, 900), at("Hà Nội", 400, 180, 500)}, map[idcard.Field]string{idcard.Home: "Đường Mẫu"})
	}
	// Outside the column it ends the row only.
	same(t, []parsers.Spot{home, street, at("Ngày sinh:", 970, 140, 1100), at("Hà Nội", 400, 180, 500)}, map[idcard.Field]string{idcard.Home: "Đường Mẫu Hà Nội"})
	same(t, []parsers.Spot{at("Quê quán:", 400, 100, 500), street, at("Ngày sinh:", 610, 140, 800), at("Hà Nội", 400, 180, 500)}, map[idcard.Field]string{idcard.Origin: "Đường Mẫu Hà Nội"})
}

func TestAWideGapEndsOnlyTheRow(t *testing.T) {
	home := at("Nơi thường trú / Place of residence:", 400, 100, 980)
	same(t, []parsers.Spot{home, at("Số 1", 400, 140, 460), at("Tổ 2", 700, 140, 800), at("Phường Thử, Hà Nội", 400, 180, 700)}, map[idcard.Field]string{idcard.Home: "Số 1 Phường Thử, Hà Nội"})
	// The same words found twice on a row are taken once.
	same(t, []parsers.Spot{home, at("Số 1 Tổ 2", 400, 140, 600), at("Tổ 2", 480, 142, 600), at("Hà Nội", 400, 180, 500)}, map[idcard.Field]string{idcard.Home: "Số 1 Tổ 2 Hà Nội"})
}

func TestSmallLettersAreSeen(t *testing.T) {
	lines := slices.Clone(oldFront)
	if idcard.Read(lines).Small {
		t.Fatal("letters of the usual size count as small")
	}
	for i := range lines {
		lines[i].Bottom = lines[i].Top + 24
	}
	lines[0].Bottom = lines[0].Top + 60 // the title is always larger
	if !idcard.Read(lines).Small || idcard.Read(nil).Small {
		t.Fatal("small letters are not seen")
	}
}

// The last day of the card stands left of the address, and both may be read as one line.
func TestTheLastDayIsNotPartOfTheAddress(t *testing.T) {
	lines := slices.DeleteFunc(slices.Clone(oldFront), func(s parsers.Spot) bool {
		return strings.Contains(s.Text, "Có giá trị") || strings.Contains(s.Text, "Đường Mẫu")
	})
	for text, day := range map[string]string{"coon o15/01/203": "", "a15012030": "", "Có giá trị đến: 15/01/2030": "2030-01-15"} {
		same(t, append(slices.Clone(lines), at(text+" Đường Mẫu, Phường Thử, Hà Nội", 130, 505, 900)), but(idcard.Expires, day))
	}
}

// The lines of a small card are drawn close together: the address begins a little left of its label and reaches into its row.
func TestTheNextLabelEndsAValueWhateverReachesIntoItsRow(t *testing.T) {
	spot := func(text string, left, top, right, bottom float64) parsers.Spot {
		return parsers.Spot{Text: text, Left: left, Top: top, Right: right, Bottom: bottom}
	}
	same(t, []parsers.Spot{spot("Quê quán / Place of origin", 382, 524, 566, 548), spot("Xã Mẫu, Hà Nội", 376, 538, 700, 571),
		spot("Nơi thường trú / Place of residence: Số 1", 380, 565, 696, 589), spot("Đường Mẫu, Hà Nội", 362, 576, 637, 623)},
		map[idcard.Field]string{idcard.Origin: "Xã Mẫu, Hà Nội", idcard.Home: "Số 1 Đường Mẫu, Hà Nội"})
}
