package knowledge_test

import (
	"strings"
	"testing"

	"localai/internal/knowledge"
)

const branches = "# Chi nhánh Hà Nội\n## Giờ mở cửa\nMở từ 8 giờ.\n# Chi nhánh Đà Nẵng\n## Giờ mở cửa\nMở từ 9 giờ.\n### Ngày lễ\nNghỉ cả ngày.\n## Địa chỉ\nSố 5 đường Bạch Đằng."

func TestAPieceNamesTheHeadingsAboveIt(t *testing.T) {
	l, set, _ := shelf(t)
	must[knowledge.Source](t)(l.Add(t.Context(), set, "a.md", "/x/a.md", []byte(branches)))
	for q, want := range map[string]string{
		"giờ mở cửa Đà Nẵng": "Chi nhánh Đà Nẵng › Giờ mở cửa",
		"giờ mở cửa Hà Nội":  "Chi nhánh Hà Nội › Giờ mở cửa",
		"ngày lễ Đà Nẵng":    "Chi nhánh Đà Nẵng › Giờ mở cửa › Ngày lễ",
		"đường Bạch Đằng":    "Chi nhánh Đà Nẵng › Địa chỉ",
	} {
		if hits := must[[]knowledge.Hit](t)(l.Search(t.Context(), set, q, 5)); len(hits) == 0 || hits[0].Place != want {
			t.Errorf("%s: %+v", q, hits)
		}
	}
}

func TestLongHeadingsAboveAPieceAreShortened(t *testing.T) {
	l, set, _ := shelf(t)
	text := "# " + strings.Repeat("dài ", 60) + "\n## Phạt chậm trả\nMột phần trăm mỗi ngày."
	must[knowledge.Source](t)(l.Add(t.Context(), set, "a.md", "/x/a.md", []byte(text)))
	hits := must[[]knowledge.Hit](t)(l.Search(t.Context(), set, "phần trăm mỗi ngày", 1))
	if len(hits) != 1 || !strings.HasSuffix(hits[0].Place, "… › Phạt chậm trả") || len([]rune(hits[0].Place)) > 100 {
		t.Errorf("%+v", hits)
	}
}

func TestAHeadingWithNothingUnderItIsNoPieceOfItsOwn(t *testing.T) {
	l, set, _ := shelf(t)
	text := "# Chi nhánh Huế\n\n## Giờ mở cửa\n\nMở từ 7 giờ.\n\n# Phụ lục\n"
	if s := must[knowledge.Source](t)(l.Add(t.Context(), set, "a.md", "/x/a.md", []byte(text))); s.Pieces != 2 {
		t.Errorf("%+v", s)
	}
	if hits := must[[]knowledge.Hit](t)(l.Search(t.Context(), set, "Chi nhánh Huế", 5)); len(hits) != 1 || !strings.Contains(hits[0].Text, "7 giờ") {
		t.Errorf("%+v", hits)
	}
	// Nothing goes on under this one, so it is all there is about it.
	if hits := must[[]knowledge.Hit](t)(l.Search(t.Context(), set, "phụ lục", 5)); len(hits) != 1 {
		t.Errorf("%+v", hits)
	}
}

func TestCodeHasNoHeadings(t *testing.T) {
	l, set, _ := shelf(t)
	must[knowledge.Source](t)(l.Add(t.Context(), set, "a.md", "/x/a.md", []byte("# Cài đặt\n## Bước 1\n```\n# ghi chú\nchạy lệnh\n```\n## Bước 2\nXong.")))
	if hits := must[[]knowledge.Hit](t)(l.Search(t.Context(), set, "xong", 5)); len(hits) != 1 || hits[0].Place != "Cài đặt › Bước 2" {
		t.Errorf("%+v", hits)
	}
}
