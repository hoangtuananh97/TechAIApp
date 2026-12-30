package idcard_test

import (
	"slices"
	"strings"
	"testing"

	"localai/internal/idcard"
	"localai/internal/parsers"
)

func TestLabelsWithReadingMistakes(t *testing.T) {
	lines := with("Họ và tên", at("Ho và tên / Fu11 name:", 400, 230, 700))
	lines[7] = at("Quê quan / Place of orlgin:", 400, 390, 760)
	same(t, lines, oldValues)
	same(t, with("Họ và tên", at("Họ và tên | Full name:", 400, 230, 700)), oldValues) // the "/" too
	same(t, with("Họ và tên", at("Họ và tên I Full name", 400, 230, 700)), oldValues)
	// Without the ":" nobody knows where the spoiled half of the label ends.
	same(t, with("Quê quán", at("Quê quán / P1aoe 0f 0r1g1n", 400, 390, 760)), but(idcard.Origin, ""))
}

func TestALabelIsWholeWords(t *testing.T) {
	if s := idcard.Read([]parsers.Spot{at("Sexton Unisex", 0, 0, 500)}); s.Trouble != idcard.NotACard {
		t.Fatal(s)
	}
}

func TestANameLikeALabel(t *testing.T) {
	name := "TRẦN QUỐC BÍCH" // one letter away from "quoc tich"
	same(t, with("NGUYỄN", at(name, 400, 270, 720)), but(idcard.Name, name))
	same(t, []parsers.Spot{at("Họ và tên: "+name, 0, 0, 500)}, map[idcard.Field]string{idcard.Name: name})
}

func TestMarksTypedApart(t *testing.T) {
	// "ê", "ọ" and "à" as a letter and a mark
	same(t, []parsers.Spot{at("Ho\u0323 va\u0300 te\u0302n\u0301: MAU", 0, 0, 100)}, map[idcard.Field]string{idcard.Name: "MAU"})
}

// On a small photo the "/" of a label comes back as a letter, and its English half as anything.
func TestANumberBehindASpoiledLabel(t *testing.T) {
	for _, text := range []string{"Số I NS: 000190000018", "Số i No: 000190000018", "Số ! N0: 000190000018", "Số / Nc 000190000018", "So/N 000 190 000 018", "SốIN..: 000190000018", "SốI No 000190000018"} {
		same(t, with("Số / No", at(text, 400, 180, 900)), oldValues)
	}
	same(t, with("Số / No", at("So/N", 400, 180, 460), at("000190000018", 480, 180, 900)), oldValues)
	same(t, with("Số / No", at("SốIN..:", 400, 180, 460), at("000190000018", 480, 180, 900)), oldValues)
	for _, text := range []string{"SốIN..: 00019000001", "Số I NS: 00019000001", "Số I NS: 0001900000181", "Số / Nc 000190000018 5"} { // never another number, nor a part of one
		same(t, with("Số / No", at(text, 400, 180, 900)), but(idcard.Number, ""))
	}
}

// The label is the first thing a small photo spoils, while the twelve digits stay readable. The birth year and the sex must not speak against them.
func TestANumberWithoutItsLabel(t *testing.T) {
	for _, text := range []string{"S6MN.: 000190000018", "50IN.: 000190000018", "000190000018"} {
		same(t, with("Số / No", at(text, 400, 180, 900)), oldValues)
	}
	for _, text := range []string{"S6MN.: 000191000018", "S6MN.: 000090000018", "S6MN.: 0001900000181", "S6MN.: 00019000001"} { // another year, a man, and no number
		same(t, with("Số / No", at(text, 400, 180, 900)), but(idcard.Number, ""))
	}
	same(t, with("Số / No", at("S6MN.: 000190000018", 400, 180, 900), at("000190000019", 400, 700, 900)), but(idcard.Number, "")) // which one?
	for i, c := range []struct {
		text, want string
		gone       []string
	}{
		{"S6MN.: 000190000018", "000190000018", []string{"Ngày sinh"}},
		{"S6MN.: 000190000018", "000190000018", []string{"Ngày sinh", "Giới tính"}},
		// Here the label came back as digits, so something on the card has to say which ones are the number.
		{"SốIN8 000190000018", "000190000018", nil},
		{"56108 000190000018", "000190000018", []string{"Giới tính"}},
		{"56108 000190000018", "", []string{"Ngày sinh", "Giới tính"}},
		{"56108 000185000018", "", nil},
		{"8000190000018", "", nil},
		{"S6MN.: 000190\t000018", "", nil},
	} {
		lines := slices.DeleteFunc(with("Số / No", at(c.text, 400, 180, 900)), func(s parsers.Spot) bool {
			return slices.ContainsFunc(c.gone, func(g string) bool { return strings.Contains(s.Text, g) })
		})
		if got := idcard.Read(lines).Values[idcard.Number]; got != c.want {
			t.Errorf("%d: %q, want %q", i, got, c.want)
		}
	}
	if s := idcard.Read([]parsers.Spot{at("Số TK: 000190000018", 0, 0, 500)}); s.Trouble != idcard.NotACard {
		t.Fatal(s)
	}
}

func TestADayBehindASpoiledLabel(t *testing.T) {
	for _, text := range []string{"Ngày sinh / Dale of beth 15/01/1990", "Ngày sinh I Dale of beth: 15/01/1990", "Ngày sinh ( Dodo of birmh: 15/01/1990", "Ngày sinh / Dale of beth: 15/01/1990"} {
		same(t, with("Ngày sinh", at(text, 400, 310, 950)), oldValues)
	}
	same(t, with("Ngày sinh", at("Ngày sinh / Dale of beth", 400, 310, 700), at("15/01/1990", 720, 310, 950)), oldValues)
	// More than the other half of the label stands in front of this day, so it may be another one.
	same(t, with("Ngày sinh", at("Ngày sinh / Dale of beth Cx gxx txx dxx 15/01/2030", 400, 310, 950)), but(idcard.Born, ""))
}

func TestATextBehindASpoiledLabel(t *testing.T) {
	for _, text := range []string{"Quê quán / Place of ongi", "Quá quản / Place of crigo", "Quê quán I Place of ongih:"} {
		same(t, with("Quê quán", at(text, 400, 390, 760)), oldValues)
	}
	for _, text := range []string{"Nơi thường trú / Place of res donoe Số 1", "Noi thường trừ / Place of resdo/ice Số 1", "Nơi thường trú / Face of restence: Số 1", "Nơi thương trủ / Phce of rochooi Số 1", "Nơi thường trù / Plece of restere, Số 1"} {
		same(t, with("Nơi thường trú", at(text, 400, 470, 980)), oldValues)
	}
	if got := idcard.Read(with("Nơi thường trú", at("Nơi thường trú / Place of res dencThôn 6", 400, 470, 980))).Values[idcard.Home]; got != "" { // better none than one without its beginning
		t.Fatal(got)
	}
	lines := slices.DeleteFunc(slices.Clone(oldFront), func(s parsers.Spot) bool { return strings.Contains(s.Text, "Quốc tịch") })
	i := slices.IndexFunc(lines, func(s parsers.Spot) bool { return strings.Contains(s.Text, "Giới tính") })
	lines[i] = at("Giói tinh / Ser. Nữ Quốc tich/ Nanonalty Việt Nam", 400, 350, 1050)
	same(t, lines, oldValues)
	same(t, with("Họ và tên", at("Họ và tên ! Fui name:", 400, 230, 700)), oldValues)
	same(t, with("Họ và tên", at("Họ và tên / Fuf r", 400, 230, 700)), oldValues)
	same(t, with("Họ và tên", at("Họ và tên / Fuf r TRẦN THỬ", 400, 230, 700)), but(idcard.Name, ""))
	same(t, with("Quê quán", at("Quê quán / P1aoe 0f 0r1g1n", 400, 390, 760)), but(idcard.Origin, ""))
	same(t, with("Nơi thường trú", at("Nơi thường trú: 1 Lê Lợi", 400, 470, 980)), but(idcard.Home, "1 Lê Lợi Đường Mẫu, Phường Thử, Hà Nội"))
}

func TestTheSexInFrontOfASpoiledLabel(t *testing.T) {
	lines := slices.DeleteFunc(slices.Clone(oldFront), func(s parsers.Spot) bool {
		return strings.Contains(s.Text, "Quốc tịch") || strings.Contains(s.Text, "Giới tính")
	})
	for text, want := range map[string]string{
		"Giói tĩnh / Sex. Nữ Quớc txch / Natonalty Việt Nam": "Nữ",
		"Giới tính / Sex. NỮ Quxc txch./ Namnalo Việt Nam":   "Nữ",
		"Giới tính / Sex: Nam Quxc txch":                     "Nam",
		"Giới tính / Sex: Nờ Quxc txch / Natonalty Vist Nam": "", // the Nam of the country
	} {
		if got := idcard.Read(append(slices.Clone(lines), at(text, 400, 350, 1050))).Values[idcard.Sex]; got != want {
			t.Errorf("%s: %q, want %q", text, got, want)
		}
	}
}

// What looks like the number but cannot be trusted is kept apart: a person corrects a digit faster than typing all of them.
func TestTheNumberAsItWasSeen(t *testing.T) {
	for i, c := range []struct{ text, want string }{
		{"Số / No.: 00019000001", "00019000001"},
		{"Số / No.: 0001900000181", "0001900000181"},
		{"SốIN..: 000 190 000 01", "00019000001"},
		{"S6MN.: 000185000018", "000185000018"}, // another year than the card says
		{"56108 000185000018", "000185000018"},
		{"Số / No.: 00019", ""},        // too little to be of use
		{"a15012030", ""},              // rather a day without its "/"
		{"Số / No.: 000190000018", ""}, // this one is sure enough to be the number itself
	} {
		s := idcard.Read(with("Số / No", at(c.text, 400, 180, 900)))
		if s.Seen != c.want || !s.Valid() || c.want != "" && s.Values[idcard.Number] != "" {
			t.Errorf("%d: %q %q, want %q", i, s.Seen, s.Values[idcard.Number], c.want)
		}
	}
	if s := idcard.Read(with("Số / No", at("Số / No.: 00019000001", 400, 180, 900), at("00019000002", 400, 700, 900))); s.Seen != "" { // which one?
		t.Error(s.Seen)
	}
	few := []parsers.Spot{at("56* 000190000018", 400, 180, 900), at("Quốc tịch / Nationality: Việt Nam", 400, 350, 1050)}
	if s := idcard.Read(few); s.Seen != "000190000018" || s.Front { // hardly a label was read, so nothing says that this is the front
		t.Error(s)
	}
	if s := idcard.Read(append(few, at("Ngày cấp / Date of issue: 04/03/2021", 400, 500, 900))); s.Seen != "" { // the back has other numbers
		t.Error(s)
	}
	for _, seen := range []string{"12a", "=1+1", strings.Repeat("1", 21)} {
		if s := (idcard.Side{Values: map[idcard.Field]string{}, Seen: seen}); s.Valid() {
			t.Error(seen)
		}
	}
}
