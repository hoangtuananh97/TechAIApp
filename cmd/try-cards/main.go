// Command try-cards measures how well a folder of photos of ID cards is read. It is a tool for developers.
//
//	try-cards -photos FOLDER -out RESULT.xlsx
//	try-cards -photos FOLDER -answers CORRECTED.xlsx
//
// The photos are private: the report holds only counts, never a name, a number or the name of a file.
// The details go to the result file, which stays out of git. Correct it in Excel and give it back as the answers.
package main

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
	"golang.org/x/text/unicode/norm"

	"localai/internal/files"
	"localai/internal/idcard"
	"localai/internal/parsers"
)

// The columns of the result file behind those of the fields.
const (
	checkedColumn = "Đã đối chiếu"
	lookColumn    = "Cần xem lại"
	filesColumn   = "Tệp ảnh"
)

const usage = "Cách dùng: try-cards -photos THƯ_MỤC, kèm -out KẾT_QUẢ.xlsx hoặc -answers ĐÁP_ÁN.xlsx"

// Only these skipped endings are named: what stands behind the last dot of a file name may be a part of a person's name.
var namedEndings = []string{".heic", ".heif", ".pdf", ".tif", ".tiff", ".gif", ".bmp", ".dng", ".avif", ".mov", ".mp4", ".xlsx", ".docx", ".txt", ".zip"}

type photo struct {
	name   string
	side   *idcard.Side // nil: the picture could not be read
	code   string       // why
	turned bool
	// machine lines were seen, whether or not they fit the layout
	machine bool
	took    time.Duration
}

// answer is a corrected row. A value the person left empty is not there.
type answer struct {
	files  []string
	values map[idcard.Field]string
}

func main() {
	if len(os.Args) == 3 && os.Args[1] == "worker" && os.Args[2] == "parse" { // the part that reads one file
		if parsers.RunWorker(os.Stdin, os.Stdout) != nil {
			os.Exit(1)
		}
		return
	}
	// An error of these flags would repeat what was typed, so it is not shown.
	flags := flag.NewFlagSet("try-cards", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	folder := flags.String("photos", "", "")
	out := flags.String("out", "", "")
	answers := flags.String("answers", "", "")
	if flags.Parse(os.Args[1:]) != nil || flags.NArg() > 0 || *folder == "" || (*out == "") == (*answers == "") {
		fmt.Println(usage)
		os.Exit(2)
	}
	if err := run(*folder, *out, *answers); err != nil {
		fmt.Println("DỪNG:", err)
		os.Exit(1)
	}
}

// run's errors are all made here: one of the system would name a file.
func run(folder, out, answersFile string) error {
	if out != "" {
		var err error
		if out, err = checkOut(out); err != nil {
			return err
		}
	}
	names, skipped, err := listPhotos(folder)
	if err != nil {
		return err
	}
	w, err := parsers.NewWorker("")
	if err != nil {
		return errors.New("không tìm được chính chương trình này")
	}
	ctx := context.Background()
	// The answers first: reading the photos takes long.
	var answers []answer
	if answersFile != "" {
		b, err := os.ReadFile(answersFile)
		if err != nil {
			return errors.New("không mở được tệp đáp án")
		}
		sheets, err := w.Sheets(ctx, b)
		if err != nil {
			return errors.New("không đọc được tệp đáp án: " + code(err))
		}
		if answers, err = readAnswers(sheets, names); err != nil {
			return err
		}
	}
	var photos []photo
	var shots []idcard.Shot
	for _, name := range names {
		p := read(ctx, w, folder, name)
		photos = append(photos, p)
		shots = append(shots, idcard.Shot{File: name, Side: p.side})
	}
	rows := idcard.Merge(shots)
	fmt.Print(report(photos, skipped, rows))
	switch {
	case answersFile != "":
		fmt.Print(compare(rows, answers))
	case len(names) == 0:
		fmt.Println("Không có ảnh nào, không ghi tệp kết quả.")
	default:
		b, err := table(rows)
		if err != nil {
			return errors.New("không tạo được tệp kết quả: " + code(err))
		}
		if err := writeNew(out, b); err != nil {
			return err
		}
		fmt.Println("Đã ghi tệp kết quả.")
	}
	return nil
}

func read(ctx context.Context, w *parsers.Worker, folder, name string) (p photo) {
	p.name = name
	start := time.Now()
	defer func() { p.took = time.Since(start) }()
	b, err := os.ReadFile(filepath.Join(folder, name))
	if err != nil {
		p.code = "file_unreadable"
		return p
	}
	lines, turn, err := w.Words(ctx, b)
	if err != nil {
		p.code = code(err)
		return p
	}
	side := idcard.Read(lines)
	p.side, p.turned, p.machine = &side, turn != 0, side.Zone != nil || machineLines(lines)
	return p
}

// machineLines says whether a picture has lines with the filler of the machine lines, which the reader may give as "«".
func machineLines(lines []parsers.Spot) bool {
	fillers := strings.NewReplacer("«", "<<", "‹", "<")
	return slices.ContainsFunc(lines, func(l parsers.Spot) bool {
		return strings.Contains(fillers.Replace(strings.Join(strings.Fields(l.Text), "")), "<<")
	})
}

// code is all that is told about an error: its text could hold a name.
func code(err error) string {
	var e *parsers.Error
	if errors.As(err, &e) {
		return e.Code
	}
	return "other"
}

// listPhotos returns the pictures right inside a folder, and how many other files there are of each ending.
func listPhotos(folder string) (names []string, skipped map[string]int, err error) {
	list, err := os.ReadDir(folder)
	if err != nil {
		return nil, nil, errors.New("không mở được thư mục ảnh")
	}
	skipped = map[string]int{}
	for _, e := range list {
		if strings.HasPrefix(e.Name(), ".") || !e.Type().IsRegular() {
			continue
		}
		if parsers.IsPicture(e.Name()) {
			names = append(names, e.Name())
			continue
		}
		ending := strings.ToLower(filepath.Ext(e.Name()))
		if !slices.Contains(namedEndings, ending) {
			ending = ""
		}
		skipped[ending]++
	}
	slices.SortFunc(names, func(a, b string) int {
		if files.Before(a, b) {
			return -1
		}
		return 1
	})
	return names, skipped, nil
}

// checkOut refuses a result file that git could pick up, or that is there: it may be the corrected one.
// It returns the path it has checked, which is the one to write.
func checkOut(out string) (string, error) {
	if !strings.EqualFold(filepath.Ext(out), ".xlsx") {
		return "", errors.New("tệp kết quả phải có đuôi .xlsx")
	}
	dir, err := filepath.Abs(filepath.Dir(out))
	if err == nil {
		dir, err = filepath.EvalSymlinks(dir)
	}
	if err != nil {
		return "", errors.New("không mở được thư mục của tệp kết quả")
	}
	full := filepath.Join(dir, filepath.Base(out))
	if _, err := os.Lstat(full); err == nil {
		return "", errors.New("tệp kết quả đã có, không ghi đè")
	}
	for {
		if _, err := os.Lstat(filepath.Join(dir, ".git")); !errors.Is(err, os.ErrNotExist) {
			return "", errors.New("tệp kết quả phải nằm ngoài mọi thư mục git")
		}
		up := filepath.Dir(dir)
		if up == dir {
			return full, nil
		}
		dir = up
	}
}

// writeNew writes a file that only its owner may read, and never over another one.
func writeNew(path string, b []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return errors.New("không ghi được tệp kết quả")
	}
	_, err = f.Write(b)
	if errors.Join(err, f.Close()) != nil {
		return errors.New("không ghi được tệp kết quả")
	}
	return nil
}

// table is the result file, with the columns of the Excel file the app will make.
func table(rows []idcard.Row) ([]byte, error) {
	s := parsers.NewSheet{Name: "Căn cước"}
	for _, f := range idcard.Fields {
		s.Head = append(s.Head, idcard.Title(f))
	}
	s.Head = append(s.Head, checkedColumn, lookColumn, filesColumn)
	for _, r := range rows {
		var cells []any
		for _, f := range idcard.Fields {
			cells = append(cells, r.Values[f])
		}
		s.Rows = append(s.Rows, append(cells, strings.Join(r.Checked, ", "), strings.Join(r.Look, "; "), strings.Join(r.Files, ", ")))
	}
	return parsers.NewXLSX([]parsers.NewSheet{s}, parsers.SheetStyle{Lines: true})
}

// plain is a text as it is compared: one space between words, and letters with marks put together.
func plain(s string) string { return norm.NFC.String(strings.Join(strings.Fields(s), " ")) }

// readAnswers takes the rows of the first sheet of the corrected file. names are those of the photos.
func readAnswers(sheets []parsers.Sheet, names []string) ([]answer, error) {
	if len(sheets) == 0 {
		return nil, errors.New("tệp đáp án trống")
	}
	rows := sheets[0].Rows
	at := map[string]int{}
	for i, c := range rows[0].Cells {
		if t, ok := c.(string); ok {
			at[plain(t)] = i
		}
	}
	titles := []string{filesColumn}
	for _, f := range idcard.Fields {
		titles = append(titles, idcard.Title(f))
	}
	for _, t := range titles {
		if _, ok := at[t]; !ok {
			return nil, errors.New("tệp đáp án thiếu cột " + t)
		}
	}
	var out []answer
	for _, r := range rows[1:] {
		cell := func(title string) any {
			if i := at[title]; i < len(r.Cells) {
				return r.Cells[i]
			}
			return nil
		}
		list, _ := cell(filesColumn).(string)
		a := answer{filesIn(list, names), map[idcard.Field]string{}}
		for _, f := range idcard.Fields {
			if v := value(f, cell(idcard.Title(f))); v != "" {
				a.values[f] = v
			}
		}
		out = append(out, a)
	}
	return out, nil
}

// value is a cell in the form Read gives the field, however Excel saved it.
func value(f idcard.Field, cell any) string {
	number, isNumber := cell.(float64)
	s := ""
	if cell != nil {
		s = plain(fmt.Sprint(cell))
	}
	switch f {
	case idcard.Number:
		// A number typed into an empty cell loses its zeros in front.
		if isNumber {
			return fmt.Sprintf("%012s", strconv.FormatFloat(number, 'f', -1, 64))
		}
		return strings.ReplaceAll(s, " ", "")
	case idcard.Born, idcard.Issued, idcard.Expires:
		if isNumber { // a day in a look that was not known to be one
			if t, err := excelize.ExcelDateToTime(number, false); err == nil {
				return t.Format(time.DateOnly)
			}
		}
		if d, ok := parsers.Day(s, false); ok {
			return d
		}
	}
	return s
}

// filesIn finds the photos named in a cell. A comma may stand inside a name, so the cell is not just split:
// at each place the longest name of the folder that ends there or before ", " is taken.
func filesIn(cell string, names []string) (out []string) {
	for rest := plain(cell); rest != ""; {
		found, size := "", 0
		for _, n := range names {
			if p := plain(n); len(p) > size && (rest == p || strings.HasPrefix(rest, p+", ")) {
				found, size = n, len(p)
			}
		}
		if found == "" { // a photo that is not there any more
			_, rest, _ = strings.Cut(rest, ", ")
			continue
		}
		out = append(out, found)
		rest = strings.TrimPrefix(rest[size:], ", ")
	}
	return out
}

// report counts what was read. It must hold nothing that stands on a card or names a file.
func report(photos []photo, skipped map[string]int, rows []idcard.Row) string {
	var out strings.Builder
	line := func(format string, a ...any) { fmt.Fprintf(&out, format+"\n", a...) }
	sides := map[string]*idcard.Side{}
	failed, reasons := map[string]int{}, map[string]int{}
	var front, back, machine, zones, checked, turned, both, look int
	var first, longest time.Duration
	for i, p := range photos {
		if i == 0 {
			first = p.took
		} else {
			longest = max(longest, p.took)
		}
		if p.side == nil {
			failed[p.code]++
			continue
		}
		sides[p.name] = p.side
		if p.side.Front {
			front++
		}
		if p.side.Back {
			back++
		}
		if p.machine {
			machine++
		}
		if z := p.side.Zone; z != nil {
			zones++
			if z.Number != "" && z.Born != "" && z.Expires != "" {
				checked++
			}
		}
		if p.turned {
			turned++
		}
	}
	for _, r := range rows {
		// The sides as Merge tells them apart: a picture that shows neither counts as a front.
		var f, b bool
		for _, name := range r.Files {
			if s := sides[name]; s != nil && s.Trouble == "" {
				f, b = f || s.Front || !s.Back, b || s.Back
			}
		}
		if f && b {
			both++
		}
		if len(r.Look) > 0 {
			look++
		}
		for _, why := range r.Look {
			kind, _, _ := strings.Cut(why, ":") // behind it stand names of fields
			reasons[kind]++
		}
	}
	line("Số ảnh: %d", len(photos))
	if len(skipped) > 0 {
		var list []string
		for _, ending := range slices.Sorted(maps.Keys(skipped)) {
			if ending != "" {
				list = append(list, fmt.Sprintf("%d %s", skipped[ending], ending))
			}
		}
		if n := skipped[""]; n > 0 {
			list = append(list, fmt.Sprintf("%d đuôi khác", n))
		}
		line("Bỏ qua: %s", strings.Join(list, ", "))
	}
	for _, c := range slices.Sorted(maps.Keys(failed)) {
		line("Không đọc được: %d %s", failed[c], c)
	}
	line("Số mặt trước: %d", front)
	line("Số mặt sau: %d", back)
	line("Ảnh có dòng máy đọc: %d, đúng bố cục: %d, đủ chữ số kiểm tra: %d", machine, zones, checked)
	line("Ảnh phải xoay: %d", turned)
	line("Giây cho ảnh đầu: %.1f; ảnh lâu nhất trong số còn lại: %.1f", first.Seconds(), longest.Seconds())
	line("Dòng: %d", len(rows))
	line("Dòng ghép đủ hai mặt: %d", both)
	line("Dòng cần xem lại: %d", look)
	for _, kind := range slices.SortedFunc(maps.Keys(reasons), func(a, b string) int {
		return cmp.Or(reasons[b]-reasons[a], strings.Compare(a, b))
	}) {
		line("  %d %s", reasons[kind], kind)
	}
	return out.String()
}

// compare counts how often each field is wholly right, and the wrong values that came without a warning.
// An answer for no photo of the folder says nothing about the reading.
func compare(rows []idcard.Row, answers []answer) string {
	var out strings.Builder
	line := func(format string, a ...any) { fmt.Fprintf(&out, format+"\n", a...) }
	ours := func(r idcard.Row, f idcard.Field) string { return plain(r.Values[f]) }
	belongs := func(r idcard.Row, a answer) bool {
		return slices.ContainsFunc(r.Files, func(n string) bool { return slices.Contains(a.files, n) })
	}
	gone := len(answers)
	answers = slices.DeleteFunc(slices.Clone(answers), func(a answer) bool { return len(a.files) == 0 })
	gone -= len(answers)
	for _, f := range idcard.Fields {
		var all, right, wrong, empty, blank int
		for _, a := range answers {
			want := a.values[f]
			if want == "" { // also a value that was not read and that nobody filled in
				blank++
				continue
			}
			all++
			var is, gave bool
			for _, r := range rows {
				if belongs(r, a) {
					is, gave = is || ours(r, f) == want, gave || ours(r, f) != ""
				}
			}
			switch {
			case is:
				right++
			case gave:
				wrong++
			default:
				empty++
			}
		}
		line("%s: %d/%d đúng, %d sai, %d trống, %d không có đáp án", idcard.Title(f), right, all, wrong, empty, blank)
	}
	// A value without a warning is wrong unless every answer for its row says the same.
	var numbers, others, alone int
	for _, r := range rows {
		mine := slices.DeleteFunc(slices.Clone(answers), func(a answer) bool { return !belongs(r, a) })
		if len(mine) == 0 {
			alone++
		}
		if len(r.Look) > 0 {
			continue
		}
		for _, f := range idcard.Fields {
			v := ours(r, f)
			if v == "" || len(mine) > 0 && !slices.ContainsFunc(mine, func(a answer) bool { return a.values[f] != v }) {
				continue
			}
			if f == idcard.Number {
				numbers++
			} else {
				others++
			}
		}
	}
	line("Dòng đáp án không có ảnh: %d", gone)
	line("Dòng không có trong đáp án: %d", alone)
	line("SỐ SAI MÀ KHÔNG BÁO: %d", numbers)
	line("MỤC SAI MÀ KHÔNG BÁO: %d", others)
	return out.String()
}
