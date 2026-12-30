package idcard_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"localai/internal/idcard"
	"localai/internal/parsers"
)

// Between two steps of a workflow a Side is JSON.
func TestASideSurvivesJSON(t *testing.T) {
	long := []parsers.Spot{at(zone[0], 50, 500, 1000), at(zone[1], 50, 540, 1000), at("NGUYEN<<"+strings.Repeat("MAU<", 200), 50, 580, 1000)}
	for name, s := range map[string]idcard.Side{
		"front":      idcard.Read(oldFront),
		"both":       *both(),
		"long name":  idcard.Read(long),
		"forever":    idcard.Read(with("Có giá trị đến", at("Có giá trị đến: Không thời hạn", 40, 505, 380))),
		"long home":  idcard.Read(with("Nơi thường trú", at("Nơi thường trú / Place of residence: / "+strings.Repeat("Đường  Mẫu, ", 60), 400, 470, 980))),
		"not a card": idcard.Read(nil),
		"unreadable": {Values: map[idcard.Field]string{}, Trouble: idcard.Unreadable},
	} {
		raw, err := json.Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		var back idcard.Side
		if err := json.Unmarshal(raw, &back); err != nil || !reflect.DeepEqual(back, s) || !back.Valid() {
			t.Errorf("%s: %s gave %+v %v, valid: %v", name, raw, back, err, back.Valid())
		}
	}
}

func TestDataThatIsNoSide(t *testing.T) {
	for _, raw := range []string{
		`{}`,
		`{"number":"000190000018"}`,
		`{"values":{},"trouble":"other"}`,
		`{"values":{"number":"12"}}`,
		`{"values":{"number":"00019000001x"}}`,
		`{"values":{"number":"000190000018","born":"90"}}`,
		`{"values":{"issued":"yesterday"}}`,
		`{"values":{"sex":"x"}}`,
		`{"values":{"name":"` + strings.Repeat("M", 301) + `"}}`,
		`{"values":{"nation":"` + strings.Repeat("M", 301) + `"}}`,
		`{"values":{"origin":"` + strings.Repeat("M", 301) + `"}}`,
		`{"values":{"home":"` + strings.Repeat("M", 301) + `"}}`,
		`{"values":{},"zone":{"number":"12"}}`,
		`{"values":{"number":"000190000018"},"zone":{"born":"90"}}`,
	} {
		var s idcard.Side
		if err := json.Unmarshal([]byte(raw), &s); err != nil || s.Valid() {
			t.Error(raw, err)
		}
	}
}
