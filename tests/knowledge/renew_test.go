package knowledge_test

import (
	"database/sql"
	"errors"
	"slices"
	"testing"

	"localai/internal/knowledge"
	"localai/internal/parsers"
	"localai/internal/storage"
)

// earlier makes everything as a version left it that kept only the last heading and knew no text without spaces.
func earlier(t *testing.T, store *storage.Store) {
	t.Helper()
	if _, err := store.DB.Exec(`UPDATE knowledge_source SET stale = 1;
		UPDATE knowledge_piece SET place = 'Giờ mở cửa' WHERE place LIKE '%Giờ mở cửa';
		DELETE FROM knowledge_words WHERE rowid IN (SELECT id FROM knowledge_piece WHERE text LIKE '%有給休暇%');
		INSERT INTO knowledge_words (rowid, words) SELECT id, text FROM knowledge_piece WHERE text LIKE '%有給休暇%'`); err != nil {
		t.Fatal(err)
	}
}

// disk holds the originals by their path. What is not there cannot be opened.
type disk map[string]string

func (d disk) open(path string, _ int64) ([]byte, error) {
	if text, ok := d[path]; ok {
		return []byte(text), nil
	}
	return nil, errors.New("not there")
}

func places(t *testing.T, l *knowledge.Library, set string) (out []string) {
	t.Helper()
	for _, h := range must[[]knowledge.Hit](t)(l.Search(t.Context(), set, "giờ mở cửa", 9)) {
		out = append(out, h.Place)
	}
	slices.Sort(out)
	return out
}

var full = []string{"Chi nhánh Hà Nội › Giờ mở cửa", "Chi nhánh Đà Nẵng › Giờ mở cửa", "Chi nhánh Đà Nẵng › Giờ mở cửa › Ngày lễ"}

func TestDocumentsOfAnEarlierVersionAreReadAgain(t *testing.T) {
	l, set, store := shelf(t)
	made := must[knowledge.Source](t)(l.Add(t.Context(), set, "a.md", "/x/a.md", []byte(branches)))
	must[knowledge.Source](t)(l.Add(t.Context(), set, "phep.txt", "/x/phep.txt", []byte("年に12日の有給休暇を取得できます。")))
	earlier(t, store)
	var told []string
	if err := l.Renew(t.Context(), disk{"/x/a.md": branches}.open, func(set string) { told = append(told, set) }); err != nil {
		t.Fatal(err)
	}
	if got := places(t, l, set); !slices.Equal(got, full) {
		t.Errorf("%q", got)
	}
	if hits := must[[]knowledge.Hit](t)(l.Search(t.Context(), set, "有給休暇", 5)); len(hits) != 1 { // needs no original
		t.Error(hits)
	}
	list := must[[]knowledge.Source](t)(l.Sources(t.Context(), set))
	if len(list) != 2 || list[0].Old || list[1].Old || !slices.ContainsFunc(list, func(s knowledge.Source) bool { return s.ID == made.ID }) || !slices.Contains(told, set) {
		t.Errorf("%+v %q", list, told)
	}
	told = nil
	if err := l.Renew(t.Context(), disk{}.open, func(set string) { told = append(told, set) }); err != nil || told != nil {
		t.Error("nothing was left to do", err, told)
	}
}

func TestWhatCannotBeReadAgainStaysAsItIs(t *testing.T) {
	for what, d := range map[string]disk{"gone": {}, "changed": {"/x/a.md": branches + "\nThêm."}} {
		t.Run(what, func(t *testing.T) {
			l, set, store := shelf(t)
			must[knowledge.Source](t)(l.Add(t.Context(), set, "a.md", "/x/a.md", []byte(branches)))
			earlier(t, store)
			if err := l.Renew(t.Context(), d.open, func(string) {}); err != nil {
				t.Fatal(err)
			}
			if got := places(t, l, set); len(got) != 3 || !slices.Contains(got, "Giờ mở cửa") {
				t.Errorf("%q", got)
			}
			if list := must[[]knowledge.Source](t)(l.Sources(t.Context(), set)); len(list) != 1 || !list[0].Old {
				t.Errorf("%+v", list)
			}
			// A disk that was not plugged in may be there the next time.
			if err := l.Renew(t.Context(), disk{"/x/a.md": branches}.open, func(string) {}); err != nil {
				t.Fatal(err)
			}
			if got := places(t, l, set); !slices.Equal(got, full) {
				t.Errorf("%q", got)
			}
		})
	}
}

func TestAddingAnOldDocumentAgainRenewsIt(t *testing.T) {
	l, set, store := shelf(t)
	first := must[knowledge.Source](t)(l.Add(t.Context(), set, "a.md", "/x/a.md", []byte(branches)))
	earlier(t, store)
	if err := l.Renew(t.Context(), disk{}.open, func(string) {}); err != nil {
		t.Fatal(err)
	}
	limits := knowledge.DefaultLimits
	limits.File = 1
	l.Limits = func() knowledge.Limits { return limits }
	if _, err := l.Add(t.Context(), set, "a.md", "/y/a.md", []byte(branches)); !errors.Is(err, knowledge.ErrTwice) {
		t.Error("what is there must stay when it cannot be read now:", err)
	}
	limits = knowledge.DefaultLimits
	if s := must[knowledge.Source](t)(l.Add(t.Context(), set, "a.md", "/y/a.md", []byte(branches))); !s.Replaced || s.ID != first.ID {
		t.Errorf("%+v", s)
	}
	if got := places(t, l, set); !slices.Equal(got, full) {
		t.Errorf("%q", got)
	}
}

func TestDocumentsWithoutHeadingsAreNotOpenedAgain(t *testing.T) {
	l, set, store := shelf(t)
	must[knowledge.Source](t)(l.Add(t.Context(), set, "a.pdf", "/x/a.pdf", []byte("[Trang 1/1]\nGiờ mở cửa là 8 giờ.")))
	must[knowledge.Source](t)(l.Add(t.Context(), set, "b.md", "/x/b.md", []byte("# Giờ mở cửa\nMở từ 8 giờ.")))
	if s := must[knowledge.Source](t)(l.Add(t.Context(), set, "c.txt", "/x/c.txt", []byte(" "))); s.Error != parsers.CodeEmpty {
		t.Error(s)
	}
	earlier(t, store)
	open := func(path string, _ int64) ([]byte, error) { t.Error("opened", path); return nil, errors.New("no") }
	if err := l.Renew(t.Context(), open, func(string) {}); err != nil {
		t.Fatal(err)
	}
	for _, s := range must[[]knowledge.Source](t)(l.Sources(t.Context(), set)) {
		if s.Old {
			t.Errorf("%+v", s)
		}
	}
}

// Of a long CSV file only the first rows were read, and later pieces of a table did not name its columns.
func TestTablesOfAnEarlierVersionAreReadAgain(t *testing.T) {
	csv, _ := goods(400)
	l, set, store := shelf(t)
	must[knowledge.Source](t)(l.Add(t.Context(), set, "gia.csv", "/x/gia.csv", []byte(csv)))
	must[sql.Result](t)(store.DB.Exec(`DELETE FROM knowledge_piece WHERE seq > 1`))
	must[sql.Result](t)(store.DB.Exec(`UPDATE knowledge_source SET stale = 1`))
	if err := l.Renew(t.Context(), disk{"/x/gia.csv": csv}.open, func(string) {}); err != nil {
		t.Fatal(err)
	}
	if hits := must[[]knowledge.Hit](t)(l.Search(t.Context(), set, "SP00399", 1)); len(hits) != 1 {
		t.Error(hits)
	}
}

func TestWordsOfAnEarlierVersionAreKeptAnew(t *testing.T) {
	l, set, store := shelf(t)
	must[knowledge.Source](t)(l.Add(t.Context(), set, "a.txt", "/x/a.txt", []byte("Receipts over 1.250.000 need approval.")))
	if _, err := store.DB.Exec(`UPDATE knowledge_source SET stale = 1; DELETE FROM knowledge_words; INSERT INTO knowledge_words (rowid, words) SELECT id, text FROM knowledge_piece`); err != nil {
		t.Fatal(err)
	}
	if err := l.Renew(t.Context(), disk{}.open, func(string) {}); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"receipt", "1250000"} {
		if hits := must[[]knowledge.Hit](t)(l.Search(t.Context(), set, q, 5)); len(hits) != 1 {
			t.Errorf("%s: %+v", q, hits)
		}
	}
}
