package knowledge_test

import (
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"localai/internal/knowledge"
	"localai/internal/parsers"
)

// contract is a long text with a heading for every twelve sentences, each of which stands in no other contract.
func contract(bytes, number int) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "# Hợp đồng %d\n", number)
	for i := 0; b.Len() < bytes; i++ {
		if i%12 == 0 {
			fmt.Fprintf(&b, "\n## Điều %d\n\n", i/12)
		}
		fmt.Fprintf(&b, "Mục HD%dM%d: bên thuê thanh toán %d.%03d.000 đồng trước ngày %d hằng tháng, trừ khi hai bên có thoả thuận khác. ", number, i, i%90+1, i%1000, i%28+1)
		if i%4 == 3 {
			b.WriteString("\n")
		}
	}
	return []byte(b.String())
}

func TestTheBeginningMiddleAndEndOfALargeDocumentAreFound(t *testing.T) {
	text := contract(1_000_000, 1)
	last := strings.Count(string(text), "Mục HD") - 1
	word := must[[]byte](t)(parsers.NewDOCX(string(text)))
	for name, file := range map[string][]byte{"a.md": text, "a.docx": word} {
		l, set := office(t)
		if s := must[knowledge.Source](t)(l.Add(t.Context(), set, name, "/x/"+name, file)); s.Error != "" || s.Pieces < 1000 {
			t.Fatalf("%+v", s)
		}
		for _, i := range []int{0, last / 2, last} {
			hits := must[[]knowledge.Hit](t)(l.Search(t.Context(), set, fmt.Sprintf("HD1M%d", i), 3))
			if len(hits) == 0 || !strings.Contains(hits[0].Text, fmt.Sprintf("HD1M%d:", i)) || hits[0].Place != fmt.Sprintf("Hợp đồng 1 › Điều %d", i/12) {
				t.Errorf("%s, %d: %+v", name, i, hits)
			}
		}
	}
}

// A document that is too large is refused with a reason, never read in part.
func TestWhatIsTooLargeSaysSo(t *testing.T) {
	csv, _ := goods(100_000)
	for name, c := range map[string]struct {
		file []byte
		want string
	}{
		"dai.txt": {contract(5_000_000, 1), parsers.CodeBlocks}, "nang.txt": {contract(21<<20, 1), parsers.CodeTooBig}, "dai.csv": {[]byte(csv), parsers.CodeBlocks},
	} {
		l, set := office(t)
		if s := must[knowledge.Source](t)(l.Add(t.Context(), set, name, "/x/"+name, c.file)); s.Error != c.want || s.Pieces != 0 {
			t.Errorf("%s: %+v", name, s)
		}
	}
}

func TestManyLargeDocumentsFillASetAndItStaysQuick(t *testing.T) {
	l, set, _ := shelf(t)
	full := 0
	for i := range 25 {
		name := fmt.Sprintf("hd-%d.md", i)
		switch s := must[knowledge.Source](t)(l.Add(t.Context(), set, name, "/x/"+name, contract(400_000, i))); s.Error {
		case "":
		case knowledge.CodeSetFull:
			full++
		default:
			t.Fatalf("%+v", s)
		}
	}
	pieces, good := 0, 0
	for _, s := range must[[]knowledge.Source](t)(l.Sources(t.Context(), set)) {
		pieces += s.Pieces
		if s.Error == "" {
			good++
		}
	}
	if full == 0 || good+full != 25 || pieces > knowledge.DefaultLimits.SetPieces {
		t.Errorf("%d are in, %d were too much, %d pieces", good, full, pieces)
	}
	// A small one still fits, and a new version of a large one takes the room of the old one.
	if s := must[knowledge.Source](t)(l.Add(t.Context(), set, "hd-0.md", "/x/hd-0.md", contract(300_000, 900))); s.Error != "" || !s.Replaced {
		t.Errorf("%+v", s)
	}
	for q, want := range map[string]string{"HD900M1000": "hd-0.md", "HD0M1500": "", "HD7M1500": "hd-7.md"} {
		hits := must[[]knowledge.Hit](t)(l.Search(t.Context(), set, q, 1))
		if want == "" && len(hits) > 0 || want != "" && (len(hits) == 0 || hits[0].Name != want) {
			t.Errorf("%s: %+v", q, hits)
		}
	}
	at := time.Now()
	must[[]knowledge.Hit](t)(l.Search(t.Context(), set, "bên thuê thanh toán tiền thuê trước ngày nào hằng tháng", 8))
	if took := time.Since(at); took > 10*time.Second { // it is about 50 ms; slow computers of others get room
		t.Error("a full set took", took)
	}
}

// Exports of other programs often have no line breaks at all.
func TestALongTextWithoutLinesIsCutQuickly(t *testing.T) {
	l, set, _ := shelf(t)
	limits := knowledge.DefaultLimits
	limits.Pieces = 20_000
	limits.SetPieces = 20_000
	l.Limits = func() knowledge.Limits { return limits }
	at := time.Now()
	s := must[knowledge.Source](t)(l.Add(t.Context(), set, "a.txt", "/x/a.txt", []byte(strings.Repeat("một hai ba ", 700_000))))
	if took := time.Since(at); s.Error != "" || took > 20*time.Second { // it is under one
		t.Errorf("%+v took %v", s, took)
	}
}

// The end of one piece begins the next one, also where sentences have no spaces between them.
func TestJapaneseIsCutBetweenSentences(t *testing.T) {
	l, set, _ := shelf(t)
	var text strings.Builder
	for i := range 80 {
		fmt.Fprintf(&text, "第%d条の契約は毎年四月に更新され、変更がある場合は書面で通知します。", i)
	}
	if s := must[knowledge.Source](t)(l.Add(t.Context(), set, "a.txt", "/x/a.txt", []byte(text.String()))); s.Pieces < 3 {
		t.Fatalf("%+v", s)
	}
	hits := must[[]knowledge.Hit](t)(l.Search(t.Context(), set, "契約", 20))
	slices.SortFunc(hits, func(a, b knowledge.Hit) int { return int(a.Piece - b.Piece) })
	before := ""
	for _, h := range hits {
		if !strings.HasPrefix(h.Text, "第") || !strings.HasSuffix(h.Text, "。") {
			t.Errorf("cut inside a sentence: %s", h.Text)
		}
		if first, _, _ := strings.Cut(h.Text, "。"); before != "" && !strings.Contains(before, first) {
			t.Errorf("does not begin with the end of the one before: %s", first)
		}
		before = h.Text
	}
}

// After an update the person can search at once, while the documents are still read again.
func TestSearchingGoesOnWhileManyLargeDocumentsAreRenewed(t *testing.T) {
	l, set, store := shelf(t)
	d := disk{}
	for i := range 12 {
		path := fmt.Sprintf("/x/hd-%d.md", i)
		d[path] = string(contract(400_000, i))
		must[knowledge.Source](t)(l.Add(t.Context(), set, path[3:], path, []byte(d[path])))
	}
	must[sql.Result](t)(store.DB.Exec(`UPDATE knowledge_source SET stale = 1; UPDATE knowledge_piece SET place = 'cũ'`))
	renewed := make(chan error, 1)
	told := 0
	go func() { renewed <- l.Renew(t.Context(), d.open, func(string) { told++ }) }()
	slowest, searches := time.Duration(0), 0
	for going := true; going; searches++ {
		at := time.Now()
		if hits := must[[]knowledge.Hit](t)(l.Search(t.Context(), set, "HD5M100", 1)); len(hits) != 1 {
			t.Error("a document was gone in between")
		}
		slowest = max(slowest, time.Since(at))
		select {
		case err := <-renewed:
			if err != nil {
				t.Fatal(err)
			}
			going = false
		default:
		}
	}
	t.Logf("%d searches meanwhile, the slowest took %v", searches, slowest)
	if hits := must[[]knowledge.Hit](t)(l.Search(t.Context(), set, "HD5M100", 1)); told != 12 || hits[0].Place != "Hợp đồng 5 › Điều 8" || slowest > 10*time.Second {
		t.Errorf("%d are new, slowest search %v: %+v", told, slowest, hits)
	}
}
