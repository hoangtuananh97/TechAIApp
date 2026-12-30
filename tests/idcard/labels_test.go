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

// No label tells this number, but the birth year and the sex on the card fit it.
func TestANumberWithoutItsLabel(t *testing.T) {
	for _, text := range []string{"S6MN.: 000190000018", "50IN.: 000190000018", "000190000018"} {
		same(t, with("Số / No", at(text, 400, 180, 900)), oldValues)
	}
	for _, text := range []string{"S6MN.: 000191000018", "S6MN.: 000090000018", "S6MN.: 0001900000181", "S6MN.: 00019000001"} { // another year, a man, and no number
		same(t, with("Số / No", at(text, 400, 180, 900)), but(idcard.Number, ""))
	}
	same(t, with("Số / No", at("S6MN.: 000190000018", 400, 180, 900), at("000190000019", 400, 700, 900)), but(idcard.Number, "")) // which one?
	lines := slices.DeleteFunc(with("Số / No", at("S6MN.: 000190000018", 400, 180, 900)), func(s parsers.Spot) bool { return strings.Contains(s.Text, "Ngày sinh") })
	if got := idcard.Read(lines).Values[idcard.Number]; got != "" { // nothing confirms it
		t.Fatal(got)
	}
	if s := idcard.Read([]parsers.Spot{at("Số TK: 000190000018", 0, 0, 500)}); s.Trouble != idcard.NotACard {
		t.Fatal(s)
	}
}

func TestADayBehindASpoiledLabel(t *testing.T) {
	for _, text := range []string{"Ngày sinh / Dale of beth 15/01/1990", "Ngày sinh I Dale of beth: 15/01/1990", "Ngày sinh / Dale of beth: 15/01/1990"} {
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
