package knowledge_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"localai/internal/knowledge"
	"localai/internal/parsers"
)

// office is an empty set in a library that reads files as the app does.
func office(t *testing.T) (*knowledge.Library, string) {
	t.Helper()
	_, set, store := shelf(t)
	limits := parsers.DefaultLimits
	limits.HTML, limits.AllRows = limits.Text, true
	return knowledge.New(store.DB, &parsers.Worker{Program: os.Args[0], Args: []string{"worker"}, Limits: limits}), set
}

func goods(n int) (csv string, rows [][]any) {
	var b strings.Builder
	b.WriteString("Mã,Tên hàng,Giá bán\n")
	for i := range n {
		fmt.Fprintf(&b, "SP%05d,Hàng số %d,%d000\n", i, i, i+1)
		rows = append(rows, []any{fmt.Sprintf("SP%05d", i), fmt.Sprintf("Hàng số %d", i), float64(i+1) * 1000})
	}
	return b.String(), rows
}

// Every row of a long table can be found, and each piece says what its columns are.
func TestRowsOfALongTableAreFoundWithTheirColumns(t *testing.T) {
	const n = 3000
	csv, rows := goods(n)
	sheet := must[[]byte](t)(parsers.NewXLSX([]parsers.NewSheet{{Name: "Giá", Head: []string{"Mã", "Tên hàng", "Giá bán"}, Rows: rows}}, parsers.SheetStyle{}))
	for name, file := range map[string][]byte{"gia.csv": []byte(csv), "gia.xlsx": sheet} {
		l, set := office(t)
		if s := must[knowledge.Source](t)(l.Add(t.Context(), set, name, "/x/"+name, file)); s.Error != "" {
			t.Fatalf("%s: %+v", name, s)
		}
		for _, code := range []string{"SP00001", "SP01500", fmt.Sprintf("SP%05d", n-1)} {
			hits := must[[]knowledge.Hit](t)(l.Search(t.Context(), set, code, 3))
			if len(hits) == 0 || !strings.Contains(hits[0].Text, "| "+code+" |") || !strings.Contains(hits[0].Text, "| Tên hàng |") {
				t.Errorf("%s, %s: %.300v", name, code, hits)
			}
		}
	}
}

// The title of a sheet stands above the names of the columns.
func TestTheNamesOfColumnsAreFoundBelowATitle(t *testing.T) {
	l, set, _ := shelf(t)
	text := "# Trang tính “Giá”\ndòng | A | B | C\n1 | BẢNG GIÁ THÁNG 12\n3 | Mã | Tên hàng | Giá bán\n"
	for i := range 80 {
		text += fmt.Sprintf("%d | SP%03d | Hàng số %d | %d000\n", i+4, i, i, i+1)
	}
	must[knowledge.Source](t)(l.Add(t.Context(), set, "gia.xlsx", "/x/gia.xlsx", []byte(text)))
	if hits := must[[]knowledge.Hit](t)(l.Search(t.Context(), set, "SP079", 1)); len(hits) != 1 || !strings.HasPrefix(hits[0].Text, "3 | Mã | Tên hàng | Giá bán\n") {
		t.Errorf("%+v", hits)
	}
}

func TestARowIsNotTakenForTheNamesOfTheColumns(t *testing.T) {
	l, set, _ := shelf(t)
	var text strings.Builder
	for i := range 16 {
		fmt.Fprintf(&text, "| Tên cột rất dài số %d ", i)
	}
	text.WriteString("|\n")
	for i := range 60 {
		fmt.Fprintf(&text, "| K%03d | Kho %d | ghi chú khá dài để đủ chữ cho một đoạn |\n", i, i)
	}
	must[knowledge.Source](t)(l.Add(t.Context(), set, "kho.docx", "/x/kho.docx", []byte(text.String())))
	hits := must[[]knowledge.Hit](t)(l.Search(t.Context(), set, "K059", 1))
	if len(hits) != 1 || strings.Contains(hits[0].Text, "K000") || !strings.HasPrefix(hits[0].Text, "| Tên cột") {
		t.Errorf("%+v", hits)
	}
}

func TestATableOfOneRowIsKept(t *testing.T) {
	l, set, _ := shelf(t)
	must[knowledge.Source](t)(l.Add(t.Context(), set, "a.md", "/x/a.md", []byte("| Hotline | 1900 1234 |")))
	if hits := must[[]knowledge.Hit](t)(l.Search(t.Context(), set, "hotline", 1)); len(hits) != 1 {
		t.Errorf("%+v", hits)
	}
}
