package knowledge_test

import (
	"fmt"
	"strings"
	"testing"

	"localai/internal/knowledge"
	"localai/internal/parsers"
	"localai/internal/storage"
)

func TestSetsStayAtASizeThatCanBeSearched(t *testing.T) {
	ctx := t.Context()
	store := must[*storage.Store](t)(storage.Open(ctx, t.TempDir()))
	defer store.Close()
	l := knowledge.New(store.DB, plain{})
	limits := knowledge.Limits{File: 9000, Sources: 3, Pieces: 4, SetPieces: 5}
	l.Limits = func() knowledge.Limits { return limits }
	set := must[knowledge.Set](t)(l.Create(ctx, "Kho", ""))
	long := func(pieces int) []byte { // every heading begins a piece
		var b strings.Builder
		for i := range pieces {
			fmt.Fprintf(&b, "# Mục %d của %d\nGiao trước 17 giờ.\n", i, pieces)
		}
		return []byte(b.String())
	}
	add := func(name string, body []byte) knowledge.Source {
		t.Helper()
		return must[knowledge.Source](t)(l.Add(ctx, set.ID, name, "/x/"+name, body))
	}
	if s := add("vua.txt", long(3)); s.Error != "" || s.Pieces != 3 {
		t.Fatalf("%+v", s)
	}
	if s := add("to.txt", []byte(strings.Repeat("a", 9001))); s.Error != parsers.CodeTooBig {
		t.Errorf("a file that is too big: %+v", s)
	}
	if s := add("dai.txt", long(5)); s.Error != parsers.CodeBlocks {
		t.Errorf("a document that is too long: %+v", s)
	}
	limits.Sources = 9
	if s := add("them.txt", long(4)); s.Error != knowledge.CodeSetFull || s.Pieces != 0 {
		t.Errorf("no room for its pieces: %+v", s)
	}
	limits.SetPieces = 7 // the same document is tried again and fits now
	if s := add("them.txt", long(4)); s.Error != "" {
		t.Errorf("%+v", s)
	}
	limits.Sources = 2
	if _, err := l.Add(ctx, set.ID, "nua.txt", "/x/nua.txt", long(1)); err != knowledge.ErrFull {
		t.Error("one document too many gave", err)
	}
	if got := must[[]knowledge.Source](t)(l.Sources(ctx, set.ID)); len(got) != 4 {
		t.Errorf("what was there has to stay: %+v", got)
	}
}
