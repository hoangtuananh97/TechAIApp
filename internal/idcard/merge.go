package idcard

import (
	"slices"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"localai/internal/files"
	"localai/internal/lang"
	"localai/internal/parsers"
)

// Shot is one picture of the folder and what was read on it.
type Shot struct {
	File string
	Side *Side // nil: the picture could not be read
}

// Row is one card of the table.
type Row struct {
	Values  map[Field]string
	Tax     string   // the tax code, which is the number of the card since July 2025; "" when the number may be wrong
	Checked []string // what the print and the zone agree on
	Look    []string // why a person should look at the row
	Files   []string
	Sure    int // how far the values can be trusted, in percent
}

// How often a value is right, in percent. The reader of macOS calls nearly every line certain, wrong ones too, so these come from
// readings of cards with known values: free texts were right in 83 of 90 when the letters were large and in a third when they were small.
// What has a form of its own was never wrong, only missing.
const (
	sureZone  = 100 // the machine lines say the same
	sureForm  = 95
	sureText  = 90
	sureSmall = 35
	sureHalf  = 50 // two places say different things
)

// The zone holds only so many letters of a name. One this long may have been cut.
const cutName = 28

// Title is the name of the column of a field.
func Title(f Field) string {
	switch f {
	case Number:
		return lang.T("Số căn cước")
	case Name:
		return lang.T("Họ tên")
	case Born:
		return lang.T("Ngày sinh")
	case Sex:
		return lang.T("Giới tính")
	case Nation:
		return lang.T("Quốc tịch")
	case Origin:
		return lang.T("Quê quán / Nơi đăng ký khai sinh")
	case Home:
		return lang.T("Nơi thường trú / Nơi cư trú")
	case Issued:
		return lang.T("Ngày cấp")
	case Expires:
		return lang.T("Ngày hết hạn")
	}
	return string(f)
}

// checkedAs is how a field is called in Row.Checked; only what the zone says too can stand there.
func checkedAs(f Field) string {
	switch f {
	case Number:
		return lang.T("số căn cước")
	case Name:
		return lang.T("họ tên (chưa đối chiếu dấu)")
	case Born:
		return lang.T("ngày sinh")
	case Sex:
		return lang.T("giới tính")
	case Expires:
		return lang.T("ngày hết hạn")
	}
	return string(f)
}

// Merge puts the pictures of one card together. Only the number and the kind of card say which belong together.
func Merge(shots []Shot) []Row {
	shots = slices.Clone(shots)
	slices.SortStableFunc(shots, func(a, b Shot) int { // photos from two folders can have the same name
		switch {
		case files.Before(a.File, b.File):
			return -1
		case files.Before(b.File, a.File):
			return 1
		}
		return 0
	})
	type card struct {
		number string
		new    bool
	}
	var groups [][]Shot
	at := map[card]int{}
	for _, s := range shots {
		number := numberOf(s.Side)
		if number == "" {
			groups = append(groups, []Shot{s})
			continue
		}
		k := card{number, s.Side.New}
		i, ok := at[k]
		if !ok {
			i, at[k] = len(groups), len(groups)
			groups = append(groups, nil)
		}
		groups[i] = append(groups[i], s)
	}
	var rows []Row
	for _, g := range groups {
		rows = append(rows, rowOf(g))
	}
	for k, i := range at {
		if _, two := at[card{k.number, !k.new}]; two {
			rows[i].Look = append(rows[i].Look, lang.T("Người này có hai thẻ"))
		}
	}
	return rows
}

// numberOf is the number a picture belongs to; "" when it has none.
// The check digit of the zone covers only the last 9 digits, so the print is taken where only the first 3 differ.
func numberOf(s *Side) string {
	if s == nil || s.Trouble != "" {
		return ""
	}
	print, zone := s.printed(Number), s.zoned(Number)
	if zone == "" || len(print) == 12 && print[3:] == zone[3:] {
		return print
	}
	return zone
}

// rowOf makes the row of the pictures of one card, which are in the order of their names.
func rowOf(shots []Shot) Row {
	row := Row{Values: map[Field]string{}}
	for _, s := range shots {
		row.Files = append(row.Files, s.File)
	}
	look := func(why string) { row.Look = append(row.Look, why) }
	first := shots[0].Side // a picture that gives no values is always alone
	switch {
	case first == nil || first.Trouble == Unreadable:
		look(lang.T("Không đọc được ảnh"))
		return row
	case first.Trouble == NotACard:
		look(lang.T("Không phải căn cước"))
		return row
	case first.Trouble == ManyCards:
		look(lang.T("Có nhiều thẻ trong một ảnh"))
		return row
	}

	var fronts, backs []*Side
	for _, s := range shots {
		if s.Side.Front || !s.Side.Back {
			fronts = append(fronts, s.Side)
		}
		if s.Side.Back {
			backs = append(backs, s.Side)
		}
	}
	front, back := fullest(fronts), fullest(backs)
	used := slices.DeleteFunc([]*Side{front, back}, func(s *Side) bool { return s == nil })

	number := numberOf(first)
	var differ []string
	doubtful := map[Field]bool{}
	confirmed := false
	for _, f := range Fields {
		print, zone := found(used, f, (*Side).printed), found(used, f, (*Side).zoned)
		if back != nil && back.zoned(f) != "" { // the back is where the zone is
			zone = back.zoned(f)
		}
		compared := print != "" && print != Forever && zone != ""
		different := compared && slices.ContainsFunc(used, func(p *Side) bool {
			return slices.ContainsFunc(used, func(z *Side) bool { return !agree(f, p.printed(f), z.zoned(f)) })
		})
		switch {
		case different:
			differ = append(differ, Title(f))
			doubtful[f] = true
			if f != Name {
				print = zone
			}
		case compared:
			row.Checked = append(row.Checked, checkedAs(f))
			confirmed = confirmed || f == Number
		case print == "" && (f == Born || f == Sex):
			print = zone
		}
		if f == Number {
			print = number
		}
		if print != "" {
			row.Values[f] = print
		}
	}

	switch {
	case number == "" && first.Back && !first.Front:
		look(lang.T("Không biết của ai"))
	case number == "" && first.Seen != "":
		row.Values[Number] = first.Seen
		if n := len(first.Seen); n != 12 {
			look(lang.T("Số căn cước đọc ra %d chữ số, thẻ phải có 12", n))
		} else {
			look(lang.T("Số căn cước chưa chắc đúng, so lại với thẻ"))
			doubtful[Number] = true
		}
	case number == "":
		look(lang.T("Không đọc được đủ 12 số căn cước"))
	default:
		if front == nil {
			look(lang.T("Thiếu mặt trước"))
		}
		if back == nil {
			look(lang.T("Thiếu mặt sau"))
		}
		if !confirmed {
			look(lang.T("Số căn cước chưa được xác nhận"))
		}
		yearFits, sexFits := suits(number, row.Values[Born], row.Values[Sex])
		if !yearFits {
			look(lang.T("Năm sinh không khớp số căn cước"))
			doubtful[Number], doubtful[Born] = true, true
		}
		if !sexFits {
			look(lang.T("Giới tính không khớp số căn cước"))
			doubtful[Number], doubtful[Sex] = true, true
		}
	}
	if slices.ContainsFunc(used, func(s *Side) bool { return s.Small && s.printed(Name)+s.printed(Origin)+s.printed(Home) != "" }) {
		look(lang.T("Chữ trên ảnh nhỏ, xem lại tên và địa chỉ"))
	}
	if len(differ) > 0 {
		look(lang.T("Chữ in và dòng máy đọc khác nhau: %s", strings.Join(differ, ", ")))
	}
	if number != "" && front != nil && back != nil {
		var empty []string
		for _, f := range Fields {
			if row.Values[f] == "" {
				empty = append(empty, Title(f))
			}
		}
		if len(empty) > 0 {
			look(lang.T("Chưa đọc được: %s", strings.Join(empty, ", ")))
		}
	}
	// All pictures of the row, so also the two sides against each other. The value of the front stays.
	var all []*Side
	for _, s := range shots {
		all = append(all, s.Side)
	}
	var unlikes []string
	for _, f := range Fields {
		if unlike(all, f) {
			unlikes = append(unlikes, Title(f))
			doubtful[f] = true
		}
	}
	switch {
	case len(unlikes) > 0:
		look(lang.T("Các ảnh trùng khác nhau: %s", strings.Join(unlikes, ", ")))
	case len(fronts) > 1 || len(backs) > 1:
		look(lang.T("Có ảnh trùng"))
	}
	if !doubtful[Number] {
		row.Tax = number
	}
	row.Sure = sure(row, used, doubtful)
	return row
}

// sure is the mean over the fields that stand on the photographed sides. One that was not read counts as nothing.
func sure(row Row, used []*Side, doubtful map[Field]bool) int {
	sum, count := 0, 0
	for _, f := range Fields {
		if row.Values[f] == "" && !slices.ContainsFunc(used, func(s *Side) bool { return s.holds(f) }) {
			continue
		}
		count++
		free := f == Name || f == Origin || f == Home
		switch {
		case row.Values[f] == "", f == Number && len(row.Values[f]) != 12:
		case doubtful[f]:
			sum += sureHalf
		case free && slices.ContainsFunc(used, func(s *Side) bool { return s.Small && s.printed(f) != "" }):
			sum += sureSmall
		case free: // the zone has no marks, so it never confirms a name in full
			sum += sureText
		case slices.Contains(row.Checked, checkedAs(f)):
			sum += sureZone
		default:
			sum += sureForm
		}
	}
	return (sum + count/2) / max(count, 1)
}

// holds says whether a field is printed on this side of the card. The number is on both, on the back in the machine lines.
func (s *Side) holds(f Field) bool {
	front := s.Front || !s.Back // as in rowOf
	switch f {
	case Number:
		return true
	case Name, Born, Sex, Nation:
		return front
	case Origin, Home, Expires:
		return s.New && s.Back || !s.New && front
	}
	return s.Back
}

// printed is what the print of a picture says about a field.
func (s *Side) printed(f Field) string { return s.Values[f] }

// zoned is what the machine lines of a picture say about a field.
func (s *Side) zoned(f Field) string {
	if s.Zone == nil {
		return ""
	}
	switch f {
	case Number:
		return s.Zone.Number
	case Name:
		return s.Zone.Name
	case Born:
		return s.Zone.Born
	case Sex:
		return s.Zone.Sex
	case Expires:
		return s.Zone.Expires
	}
	return ""
}

// found is the first reading of a field among the pictures.
func found(sides []*Side, f Field, read func(*Side, Field) string) string {
	for _, s := range sides {
		if v := read(s, f); v != "" {
			return v
		}
	}
	return ""
}

// fullest is the picture with the most values, the first one on a tie; nil when there is none.
func fullest(sides []*Side) (out *Side) {
	most := -1
	for _, s := range sides {
		n := 0
		for _, f := range Fields {
			if s.printed(f) != "" {
				n++
			}
			if s.zoned(f) != "" {
				n++
			}
		}
		if n > most {
			out, most = s, n
		}
	}
	return out
}

// agree says whether the print and the zone say the same. When one of them says nothing there is nothing against it.
func agree(f Field, print, zone string) bool {
	if print == "" || zone == "" || print == Forever {
		return true
	}
	if f != Name {
		return print == zone
	}
	// The zone has no marks.
	a, b := letters(parsers.Fold(print)), letters(parsers.Fold(zone))
	return a == b || len(zone) >= cutName && strings.HasPrefix(a, b)
}

// unlike says whether pictures read a field in different ways: print against print, zone against zone.
func unlike(sides []*Side, f Field) bool {
	for _, read := range []func(*Side, Field) string{(*Side).printed, (*Side).zoned} {
		one := letters(found(sides, f, read))
		for _, s := range sides {
			if v := letters(read(s, f)); v != "" && v != one {
				return true
			}
		}
	}
	return false
}

// letters is a text without case, spaces and punctuation.
func letters(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return -1
	}, strings.ToLower(norm.NFC.String(s)))
}

// suits says whether the day of birth and the sex go with the number: its 4th digit tells the century and the sex,
// the next two the year. What is not there goes with any number.
func suits(number, born, sex string) (year, gender bool) {
	d := int(number[3] - '0')
	of, _ := strconv.Atoi(number[4:6])
	year = born == "" || born[:4] == strconv.Itoa(1900+100*(d/2)+of)
	return year, sex == "" || (sex == "Nam") == (d%2 == 0)
}
