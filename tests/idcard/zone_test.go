package idcard_test

import (
	"slices"
	"strings"
	"testing"

	"localai/internal/idcard"
)

var zone = []string{"IDVNM1900000185000190000018<<0", "9001158F3001156VNM<<<<<<<<<<<1", "NGUYEN<<THI<MAU<<<<<<<<<<<<<<<"}

var want = idcard.Zone{Number: "000190000018", Born: "1990-01-15", Sex: "Nữ", Expires: "2030-01-15", Name: "NGUYEN THI MAU"}

// changed is the zone with one piece of one line written differently.
func changed(line int, old, new string) []string {
	out := slices.Clone(zone)
	out[line] = strings.Replace(out[line], old, new, 1)
	return out
}

func TestAZoneIsRead(t *testing.T) {
	if z, ok := idcard.ReadZone(zone); !ok || z != want {
		t.Fatal(z, ok)
	}
}

func TestAZoneSurvivesTheReader(t *testing.T) {
	lines := []string{"Họ và tên", "IDVNM19000OO185 000190000018 «0", "CĂN CƯỚC", zone[1], "Nơi cư trú", "NGUYEN«THI<MAU"}
	if z, ok := idcard.ReadZone(lines); !ok || z != want {
		t.Fatal(z, ok)
	}
}

func TestAWrongCheckDigitGivesNothing(t *testing.T) {
	if z, ok := idcard.ReadZone(changed(0, "1900000185", "1900000186")); !ok || z.Number != "" || z.Born != want.Born {
		t.Fatal(z, ok)
	}
	if z, ok := idcard.ReadZone(changed(1, "9001158", "9001157")); !ok || z.Born != "" || z.Number != want.Number || z.Expires != want.Expires {
		t.Fatal(z, ok)
	}
	if z, ok := idcard.ReadZone(changed(1, "3001156", "3001157")); !ok || z.Expires != "" || z.Born != want.Born {
		t.Fatal(z, ok)
	}
}

func TestTheTwoCopiesOfTheNumberMustAgree(t *testing.T) {
	if z, ok := idcard.ReadZone(changed(0, "000190000018", "000190000019")); !ok || z.Number != "" {
		t.Fatal(z, ok)
	}
}

func TestNoCenturyWhenTheCopiesDisagreeOnItsDigit(t *testing.T) {
	for line, born := range map[string]string{
		"IDVNM1900000185000290000018": "",        // the 4th digit says 2, the short copy 1
		"IDVNM?900000185000190000018": "",        // the short copy is not all digits
		"IDVNM1900000186000190000018": want.Born, // the copies agree, only the check digit is wrong
	} {
		if z, ok := idcard.ReadZone([]string{line, zone[1], zone[2]}); !ok || z.Born != born || z.Expires != want.Expires {
			t.Fatal(line, z, ok)
		}
	}
}

func TestTheOtherFieldsStayWithoutANameLine(t *testing.T) {
	nameless := want
	nameless.Name = ""
	for _, rest := range [][]string{
		nil,
		{"Nơi cư trú", "NGUYEN THI MAU"},
		{"NGUYEN<<TH1<MAU<<<<<<<<<<<<<<<"}, // a digit in the name
	} {
		if z, ok := idcard.ReadZone(append(zone[:2:2], rest...)); !ok || z != nameless {
			t.Fatal(rest, z, ok)
		}
	}
	if z, ok := idcard.ReadZone([]string{zone[2], zone[0], zone[1]}); !ok || z != nameless { // a name above the zone is not its name
		t.Fatal(z, ok)
	}
}

func TestTheCenturyComesFromTheNumber(t *testing.T) {
	if z, _ := idcard.ReadZone(changed(0, "1900000185000190000018", "2900000182000290000018")); z.Born != "2090-01-15" {
		t.Fatal(z)
	}
	for _, number := range []string{"9900000180000990000018", "190000018500019000001"} { // no century for 9; a number cut short
		if z, ok := idcard.ReadZone(changed(0, "1900000185000190000018", number)); !ok || z.Born != "" || z.Expires != want.Expires {
			t.Fatal(number, z, ok)
		}
	}
}

func TestADayThatDoesNotExistIsNothing(t *testing.T) {
	for _, born := range []string{"9002302", "9013153"} { // the check digits are right
		if z, ok := idcard.ReadZone(changed(1, "9001158", born)); !ok || z.Born != "" {
			t.Fatal(born, z, ok)
		}
	}
}

func TestOnlyMAndFAreASex(t *testing.T) {
	for letter, sex := range map[string]string{"M": "Nam", "<": "", "E": ""} {
		if z, ok := idcard.ReadZone(changed(1, "F", letter)); !ok || z.Sex != sex {
			t.Fatal(letter, z, ok)
		}
	}
}

func TestANameIsNotRepaired(t *testing.T) {
	if z, _ := idcard.ReadZone(changed(2, "NGUYEN<<THI<MAU", "DOI<<BIS")); z.Name != "DOI BIS" {
		t.Fatal(z)
	}
}

func TestNoZone(t *testing.T) {
	for _, lines := range [][]string{
		nil,
		{"Họ và tên"},
		{zone[0]},
		{zone[1], zone[0], zone[2]},
		{"IDVNM", "Đặng Thị Hồng Ngọc Ánh", zone[2]},
	} {
		if z, ok := idcard.ReadZone(lines); ok || z != (idcard.Zone{}) {
			t.Fatal(lines, z, ok)
		}
	}
}

func TestLinesOfAnyLengthAreSafe(t *testing.T) {
	long := strings.Repeat("ữ<", 1000)
	for _, first := range []string{"IDVNM", "IDVNM1", "IDVNM190000018", "IDVNM" + long} {
		if z, ok := idcard.ReadZone([]string{first, zone[1][:18], zone[2], long, ""}); !ok || z.Number != "" || z.Born != "" {
			t.Fatal(first, z, ok)
		}
	}
}
