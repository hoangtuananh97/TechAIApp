package parsers

import (
	"fmt"
	"strings"
	"testing"

	"localai/internal/lang"
)

func TestALongTableIsToldAndNotGiven(t *testing.T) {
	var b strings.Builder
	b.WriteString("Ngày;Người bán;Tiền;Ghi chú\n")
	for i := range 5000 {
		note := ""
		if i == 4321 {
			note = "GIAO-GẤP-4321"
		}
		fmt.Fprintf(&b, "%02d/11/2026;%s;1.%03d.000;%s\n", i%30+1, []string{"An", "Bình"}[i%2], i%1000, note)
	}
	b.WriteString("Tổng cộng;;999.999.999.999;\n")
	got, err := readCSV([]byte(b.String()), DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"5.001 hàng dữ liệu và 4 cột", "“Ngày”: ngày, từ 01/11/2026 đến 30/11/2026", "“Người bán”: chữ, gồm An (2.500 hàng), Bình (2.500 hàng)",
		"“Tiền”: số, nhỏ nhất 1.000.000, lớn nhất 1.999.000, tổng 7.497.500.000", "không tính những hàng đã ghi sẵn là tổng cộng", "CHỈ là 20 hàng đầu", "2 | 01/11/2026 | An | 1.000.000"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q is missing in\n%s", want, got)
		}
	}
	if len(got) > 4000 || strings.Contains(got, "999.999.999.999") {
		t.Error(len(got), "bytes for a model")
	}
}

// Who looks through a table piece by piece wants all of it, but no more than the limits allow.
func TestAllRowsOfALongTable(t *testing.T) {
	table := []byte("Mã,Tên\n" + strings.Repeat("A1,ghế gỗ\n", 2000) + "B9,bàn cuối\n")
	w := worker("worker")
	w.Limits.AllRows = true
	if got, err := w.Plain(t.Context(), CSVTable, table); err != nil || !strings.Contains(got, "2002 | B9 | bàn cuối") {
		t.Error(err, len(got))
	}
	w.Limits.Text = 10_000
	if _, err := w.Plain(t.Context(), CSVTable, table); code(err) != CodeBlocks {
		t.Error(err)
	}
	w = worker("worker") // one wide row makes all the others wide
	w.Limits.AllRows, w.Limits.Memory = true, 64<<20
	if _, err := w.Plain(t.Context(), CSVTable, []byte(strings.Repeat("a,", 200)+"\n"+strings.Repeat("b\n", 400_000))); code(err) != CodeMemory {
		t.Error(err)
	}
}

func TestSmallAndOddTables(t *testing.T) {
	for _, c := range []struct{ name, csv, want string }{
		{"all rows", "Mã,Tên\n0901,ghế\n0902,\"bàn, tủ\"\n", "Toàn bộ các hàng:\ndòng | Mã | Tên\n2 | 0901 | ghế\n3 | 0902 | bàn, tủ"},
		{"tabs", "a\tb\nx\t2\n", "“b”: số, nhỏ nhất 2"},
		{"no head", "1,2\n3,4\n", "Bảng có 2 hàng dữ liệu"},
		{"names missing and rows of other lengths", "a,\n1,2,3\n", "“Cột 3”"},
		{"mixed", "a\n1\n2\n3\nhỏng\n", "3 ô là số, 1 ô là chữ"},
		{"only a head", "a,b\n", "Bảng có 0 hàng"},
		{"empty", " \n", ""},
	} {
		got, err := readCSV([]byte(c.csv), DefaultLimits)
		if err != nil || !strings.Contains(got, c.want) || c.want == "" && got != "" {
			t.Errorf("%s: %v\n%s", c.name, err, got)
		}
	}
}

// The notes in a text come from a process of its own, which has to know the language too.
func TestNotesInEnglish(t *testing.T) {
	lang.Set(lang.English)
	t.Cleanup(func() { lang.Set(lang.Vietnamese) })
	got, err := worker("worker").Plain(t.Context(), CSVTable, []byte("Ngày;Tiền\n01/11/2026;1.000.000\n02/11/2026;2.500.000\n04/11/2026;3.000.000\n"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"3 rows of data and 2 columns", "“Ngày”: dates, from 1 Nov 2026 to 4 Nov 2026", "numbers, lowest 1,000,000, highest 3,000,000, total 6,500,000", "All rows:\nrow | Ngày | Tiền\n2 | 01/11/2026 | 1.000.000"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q is missing in\n%s", want, got)
		}
	}
	if left := lang.Missing(); len(left) > 0 {
		t.Errorf("without English: %q", left)
	}
}
