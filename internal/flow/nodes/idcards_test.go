package nodes

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/xuri/excelize/v2"

	"localai/internal/flow"
	"localai/internal/parsers"
)

// cardPhotos are the lines on made-up photos, by what is in the file.
var cardPhotos = map[string][]string{
	"front": {"Số / No.: 000190000018", "Họ và tên / Full name: NGUYỄN THỊ MẪU", "Ngày sinh / Date of birth: 15/01/1990", "Giới tính / Sex: Nữ", "Quốc tịch / Nationality: Việt Nam",
		"Quê quán / Place of origin: Xã Mẫu, Hà Nội", "Nơi thường trú / Place of residence: Số 1 Đường Mẫu, Hà Nội", "Có giá trị đến: Không thời hạn"},
	"back":    {"Ngày, tháng, năm / Date, month, year: 01/06/2021", "IDVNM1900000185000190000018<<0", "9001158F3001156VNM<<<<<<<<<<<1", "NGUYEN<<THI<MAU<<<<<<<<<<<<<<<"},
	"blank":   {},
	"formula": {"Số / No.: 000190000018", "Họ và tên / Full name: =SUM(A)", "Nơi thường trú / Place of residence: =1+1"},

	"new front": {"Số định danh cá nhân / Personal identification number: 000205000018", "Họ, chữ đệm và tên khai sinh / Full name: TRẦN VĂN THỬ", "Ngày, tháng, năm sinh / Date of birth: 20/02/2005",
		"Giới tính / Sex: Nam", "Quốc tịch / Nationality: Việt Nam"},
	"new back": {"Nơi cư trú / Place of residence: Số 2 Đường Mẫu, Hà Nội", "Nơi đăng ký khai sinh / Place of birth: Phường Thử, Hà Nội", "Ngày, tháng, năm cấp / Date of issue: 01/08/2024",
		"Ngày, tháng, năm hết hạn / Date of expiry: 20/02/2045", "IDVNM2050000180000205000018<<0", "0502205M4502203VNM<<<<<<<<<<<0", "TRAN<<VAN<THU<<<<<<<<<<<<<<<<<"},
	// A card with a barcode has no machine lines.
	"barcode front": {"Số: 000088000018", "Họ và tên: LÊ VĂN MẪU", "Ngày, tháng, năm sinh: 10/10/1988", "Giới tính: Nam", "Quốc tịch: Việt Nam", "Quê quán: Xã Thử, Hà Nội", "Nơi thường trú: Số 3 Đường Mẫu, Hà Nội",
		"Có giá trị đến: 10/10/2028"},
	"barcode back": {"Đặc điểm nhân dạng: Nốt ruồi cách 1 cm", "Ngày, tháng, năm / Date, month, year: 05/03/2019"},
}

// cardReader reads those photos. Any other file fails with the code that is in it.
type cardReader struct{ fakeReader }

func (cardReader) Words(_ context.Context, file []byte) (lines []parsers.Spot, turned int, err error) {
	texts, ok := cardPhotos[string(file)]
	if !ok {
		return nil, 0, &parsers.Error{Code: string(file)}
	}
	for i, text := range texts {
		lines = append(lines, parsers.Spot{Text: text, Right: 900, Top: float64(40 * i), Bottom: float64(40*i + 30)})
	}
	return lines, 0, nil
}

// busyReader has no time for the fronts while it is busy.
type busyReader struct {
	cardReader
	busy atomic.Bool
}

func (r *busyReader) Words(ctx context.Context, file []byte) ([]parsers.Spot, int, error) {
	if r.busy.Load() && string(file) == "front" {
		return nil, 0, &parsers.Error{Code: parsers.CodeTime}
	}
	return r.cardReader.Words(ctx, file)
}

// stumblingReader fails on the fronts a number of times without any fault of the photo.
type stumblingReader struct {
	cardReader
	code          string
	stumbles      int32
	fronts, other atomic.Int32
}

func (r *stumblingReader) Words(ctx context.Context, file []byte) ([]parsers.Spot, int, error) {
	if string(file) != "front" {
		r.other.Add(1)
	} else if r.fronts.Add(1) <= r.stumbles {
		return nil, 0, &parsers.Error{Code: r.code}
	}
	return r.cardReader.Words(ctx, file)
}

const cardNodes = `{"id":"f","type":"in.files@1","params":{"types":["picture"]}},{"id":"r","type":"id.read@1"},{"id":"t","type":"id.table@1"},{"id":"w","type":"table.write@1"},` + showZ

var cardWires = []string{"f.f>r.f", "r.d>t.r", "f.f>t.f", "t.b>w.b_1", "w.f>z.v"}

// cardBench reads cards with a made-up reader.
func cardBench(t *testing.T, r Reader) bench {
	t.Helper()
	return start(t, idRead(r))
}

// readCards runs the photos through the steps. They come in pairs: a name and what is in the file.
func (b bench) readCards(photos ...string) string {
	b.t.Helper()
	var files []string
	for i := 0; i < len(photos); i += 2 {
		files = append(files, b.file(photos[i], []byte(photos[i+1])))
	}
	return b.begin(`{"f":[`+strings.Join(files, ",")+`]}`, cardNodes, cardWires...)
}

// cardRows are the rows of the Excel file, the first with the names of the columns.
func (b bench) cardRows(run string) (rows [][]string) {
	b.t.Helper()
	_, file := b.made(run, "z")
	sheets, err := worker().Sheets(b.t.Context(), file)
	if err != nil || len(sheets) != 1 {
		b.t.Fatal(sheets, err)
	}
	for _, r := range sheets[0].Rows {
		row := make([]string, 14)
		for i, c := range r.Cells {
			row[i] = cellText(c)
		}
		rows = append(rows, row)
	}
	return rows
}

// lone is the row of a photo that gives no values.
func lone(why, file string) []string { return append(make([]string, 10), "0", "", why, file) }

func (b bench) hasRows(run string, want ...[]string) {
	b.t.Helper()
	if got := b.cardRows(run)[1:]; !slices.EqualFunc(got, want, slices.Equal) {
		b.t.Errorf("got  %q\nwant %q", got, want)
	}
}

var mau = []string{"000190000018", "000190000018", "NGUYỄN THỊ MẪU", "1990-01-15", "Nữ", "Việt Nam", "Xã Mẫu, Hà Nội", "Số 1 Đường Mẫu, Hà Nội", "2021-06-01", "Không thời hạn", "95",
	"số căn cước, họ tên (chưa đối chiếu dấu), ngày sinh, giới tính", ""}

func TestCardsBecomeATable(t *testing.T) {
	b := cardBench(t, cardReader{})
	run := b.readCards("anh 10.jpg", "front", "anh 2.jpg", "back")
	b.until(run, "done")
	b.hasRows(run, append(slices.Clone(mau), "anh 2.jpg, anh 10.jpg"))
	if got, want := b.cardRows(run)[0], []string{"Số căn cước", "Mã số thuế", "Họ tên", "Ngày sinh", "Giới tính", "Quốc tịch", "Quê quán / Nơi đăng ký khai sinh", "Nơi thường trú / Nơi cư trú",
		"Ngày cấp", "Ngày hết hạn", "Độ tin cậy (%)", "Đã đối chiếu", "Cần xem lại", "Tệp ảnh"}; !slices.Equal(got, want) {
		t.Errorf("%q", got)
	}
	// In Excel the number is a text, so its zeros stay, and a day is a date.
	x := b.workbook(run)
	sheet := x.GetSheetName(0)
	for _, cell := range []string{"A2", "B2"} { // the tax code is the same number
		if kind, err := x.GetCellType(sheet, cell); err != nil || kind != excelize.CellTypeSharedString && kind != excelize.CellTypeInlineString {
			t.Error("the number is not a text", cell, kind, err)
		}
	}
	if shown, err := x.GetCellValue(sheet, "D2"); err != nil || shown != "15/01/1990" {
		t.Error(shown, err)
	}
}

func (b bench) workbook(run string) *excelize.File {
	b.t.Helper()
	_, file := b.made(run, "z")
	x, err := excelize.OpenReader(bytes.NewReader(file))
	if err != nil {
		b.t.Fatal(err)
	}
	b.t.Cleanup(func() { _ = x.Close() })
	return x
}

func TestOneBadPhotoDoesNotStopTheOthers(t *testing.T) {
	b := cardBench(t, cardReader{})
	run := b.readCards("a.jpg", "front", "b.jpg", parsers.CodePicture, "c.jpg", "back")
	b.until(run, "done")
	b.hasRows(run, append(slices.Clone(mau), "a.jpg, c.jpg"), lone("Không đọc được ảnh", "b.jpg"))
}

func TestOnlyBadPhotos(t *testing.T) {
	b := cardBench(t, cardReader{})
	run := b.readCards("a.jpg", parsers.CodePicture, "b.jpg", parsers.CodePixels, "c.jpg", parsers.CodeNoWords)
	b.until(run, "done")
	b.hasRows(run, lone("Không đọc được ảnh", "a.jpg"), lone("Không đọc được ảnh", "b.jpg"), lone("Không đọc được ảnh", "c.jpg"))
}

// The step says what went wrong with such a photo, and the table still has its name.
func TestAPhotoThatStopsTheReader(t *testing.T) {
	b := cardBench(t, cardReader{})
	run := b.readCards("a.jpg", "front", "b.jpg", parsers.CodeTime, "c.jpg", "back", "d.jpg", parsers.CodeMemory, "e.jpg", parsers.CodeCrashed)
	v := b.ends(run, "done")
	var codes []string
	for _, e := range v.Errors {
		codes = append(codes, fmt.Sprint(e.Node, e.Item, e.Code))
	}
	if v.Code != "partial" || !slices.Equal(codes, []string{"r1" + parsers.CodeTime, "r3" + parsers.CodeMemory, "r4" + parsers.CodeCrashed}) {
		t.Error(v.Code, codes)
	}
	b.hasRows(run, append(slices.Clone(mau), "a.jpg, c.jpg"), lone("Không đọc được ảnh", "b.jpg"), lone("Không đọc được ảnh", "d.jpg"), lone("Không đọc được ảnh", "e.jpg"))
}

func TestAPhotoIsReadAgainWhenTheReaderStumbles(t *testing.T) {
	for _, code := range []string{parsers.CodeCrashed, parsers.CodeTime, parsers.CodeMemory} {
		r := &stumblingReader{code: code, stumbles: 1}
		b := cardBench(t, r)
		run := b.readCards("a.jpg", "front", "b.jpg", "back")
		if v := b.ends(run, "done"); v.Code != "" || len(v.Errors) != 0 {
			t.Error(code, v.Code, v.Errors)
		}
		b.hasRows(run, append(slices.Clone(mau), "a.jpg, b.jpg"))
		if r.fronts.Load() != 2 || r.other.Load() != 1 {
			t.Error(code, r.fronts.Load(), r.other.Load())
		}
	}
}

func TestAPhotoIsReadAgainOnlyOnce(t *testing.T) {
	r := &stumblingReader{code: parsers.CodeCrashed, stumbles: 100}
	b := cardBench(t, r)
	run := b.readCards("a.jpg", "front", "b.jpg", "back")
	if v := b.ends(run, "done"); v.Code != "partial" || len(v.Errors) != 1 || v.Errors[0].Code != parsers.CodeCrashed {
		t.Error(v.Code, v.Errors)
	}
	b.hasRows(run, lone("Không đọc được ảnh", "a.jpg"),
		[]string{"000190000018", "000190000018", "", "1990-01-15", "Nữ", "", "", "", "2021-06-01", "", "95", "", "Thiếu mặt trước; Số căn cước chưa được xác nhận", "b.jpg"})
	if r.fronts.Load() != 2 {
		t.Error(r.fronts.Load())
	}
}

// A late photo joins its other side, and nothing is left of the row it had alone.
func TestAPhotoThatIsReadLater(t *testing.T) {
	r := &busyReader{}
	r.busy.Store(true)
	b := cardBench(t, r)
	run := b.readCards("a.jpg", "front", "b.jpg", "back")
	if v := b.ends(run, "done"); v.Code != "partial" {
		t.Error(v.Code)
	}
	b.hasRows(run, lone("Không đọc được ảnh", "a.jpg"),
		[]string{"000190000018", "000190000018", "", "1990-01-15", "Nữ", "", "", "", "2021-06-01", "", "95", "", "Thiếu mặt trước; Số căn cước chưa được xác nhận", "b.jpg"})
	r.busy.Store(false)
	if err := b.Resume(t.Context(), run); err != nil {
		t.Fatal(err)
	}
	b.until(run, "done")
	b.hasRows(run, append(slices.Clone(mau), "a.jpg, b.jpg"))
}

// Photos are added to an earlier run by a new one with the old photos and the new. Only the new ones are read.
func TestAddingAPhotoReadsOnlyThatOne(t *testing.T) {
	r := &stumblingReader{}
	b := cardBench(t, r)
	first := b.readCards("a.jpg", "front")
	v := b.until(first, "done")
	if v.Files != 1 || v.First != "a.jpg" || !v.More {
		t.Errorf("%+v", v.RunInfo)
	}
	var photos []json.RawMessage
	if err := json.Unmarshal(v.Options.Form["f"], &photos); err != nil {
		t.Fatal(err)
	}
	form, _ := json.Marshal(append(photos, json.RawMessage(b.file("b.jpg", []byte("back")))))
	second, problems, err := b.Start(t.Context(), v.Workflow, flow.StartOptions{Form: map[string]json.RawMessage{"f": form}})
	if err != nil || second == "" {
		t.Fatal(problems, err)
	}
	b.until(second, "done")
	b.hasRows(second, append(slices.Clone(mau), "a.jpg, b.jpg"))
	if r.fronts.Load() != 1 || r.other.Load() != 1 {
		t.Error("read again", r.fronts.Load(), r.other.Load())
	}
	// Without the first run the second one still has everything.
	if err := b.Remove(t.Context(), first); err != nil {
		t.Fatal(err)
	}
	runs, err := b.Runs(t.Context(), v.Workflow)
	if err != nil || len(runs) != 1 || runs[0].Files != 2 || runs[0].First != "a.jpg" {
		t.Errorf("%+v %v", runs, err)
	}
	b.hasRows(second, append(slices.Clone(mau), "a.jpg, b.jpg"))
	f, err := b.File(b.chosen(second, "f")[0])
	if err != nil {
		t.Fatal("the photo is gone", err)
	}
	_ = f.Close()
}

// chosen are the files that were chosen for a run.
func (b bench) chosen(run, node string) (refs []flow.FileRef) {
	b.t.Helper()
	v, err := b.View(b.t.Context(), run)
	if err != nil || json.Unmarshal(v.Options.Form[node], &refs) != nil {
		b.t.Fatal(err)
	}
	return refs
}

func TestAPhotoWithoutWords(t *testing.T) {
	b := cardBench(t, cardReader{})
	run := b.readCards("a.jpg", "blank")
	b.until(run, "done")
	b.hasRows(run, lone("Không phải căn cước", "a.jpg"))
}

func TestNoReaderIsAFailure(t *testing.T) {
	b := cardBench(t, cardReader{})
	v := b.ends(b.readCards("a.jpg", parsers.CodeScanned, "b.jpg", parsers.CodeScanned), "failed")
	if v.Code != parsers.CodeScanned || slices.ContainsFunc(v.Nodes, func(n flow.NodeState) bool { return n.Node == "t" }) {
		t.Errorf("%s %+v", v.Code, v.Nodes)
	}
}

func TestANameIsNeverAFormula(t *testing.T) {
	b := cardBench(t, cardReader{})
	run := b.readCards("a.jpg", "formula")
	b.until(run, "done")
	x := b.workbook(run)
	for cell, want := range map[string]string{"C2": "=SUM(A)", "H2": "=1+1"} {
		shown, err := x.GetCellValue(x.GetSheetName(0), cell)
		formula, bad := x.GetCellFormula(x.GetSheetName(0), cell)
		if err != nil || bad != nil || shown != want || formula != "" {
			t.Errorf("%s shows %q with the formula %q %v %v", cell, shown, formula, err, bad)
		}
	}
}

func TestNoPhotoGivesNoRow(t *testing.T) {
	b := cardBench(t, cardReader{})
	run := b.begin("", strings.Replace(cardNodes, `"in.files@1","params":{`, `"in.file@1","params":{"required":false,`, 1), cardWires...)
	if v := b.until(run, "done"); !slices.ContainsFunc(v.Nodes, func(n flow.NodeState) bool { return n.Node == "t" && n.State == "skipped" }) {
		t.Errorf("%+v", v.Nodes)
	}
	// An empty list is not a missing one: the table has only its head.
	run = b.begin("", strings.Replace(cardNodes, `"params":{`, `"params":{"required":false,`, 1), cardWires...)
	b.until(run, "done")
	b.hasRows(run)
}

// Somebody can wire anything into the step that puts the cards together.
func TestOnlyCardsArePutTogether(t *testing.T) {
	file := flow.Value{Kind: flow.File, Data: json.RawMessage(`{"id":"x","name":"a.jpg"}`)}
	for _, c := range []struct {
		card, code string
		files      int
	}{
		{`{"values":{"number":"000190000018","salary":"5"}}`, "", 1},
		{`{"values":{"number":"000190000018"}}`, "list_length", 2},
		{`{"values":{"number":"12"}}`, "unexpected", 1},
		{`{"values":{"number":5}}`, "unexpected", 1},
		{`{"total":5}`, "unexpected", 1},
		{`[1]`, "unexpected", 1},
		{`null`, "unexpected", 1},
	} {
		v, _ := flow.NewValue(flow.JSON, json.RawMessage(c.card))
		res, code := direct(t, idTable(), `{}`, map[string]flow.Value{"r": flow.ListValue(v), "f": flow.ListValue(slices.Repeat([]flow.Value{file}, c.files)...)})
		if code != c.code {
			t.Errorf("%s: %q", c.card, code)
		}
		if g, ok := res["b"].Grid(); c.code == "" && (!ok || len(g.Columns) != 14 || len(g.Rows) != 1 || g.Rows[0][0] != "000190000018" || g.Rows[0][2] != nil || g.Rows[0][13] != "a.jpg") {
			t.Errorf("%+v", g)
		}
	}
}

func TestCardsInEnglish(t *testing.T) {
	useEnglish(t)
	b := cardBench(t, cardReader{})
	run := b.readCards("a.jpg", "front", "b.jpg", parsers.CodePicture)
	b.until(run, "done")
	rows := b.cardRows(run)
	if got := rows[0]; got[0] != "ID number" || got[12] != "To check" || rows[2][12] != "The photo could not be read" {
		t.Errorf("%q", rows)
	}
	noVietnamese(t)
}
