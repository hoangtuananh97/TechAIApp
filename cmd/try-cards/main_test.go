package main

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"localai/internal/idcard"
	"localai/internal/parsers"
)

// The test program is its own worker, as try-cards is.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "worker" {
		if parsers.RunWorker(os.Stdin, os.Stdout) != nil {
			os.Exit(1)
		}
		return
	}
	os.Exit(m.Run())
}

const fake = "000190000018"

func row(files []string, look []string, values ...string) idcard.Row {
	r := idcard.Row{Values: map[idcard.Field]string{}, Files: files, Look: look}
	for i, v := range values {
		if v != "" {
			r.Values[idcard.Fields[i]] = v
		}
	}
	return r
}

func want(t *testing.T, text string, lines ...string) {
	t.Helper()
	for _, l := range lines {
		if !slices.Contains(strings.Split(text, "\n"), l) {
			t.Fatalf("no line %q in:\n%s", l, text)
		}
	}
}

func TestTheReportHoldsNoContent(t *testing.T) {
	name := "cccd NGUYỄN THỊ MẪU " + fake + ".jpg"
	side := idcard.Side{Front: true, Back: true, Values: map[idcard.Field]string{idcard.Number: fake, idcard.Name: "NGUYỄN THỊ MẪU"},
		Zone: &idcard.Zone{Number: fake, Born: "1990-01-15", Expires: "2030-01-15", Name: "NGUYEN THI MAU"}}
	photos := []photo{{name: name, side: &side, turned: true, machine: true}, {name: "b " + name, code: parsers.CodePicture},
		{name: "c " + name, side: &idcard.Side{Back: true}, machine: true}}
	rows := []idcard.Row{row([]string{name}, []string{"Chưa đọc được: Họ tên", "Thiếu mặt trước"}, fake, "NGUYỄN THỊ MẪU")}
	out := report(photos, map[string]int{".heic": 3, "": 1}, rows)
	for _, secret := range []string{fake, "NGUYỄN", "NGUYEN", "MẪU", "cccd", ".jpg", "1990"} {
		if strings.Contains(out, secret) {
			t.Fatalf("%q is in:\n%s", secret, out)
		}
	}
	want(t, out, "Số ảnh: 3", "Bỏ qua: 3 .heic, 1 đuôi khác", "Không đọc được: 1 picture_unreadable",
		"Số mặt trước: 1", "Số mặt sau: 2", "Ảnh có dòng máy đọc: 2, đúng bố cục: 1, đủ chữ số kiểm tra: 1", "Ảnh phải xoay: 1",
		"Dòng ghép đủ hai mặt: 1", "Dòng cần xem lại: 1", "  1 Chưa đọc được", "  1 Thiếu mặt trước")
}

func TestTheOutputStaysOutOfGit(t *testing.T) {
	top, outside := t.TempDir(), t.TempDir()
	deep := filepath.Join(top, "a", "b")
	if os.MkdirAll(deep, 0o700) != nil || os.Mkdir(filepath.Join(top, ".git"), 0o700) != nil || os.Symlink(deep, filepath.Join(outside, "link")) != nil {
		t.Fatal("setup")
	}
	for _, out := range []string{filepath.Join(top, "r.xlsx"), filepath.Join(deep, "r.xlsx"), filepath.Join(outside, "link", "r.xlsx")} {
		if _, err := checkOut(out); err == nil {
			t.Fatal(out)
		}
	}
	if _, err := checkOut(filepath.Join(outside, "r.XLSX")); err != nil {
		t.Fatal(err)
	}
	// A work tree has a file in place of the folder.
	if os.WriteFile(filepath.Join(outside, ".git"), nil, 0o600) != nil {
		t.Fatal("setup")
	}
	if _, err := checkOut(filepath.Join(outside, "r.xlsx")); err == nil {
		t.Fatal("a .git file")
	}
}

func TestTheCheckedPathIsTheWrittenOne(t *testing.T) {
	top, outside := t.TempDir(), t.TempDir()
	deep := filepath.Join(top, "a")
	if os.Mkdir(deep, 0o700) != nil || os.Mkdir(filepath.Join(top, ".git"), 0o700) != nil || os.Symlink(deep, filepath.Join(outside, "link")) != nil {
		t.Fatal("setup")
	}
	full, err := checkOut(outside + "/link/../r.xlsx")
	if err != nil || writeNew(full, []byte("new")) != nil {
		t.Fatal(full, err)
	}
	if _, err := os.Stat(filepath.Join(outside, "r.xlsx")); err != nil {
		t.Fatal(err)
	}
}

func TestAnExistingOutputIsRefused(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "r.xlsx")
	if os.WriteFile(out, []byte("kept"), 0o600) != nil {
		t.Fatal("setup")
	}
	if _, err := checkOut(out); err == nil || writeNew(out, []byte("new")) == nil {
		t.Fatal("overwritten")
	}
	if b, err := os.ReadFile(out); err != nil || string(b) != "kept" {
		t.Fatal(string(b), err)
	}
	for _, bad := range []string{filepath.Join(dir, "r.csv"), filepath.Join(dir, "no such", "r.xlsx")} {
		if _, err := checkOut(bad); err == nil {
			t.Fatal(bad)
		}
	}
}

func TestSkippedEndingsAreCounted(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"b10.JPG", "b2.jpeg", "a.png", "c.webp", "1.heic", "2.HEIC", "x.pdf", "anh.NGUYEN", "noending", ".hidden.jpg"} {
		if os.WriteFile(filepath.Join(dir, n), nil, 0o600) != nil {
			t.Fatal(n)
		}
	}
	if os.Mkdir(filepath.Join(dir, "d.jpg"), 0o700) != nil || os.Symlink(filepath.Join(dir, "a.png"), filepath.Join(dir, "l.png")) != nil {
		t.Fatal("setup")
	}
	names, skipped, err := listPhotos(dir)
	if err != nil || !slices.Equal(names, []string{"a.png", "b2.jpeg", "b10.JPG", "c.webp"}) || !maps.Equal(skipped, map[string]int{".heic": 2, ".pdf": 1, "": 2}) {
		t.Fatal(names, skipped, err)
	}
}

// written is the table of the rows as Excel gives it back.
func written(t *testing.T, rows []idcard.Row) []parsers.Sheet {
	t.Helper()
	b, err := table(rows)
	if err != nil {
		t.Fatal(err)
	}
	w, err := parsers.NewWorker("")
	if err != nil {
		t.Fatal(err)
	}
	sheets, err := w.Sheets(context.Background(), b)
	if err != nil {
		t.Fatal(err)
	}
	return sheets
}

func TestZerosAndDatesSurviveTheFile(t *testing.T) {
	r := row([]string{"a, b.jpg", "c.jpg"}, []string{"Thiếu mặt sau", "Có ảnh trùng"}, fake, "NGUYỄN THỊ MẪU", "1990-01-15", "Nữ", "Việt Nam", "Xã Mẫu, Hà Nội", "Số 1", "2021-03-04", idcard.Forever)
	answers, err := readAnswers(written(t, []idcard.Row{r}), []string{"a, b.jpg", "b.jpg", "c.jpg"})
	if err != nil || len(answers) != 1 || !maps.Equal(answers[0].values, r.Values) || !slices.Equal(answers[0].files, []string{"a, b.jpg", "c.jpg"}) {
		t.Fatal(answers, err)
	}
}

func TestAFileNameWithAComma(t *testing.T) {
	names := []string{"a.jpg", "x, a.jpg", "b.jpg"}
	for cell, files := range map[string][]string{
		"x, a.jpg":              {"x, a.jpg"},
		"a.jpg, x, a.jpg":       {"a.jpg", "x, a.jpg"},
		"gone.jpg, b.jpg":       {"b.jpg"},
		"x, a.jpg, b.jpg":       {"x, a.jpg", "b.jpg"},
		"":                      nil,
		"other a.jpg, gone.jpg": nil,
	} {
		if got := filesIn(cell, names); !slices.Equal(got, files) {
			t.Fatal(cell, got)
		}
	}
}

// Excel gives back a day it was given as a day, and a number typed into an empty cell without its zeros.
func TestAnswersAsExcelSavesThem(t *testing.T) {
	head := []any{}
	for _, f := range idcard.Fields {
		head = append(head, idcard.Title(f))
	}
	head = append(head, "Tệp ảnh")
	sheets := []parsers.Sheet{{Rows: []parsers.SheetRow{{Number: 1, Cells: head},
		{Number: 2, Cells: []any{190000018.0, " NGUYỄN  THỊ MẪU ", "15/1/1990", nil, nil, nil, nil, 44259.0, nil, "a.jpg"}},
	}}}
	answers, err := readAnswers(sheets, []string{"a.jpg"})
	wanted := map[idcard.Field]string{idcard.Number: fake, idcard.Name: "NGUYỄN THỊ MẪU", idcard.Born: "1990-01-15", idcard.Issued: "2021-03-04"}
	if err != nil || len(answers) != 1 || !maps.Equal(answers[0].values, wanted) {
		t.Fatal(answers, err)
	}
	sheets[0].Rows[0].Cells = head[1:]
	if _, err := readAnswers(sheets, nil); err == nil {
		t.Fatal("a column is missing")
	}
}

func TestComparingWithTheAnswers(t *testing.T) {
	answers := []answer{
		{[]string{"a.jpg"}, map[idcard.Field]string{idcard.Number: fake, idcard.Name: "NGUYỄN THỊ MẪU", idcard.Born: "1990-01-15"}},
		{[]string{"b.jpg"}, map[idcard.Field]string{idcard.Number: "000190000019", idcard.Name: "TRẦN VĂN THỬ"}},
	}
	rows := []idcard.Row{
		row([]string{"a.jpg"}, nil, fake, "NGUYỄN THỊ MÂU"),
		row([]string{"b.jpg"}, nil, "000190000010", "TRẦN VĂN THỬ"),
	}
	out := compare(rows, answers)
	want(t, out, "Số căn cước: 1/2 đúng, 1 sai, 0 trống, 0 không có đáp án", "Họ tên: 1/2 đúng, 1 sai, 0 trống, 0 không có đáp án",
		"Ngày sinh: 0/1 đúng, 0 sai, 1 trống, 1 không có đáp án", "Dòng đáp án không có ảnh: 0",
		"SỐ SAI MÀ KHÔNG BÁO: 1", "MỤC SAI MÀ KHÔNG BÁO: 1", "Dòng không có trong đáp án: 0")
	for _, secret := range []string{fake, "NGUYỄN", "TRẦN", ".jpg"} {
		if strings.Contains(out, secret) {
			t.Fatal(out)
		}
	}
	// A warned row raises no alarm.
	rows[0].Look, rows[1].Look = []string{"x"}, []string{"x"}
	want(t, compare(rows, answers), "SỐ SAI MÀ KHÔNG BÁO: 0", "MỤC SAI MÀ KHÔNG BÁO: 0")
	// One card read as two rows is right when any of them has the value. A row nobody answered for is not trusted.
	rows = []idcard.Row{
		row([]string{"a.jpg"}, []string{"x"}, "", "SAI"),
		row([]string{"a.jpg"}, []string{"x"}, fake, "NGUYỄN THỊ MẪU"),
		row([]string{"z.jpg"}, nil, fake, "AI ĐÓ"),
	}
	want(t, compare(rows, answers), "Số căn cước: 1/2 đúng, 0 sai, 1 trống, 0 không có đáp án", "Họ tên: 1/2 đúng, 0 sai, 1 trống, 0 không có đáp án",
		"SỐ SAI MÀ KHÔNG BÁO: 1", "MỤC SAI MÀ KHÔNG BÁO: 1", "Dòng không có trong đáp án: 1")
}

// What was not read stays blank in a corrected file unless the person fills it in: that must be seen.
func TestWhatTheAnswersLeaveBlankIsCounted(t *testing.T) {
	rows := []idcard.Row{
		row([]string{"a.jpg"}, nil, fake, "NGUYỄN THỊ MẪU"),
		row([]string{"b.jpg"}, []string{"Không đọc được ảnh"}),
		row([]string{"c.jpg"}, []string{"Chưa đọc được: Họ tên"}, "000190000019"),
	}
	answers, err := readAnswers(written(t, rows), []string{"a.jpg", "b.jpg", "c.jpg"})
	if err != nil {
		t.Fatal(err)
	}
	want(t, compare(rows, answers), "Số căn cước: 2/2 đúng, 0 sai, 0 trống, 1 không có đáp án",
		"Họ tên: 1/1 đúng, 0 sai, 0 trống, 2 không có đáp án", "Dòng đáp án không có ảnh: 0")
}

// An answer whose photo is not in the folder says nothing about the reading.
func TestAnswersWithoutAPhotoAreLeftOut(t *testing.T) {
	answers := []answer{
		{[]string{"a.jpg"}, map[idcard.Field]string{idcard.Number: fake}},
		{nil, map[idcard.Field]string{idcard.Number: fake, idcard.Name: "NGUYỄN THỊ MẪU"}},
	}
	want(t, compare([]idcard.Row{row([]string{"a.jpg"}, nil, fake)}, answers), "Số căn cước: 1/1 đúng, 0 sai, 0 trống, 0 không có đáp án",
		"Họ tên: 0/0 đúng, 0 sai, 0 trống, 1 không có đáp án", "Dòng đáp án không có ảnh: 1")
}

func TestMachineLinesAreSeenWhateverTheirLayout(t *testing.T) {
	for text, seen := range map[string]bool{"XX<<123": true, "NGUYEN < < MAU": true, "NGUYEN«MAU": true, "‹‹": true, "a < b": false, "Họ và tên": false} {
		if machineLines([]parsers.Spot{{Text: "CĂN CƯỚC"}, {Text: text}}) != seen {
			t.Fatal(text)
		}
	}
}
