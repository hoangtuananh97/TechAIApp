package parsers

import (
	"strings"
	"testing"
)

func TestSingleLinesOfWord(t *testing.T) {
	p := func(props, text string) string {
		return `<w:p>` + props + `<w:r><w:rPr><w:b/></w:rPr><w:t>` + text + `</w:t></w:r></w:p>`
	}
	const list = `<w:pPr><w:numPr><w:ilvl w:val="0"/><w:numId w:val="3"/></w:numPr></w:pPr>`
	file := docx(t, p("", "Mở")+`<w:p/>`+`<w:tbl><w:tr><w:tc>`+p("", "A")+`</w:tc><w:tc>`+p("", "B")+`</w:tc></w:tr></w:tbl>`+p(list, "Một")+p(list, "Hai")+p("", "Hết"), nil)
	w := worker("worker")
	show := func(file []byte) string {
		lines, err := w.Lines(t.Context(), file)
		if err != nil {
			t.Fatal(err)
		}
		plain, err := w.Plain(t.Context(), DOCX, file)
		var all []string
		for _, l := range lines {
			all = append(all, l.Text)
		}
		if err != nil || plain != strings.Join(all, "\n") {
			t.Fatal(plain, all, err)
		}
		return strings.Join(all, "/")
	}
	lines, err := w.Lines(t.Context(), file)
	if err != nil || show(file) != "Mở/| A | B |/- Một/- Hai/Hết" || lines[1].Block != -1 || lines[3].Block != 4 {
		t.Fatal(lines, err)
	}
	out, err := w.Write(t.Context(), DOCX, file, Edited, []Change{
		{Block: 0, Before: []string{"Đầu"}},
		{Block: 3, Pieces: []Piece{{Text: "Một <mới>"}}, After: []string{"Rưỡi", "Gần hai"}},
		{Block: 4, Drop: true},
	}, "")
	if err != nil || show(out) != "Đầu/Mở/| A | B |/- Một <mới>/- Rưỡi/- Gần hai/Hết" {
		t.Fatal(err, show(out))
	}
	if x := part(t, out, "word/document.xml"); strings.Count(x, "<w:b/>") != strings.Count(part(t, file, "word/document.xml"), "<w:b/>")+2 {
		t.Fatal("the look got lost", x)
	}
}

func TestAddingBesideHeadingsAndFootnotes(t *testing.T) {
	w := worker("worker")
	file := docx(t, sample, notes())
	lines, err := w.Lines(t.Context(), file)
	if err != nil || lines[0].Text != "# Contract" || !lines[1].Rich || lines[0].Rich || strings.Contains(lines[len(lines)-1].Text, "Taxes") {
		t.Fatal(lines, err)
	}
	out, err := w.Write(t.Context(), DOCX, file, Edited, []Change{{Block: 0, After: []string{"Plain"}}, {Block: lines[len(lines)-1].Block, After: []string{"End"}}}, "")
	if err != nil {
		t.Fatal(err)
	}
	after, err := w.Lines(t.Context(), out)
	if err != nil || after[1].Text != "Plain" || after[len(after)-1].Text != "End" || strings.Contains(part(t, out, "word/footnotes.xml"), "End") {
		t.Fatal(after, err)
	}
}

func TestHeadingsOfWordKeepTheirLevel(t *testing.T) {
	p := func(props, text string) string {
		return `<w:p><w:pPr>` + props + `</w:pPr><w:r><w:t>` + text + `</w:t></w:r></w:p>`
	}
	file := docx(t, p(`<w:pStyle w:val="Heading1"/>`, "Một")+p(`<w:pStyle w:val="heading 3"/>`, "Ba")+p(`<w:outlineLvl w:val="1"/>`, "Hai")+p(`<w:pStyle w:val="Heading2"/><w:outlineLvl w:val="3"/>`, "Bốn")+
		p(`<w:pStyle w:val="Heading9"/>`, "Sâu")+p(`<w:pStyle w:val="HeadingOfMine"/>`, "Riêng")+p(`<w:outlineLvl w:val="x"/>`, "Hỏng"), nil)
	got, err := worker("worker").Plain(t.Context(), DOCX, file)
	if want := "# Một\n### Ba\n## Hai\n#### Bốn\n###### Sâu\n# Riêng\n# Hỏng"; err != nil || got != want {
		t.Errorf("%v\n%s", err, got)
	}
}

// Word names its own styles in English in every language, but not their ids: a Japanese one has "1" and a Vietnamese one "u1".
func TestHeadingsOfWordInOtherLanguages(t *testing.T) {
	style := func(id, name, more string) string {
		return `<w:style w:type="paragraph" w:styleId="` + id + `"><w:name w:val="` + name + `"/>` + more + `</w:style>`
	}
	outline := func(n string) string { return `<w:pPr><w:outlineLvl w:val="` + n + `"/></w:pPr>` }
	based := func(on string) string { return `<w:basedOn w:val="` + on + `"/>` }
	styles := `<w:styles ` + ns + `>` + style("1", "heading 1", outline("0")) + style("u2", "Heading 2", "") + style("a", "Normal", "") + style("DieuKhoan", "Điều khoản", outline("2")) +
		style("Con", "Con", based("DieuKhoan")) + style("MucLuc", "TOC Heading", based("1")+outline("9")) + style("X", "x", based("Y")) + style("Y", "y", based("X")) + `</w:styles>`
	p := func(style, text string) string {
		return `<w:p><w:pPr><w:pStyle w:val="` + style + `"/></w:pPr><w:r><w:t>` + text + `</w:t></w:r></w:p>`
	}
	file := docx(t, p("1", "Một")+p("u2", "Hai")+p("a", "Chữ")+p("DieuKhoan", "Ba")+p("Con", "Con")+p("MucLuc", "Mục lục")+p("X", "Vòng")+p("Lạ", "Lạ")+p("Heading4", "Bốn"), map[string]string{"word/styles.xml": styles})
	got, err := worker("worker").Plain(t.Context(), DOCX, file)
	if want := "# Một\n## Hai\nChữ\n### Ba\n### Con\nMục lục\nVòng\nLạ\n#### Bốn"; err != nil || got != want {
		t.Errorf("%v\n%s", err, got)
	}
}
