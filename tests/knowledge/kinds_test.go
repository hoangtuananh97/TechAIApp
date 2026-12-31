package knowledge_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/japanese"

	"localai/internal/knowledge"
	"localai/internal/parsers"
)

// pdf is a file with a page for each text.
func pdf(pages ...string) []byte {
	var kids strings.Builder
	for i := range pages {
		fmt.Fprintf(&kids, "%d 0 R ", 4+2*i)
	}
	parts := []string{"<< /Type /Catalog /Pages 2 0 R >>", fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", kids.String(), len(pages)), "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>"}
	for i, text := range pages {
		draw := "BT /F1 12 Tf 50 700 Td (" + text + ") Tj ET"
		parts = append(parts, fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 3 0 R >> >> /Contents %d 0 R >>", 5+2*i),
			fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(draw), draw))
	}
	var b, table bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	for i, p := range parts {
		fmt.Fprintf(&table, "%010d 00000 n \n", b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, p)
	}
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n%strailer << /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF", len(parts)+1, table.String(), len(parts)+1, strings.Index(b.String()+"xref", "xref"))
	return b.Bytes()
}

// Every kind of file that the dialog offers is read and found, with the place where it stands. Pictures and scans need the eyes of the system; internal/parsers tests them.
func TestEveryKindOfDocumentIsFound(t *testing.T) {
	const text = "# Nội quy\n\n## Nghỉ phép\n\nNhân viên có 12 ngày phép mỗi năm."
	const page = "<html><head><meta charset=utf-8></head><body><h1>Nội quy</h1><h2>Nghỉ phép</h2><p>Nhân viên có 12 ngày phép mỗi năm.</p></body></html>"
	word := must[[]byte](t)(parsers.NewDOCX(text))
	sheet := must[[]byte](t)(parsers.NewXLSX([]parsers.NewSheet{{Name: "Phép", Head: []string{"Nhân viên", "Ngày phép"}, Rows: [][]any{{"Lan", 12.0}}}}, parsers.SheetStyle{}))
	const under = "Nội quy › Nghỉ phép"
	for name, c := range map[string]struct {
		file  []byte
		place string
	}{
		"a.txt": {[]byte(text), under}, "a.md": {[]byte(text), under}, "a.markdown": {[]byte(text), under}, "A.DOCX": {word, under}, "a.html": {[]byte(page), under}, "a.htm": {[]byte(page), under},
		"a.xlsx": {sheet, "Trang tính “Phép”"}, "a.xlsm": {sheet, "Trang tính “Phép”"}, "a.csv": {[]byte("Nhân viên;Ngày phép\nLan;12\n"), ""}, "a.tsv": {[]byte("Nhân viên\tNgày phép\nLan\t12\n"), ""},
		"a.pdf": {pdf("Mo dau", "Nhan vien co 12 ngay phep"), "trang 2"},
	} {
		l, set := office(t)
		if s := must[knowledge.Source](t)(l.Add(t.Context(), set, name, "/x/"+name, c.file)); s.Error != "" {
			t.Errorf("%s: %+v", name, s)
			continue
		}
		if hits := must[[]knowledge.Hit](t)(l.Search(t.Context(), set, "ngày phép", 5)); len(hits) != 1 || hits[0].Place != c.place || !strings.Contains(hits[0].Text, "12") {
			t.Errorf("%s: %+v", name, hits)
		}
	}
}

func TestOldJapaneseFilesAreFound(t *testing.T) {
	for name, how := range map[string]encoding.Encoding{"sjis": japanese.ShiftJIS, "euc": japanese.EUCJP} {
		for kind, text := range map[string]string{".txt": "社員は年に12日の有給休暇を取得できます。", ".md": "# 規則\n社員は年に12日の有給休暇を取得できます。", ".csv": "氏名,メモ\r\n田中,有給休暇12日です\r\n"} {
			l, set := office(t)
			file := must[[]byte](t)(how.NewEncoder().Bytes([]byte(text)))
			if s := must[knowledge.Source](t)(l.Add(t.Context(), set, name+kind, "/x/"+name+kind, file)); s.Error != "" {
				t.Errorf("%+v", s)
			}
			if hits := must[[]knowledge.Hit](t)(l.Search(t.Context(), set, "有給休暇", 5)); len(hits) != 1 || !strings.Contains(hits[0].Text, "有給休暇") {
				t.Errorf("%s%s: %+v", name, kind, hits)
			}
		}
	}
}

func TestWhatIsNoDocumentSaysWhy(t *testing.T) {
	l, set := office(t)
	for name, want := range map[string]string{"a.doc": parsers.CodeFormat, "a.pptx": parsers.CodeFormat, "a": parsers.CodeFormat, "a.pdf": parsers.CodeDamaged, "a.docx": parsers.CodeDamaged, "a.xlsx": parsers.CodeDamaged} {
		if s := must[knowledge.Source](t)(l.Add(t.Context(), set, name, "/x/"+name, []byte("chỉ là chữ "+name))); s.Error != want {
			t.Errorf("%s: %+v", name, s)
		}
	}
	if s := must[knowledge.Source](t)(l.Add(t.Context(), set, "cu.docx", "/x/cu.docx", []byte{0xD0, 0xCF, 0x11, 0xE0, 0, 0})); s.Error != parsers.CodeLocked {
		t.Errorf("%+v", s)
	}
}
