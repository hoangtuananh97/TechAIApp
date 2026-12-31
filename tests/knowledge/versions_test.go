package knowledge_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"golang.org/x/text/unicode/norm"

	"localai/internal/knowledge"
	"localai/internal/parsers"
)

const (
	oldFee = "Phí gửi xe là 100.000 đồng."
	newFee = "Phí gửi xe là 150.000 đồng."
)

func texts(t *testing.T, l *knowledge.Library, set, q string) (out []string) {
	t.Helper()
	for _, h := range must[[]knowledge.Hit](t)(l.Search(t.Context(), set, q, 9)) {
		out = append(out, h.Text)
	}
	slices.Sort(out)
	return out
}

func TestAChangedDocumentTakesThePlaceOfTheOldOne(t *testing.T) {
	l, set, _ := shelf(t)
	limits := knowledge.DefaultLimits
	limits.Sources, limits.SetPieces = 1, 1 // it needs no room of its own
	l.Limits = func() knowledge.Limits { return limits }
	first := must[knowledge.Source](t)(l.Add(t.Context(), set, "gia.txt", "/x/gia.txt", []byte(oldFee)))
	second := must[knowledge.Source](t)(l.Add(t.Context(), set, "gia.txt", "/x/gia.txt", []byte(newFee)))
	if first.Replaced || !second.Replaced || second.ID != first.ID { // an answer that names it can still open it
		t.Errorf("%+v then %+v", first, second)
	}
	if got := texts(t, l, set, "phí gửi xe"); !slices.Equal(got, []string{newFee}) {
		t.Error(got)
	}
	if list := must[[]knowledge.Source](t)(l.Sources(t.Context(), set)); len(list) != 1 || list[0].Size != int64(len(newFee)) || list[0].Pieces != 1 {
		t.Errorf("%+v", list)
	}
	if _, err := l.Add(t.Context(), set, "gia.txt", "/x/gia.txt", []byte(newFee)); !errors.Is(err, knowledge.ErrTwice) {
		t.Error("the same once more gave", err)
	}
}

func TestTheOldDocumentStaysWhenTheNewOneCannotBeRead(t *testing.T) {
	l, set, _ := shelf(t)
	must[knowledge.Source](t)(l.Add(t.Context(), set, "gia.txt", "/x/gia.txt", []byte(oldFee)))
	if s := must[knowledge.Source](t)(l.Add(t.Context(), set, "gia.txt", "/x/gia.txt", []byte(" "))); s.Error != parsers.CodeEmpty || s.Replaced {
		t.Errorf("%+v", s)
	}
	if got := texts(t, l, set, "phí gửi xe"); !slices.Equal(got, []string{oldFee}) {
		t.Error(got)
	}
	// What failed goes with the old one as soon as a good one comes.
	must[knowledge.Source](t)(l.Add(t.Context(), set, "gia.txt", "/x/gia.txt", []byte(newFee)))
	if list := must[[]knowledge.Source](t)(l.Sources(t.Context(), set)); len(list) != 1 || list[0].Error != "" {
		t.Errorf("%+v", list)
	}
}

func TestTheSameNameInAnotherFolderIsOnlyPointedOut(t *testing.T) {
	l, set, _ := shelf(t)
	other := must[knowledge.Set](t)(l.Create(t.Context(), "Khác", "")).ID
	must[knowledge.Source](t)(l.Add(t.Context(), other, "gia.txt", "/z/gia.txt", []byte("Bộ khác.")))
	must[knowledge.Source](t)(l.Add(t.Context(), set, "gia.txt", "/w/gia.txt", []byte(" "))) // could not be read
	first := must[knowledge.Source](t)(l.Add(t.Context(), set, "gia.txt", "/x/gia.txt", []byte(oldFee)))
	second := must[knowledge.Source](t)(l.Add(t.Context(), set, "gia.txt", "/y/gia.txt", []byte(newFee)))
	if len(first.Alike) != 0 || second.Replaced || !slices.Equal(second.Alike, []string{first.ID}) {
		t.Errorf("%+v then %+v", first, second)
	}
	if got := texts(t, l, set, "phí gửi xe"); !slices.Equal(got, []string{oldFee, newFee}) {
		t.Error(got)
	}
}

func TestOlderCopiesFromTheSamePlaceGoWithTheNextOne(t *testing.T) {
	l, set, store := shelf(t)
	must[knowledge.Source](t)(l.Add(t.Context(), set, "gia.txt", "/x/1", []byte(oldFee)))
	must[knowledge.Source](t)(l.Add(t.Context(), set, "gia.txt", "/x/2", []byte(newFee)))
	if _, err := store.DB.Exec(`UPDATE knowledge_source SET path = '/x/gia.txt'`); err != nil { // as earlier versions of the app left them
		t.Fatal(err)
	}
	if s := must[knowledge.Source](t)(l.Add(t.Context(), set, "gia.txt", "/x/gia.txt", []byte(newFee))); !s.Replaced {
		t.Errorf("%+v", s)
	}
	if got := texts(t, l, set, "phí gửi xe"); !slices.Equal(got, []string{newFee}) {
		t.Error(got)
	}
}

func TestAReplacedPieceGetsNoVectorOfTheOldText(t *testing.T) {
	r := newRoom(t, func(r *room) {
		r.add("phep.txt", "Nhân viên được nghỉ phép 12 ngày.")
		r.model.before = func() { r.add("phep.txt", "Thưởng trả vào tháng 1.") } // while the first one is being read
	})
	r.ready(1)
	if last := r.model.read[len(r.model.read)-1]; !strings.Contains(last, "Thưởng") {
		t.Errorf("the new text was never read: %q", r.model.read)
	}
}

// macOS writes the accents of some names as signs of their own, and Windows does not tell large letters from small ones.
func TestTheSameNameIsKnownInAnyWriting(t *testing.T) {
	l, set, _ := shelf(t)
	first := must[knowledge.Source](t)(l.Add(t.Context(), set, norm.NFC.String("Bảng giá.txt"), "/a/x", []byte(oldFee)))
	if s := must[knowledge.Source](t)(l.Add(t.Context(), set, norm.NFD.String("bảng giá.TXT"), "/b/x", []byte(newFee))); !slices.Equal(s.Alike, []string{first.ID}) {
		t.Errorf("%+v", s)
	}
}

func TestAFailedTryGoesWhenTheDocumentIsGoodAgain(t *testing.T) {
	l, set := office(t)
	word := must[[]byte](t)(parsers.NewDOCX(oldFee))
	must[knowledge.Source](t)(l.Add(t.Context(), set, "a.docx", "/x/a.docx", word))
	if s := must[knowledge.Source](t)(l.Add(t.Context(), set, "a.docx", "/x/a.docx", []byte("half a file"))); s.Error == "" {
		t.Fatalf("%+v", s)
	}
	if _, err := l.Add(t.Context(), set, "a.docx", "/x/a.docx", word); !errors.Is(err, knowledge.ErrTwice) {
		t.Error(err)
	}
	if list := must[[]knowledge.Source](t)(l.Sources(t.Context(), set)); len(list) != 1 || list[0].Error != "" {
		t.Errorf("%+v", list)
	}
}
