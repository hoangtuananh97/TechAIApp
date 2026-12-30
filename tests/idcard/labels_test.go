package idcard_test

import (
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
