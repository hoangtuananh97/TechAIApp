// Package idcard reads a Vietnamese ID card out of the lines a reader found on its pictures.
package idcard

import (
	"regexp"
	"strings"
	"time"
)

// Zone is what the machine lines at the back of a card say. A value is "" when it cannot be trusted
// or, for the name, when its line was not read.
type Zone struct {
	// The check digit covers only the last 9 digits of the number: the first 3 are confirmed only by a printed
	// number with the same 12 digits.
	Number  string `json:"number"`
	Born    string `json:"born"` // days as 2006-01-02
	Sex     string `json:"sex"`  // "Nam" or "Nữ"
	Expires string `json:"expires"`
	Name    string `json:"name"` // "NGUYEN THI MAU"
}

type span struct{ from, to int }

// Where each thing stands on the first two machine lines. The layout is still to be confirmed on real cards.
var (
	// first line: the start, the last 9 digits of the number, their check digit, all 12 digits
	zoneStart                     = "IDVNM"
	lastAt, lastCheckAt, numberAt = span{5, 14}, span{14, 15}, span{15, 27}
	// second line: birth day, check digit, sex, last day, check digit, country
	bornAt, bornCheckAt, sexAt           = span{0, 6}, span{6, 7}, span{7, 8}
	expiresAt, expiresCheckAt, countryAt = span{8, 14}, span{14, 15}, span{15, 18}
	zoneCountry                          = "VNM"
)

var (
	nameLine = regexp.MustCompile(`^[A-Z<]*[A-Z]<[A-Z<]*$`)
	angles   = strings.NewReplacer("«", "<<", "‹", "<")
	mixedUp  = strings.NewReplacer("O", "0", "D", "0", "I", "1", "S", "5", "B", "8")
)

// ReadZone finds the three machine lines, top to bottom, among the other lines. ok says the first two were there:
// their fields are worth keeping also when no line after them looks like the name.
func ReadZone(lines []string) (z Zone, ok bool) {
	var first, second string
	for _, line := range lines {
		line = tight(line)
		switch {
		case first == "":
			if strings.HasPrefix(line, zoneStart) {
				first = line
			}
		case second == "":
			if cut(line, countryAt) == zoneCountry {
				second = line
			}
		case nameLine.MatchString(line):
			return zoneOf(first, second, line), true
		}
	}
	if second == "" {
		return Zone{}, false
	}
	return zoneOf(first, second, ""), true
}

// tight is a line without its spaces, and with the fillers as they are printed.
func tight(line string) string { return angles.Replace(strings.Join(strings.Fields(line), "")) }

// inZone says whether a line looks like a machine line, also in a zone that cannot be read.
func inZone(line string) bool {
	line = tight(line)
	return strings.HasPrefix(line, zoneStart) || cut(line, countryAt) == zoneCountry || strings.Contains(line, "<<") || nameLine.MatchString(line)
}

func zoneOf(first, second, third string) Zone {
	z := Zone{Name: strings.Join(strings.FieldsFunc(third, func(r rune) bool { return r == '<' }), " ")}
	switch cut(second, sexAt) {
	case "M":
		z.Sex = "Nam"
	case "F":
		z.Sex = "Nữ"
	}
	number, last := digits(first, numberAt), digits(first, lastAt)
	if checked(last, digits(first, lastCheckAt)) && number != "" && strings.HasSuffix(number, last) {
		z.Number = number
	}
	// The 4th digit of the number tells the century of birth, also when the number failed its check,
	// but not when the two copies differ in that very digit: it is the first of the last 9.
	if number != "" && last != "" && number[3] == last[0] {
		switch number[3] {
		case '0', '1':
			z.Born = day("19", second, bornAt, bornCheckAt)
		case '2', '3':
			z.Born = day("20", second, bornAt, bornCheckAt)
		}
	}
	z.Expires = day("20", second, expiresAt, expiresCheckAt)
	return z
}

// cut is the piece of the line at that place, "" when the line is too short.
func cut(line string, at span) string {
	if len(line) < at.to {
		return ""
	}
	return line[at.from:at.to]
}

// digits is the piece where only digits may stand, with the reader's usual mix-ups put right; "" when it is not all digits.
func digits(line string, at span) string {
	s := mixedUp.Replace(cut(line, at))
	if strings.Trim(s, "0123456789") != "" {
		return ""
	}
	return s
}

// checked says whether the check digit fits the digits (ICAO 9303: weights 7, 3, 1 over and over).
func checked(field, check string) bool {
	if field == "" || check == "" {
		return false
	}
	sum := 0
	for i := range len(field) {
		sum += int(field[i]-'0') * [3]int{7, 3, 1}[i%3]
	}
	return sum%10 == int(check[0]-'0')
}

// day is a yymmdd of the second line as 2006-01-02; "" when its check digit is wrong or there is no such day.
func day(century, line string, at, checkAt span) string {
	s := digits(line, at)
	if !checked(s, digits(line, checkAt)) {
		return ""
	}
	t, err := time.Parse("20060102", century+s)
	if err != nil {
		return ""
	}
	return t.Format(time.DateOnly)
}
