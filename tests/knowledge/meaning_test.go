package knowledge_test

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"localai/internal/knowledge"
	"localai/internal/llm"
	"localai/internal/llm/llmtest"
	"localai/internal/storage"
	"localai/internal/vectors"
)

// meaning is a model that knows a few themes. It answers with how much of each a text has.
type meaning struct {
	mu     sync.Mutex
	id     string
	window int // letters
	fail   error
	before func()
	read   []string
}

var themes = [][]string{{"nghỉ phép", "vắng mặt", "nghỉ"}, {"giao hàng", "vận chuyển", "giao"}, {"lương", "thưởng", "thu nhập"}}

func (m *meaning) set(change func(*meaning)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	change(m)
}

func (m *meaning) name(context.Context) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.id
}

func (m *meaning) Embed(_ context.Context, texts []string) ([][]float32, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.before != nil {
		m.before()
		m.before = nil
	}
	if m.fail != nil {
		return nil, m.fail
	}
	var out [][]float32
	for _, text := range texts {
		if m.window > 0 && len([]rune(text)) > m.window {
			return nil, llm.ErrTooLong
		}
		v := []float32{0.1, 0.1, 0.1}
		for i, theme := range themes {
			for _, word := range theme {
				v[i] += float32(strings.Count(strings.ToLower(text), word))
			}
		}
		out = append(out, v)
	}
	m.read = append(m.read, texts...)
	return out, nil
}

type embedder struct {
	*llmtest.Model
	*meaning
	id string
}

func (e embedder) ID() string { return e.id }

func (m *meaning) Use(ctx context.Context, role llm.Role) (llm.Model, func(), error) {
	if role != llm.Embed {
		return nil, nil, llm.ErrNoModel
	}
	return embedder{&llmtest.Model{}, m, m.name(ctx)}, func() {}, nil
}

// compare is an index that keeps nothing.
type compare struct{ err error }

func (c *compare) Find(ctx context.Context, _ string, ids []int64, load vectors.Load, v []float32, most int) ([]int64, error) {
	if c.err != nil {
		return nil, c.err
	}
	raw, err := load(ctx, ids)
	if err != nil || len(raw) != 4*len(v)*len(ids) {
		return nil, errors.Join(err, fmt.Errorf("%d bytes for %d", len(raw), len(ids)))
	}
	near := map[int64]float64{}
	for i, id := range ids {
		var dot, all float64
		for j := range v {
			x := float64(math.Float32frombits(binary.LittleEndian.Uint32(raw[4*(i*len(v)+j):])))
			dot, all = dot+x*float64(v[j]), all+x*x
		}
		near[id] = dot / math.Sqrt(all)
	}
	ids = slices.Clone(ids)
	slices.SortStableFunc(ids, func(a, b int64) int { return cmp.Compare(near[b], near[a]) })
	return ids[:min(most, len(ids))], nil
}

type room struct {
	*knowledge.Library
	*knowledge.Preparer
	t      *testing.T
	db     *sql.DB
	model  *meaning
	index  *compare
	limits knowledge.Limits
	failed chan error
	set    string
}

func newRoom(t *testing.T, begin func(*room)) *room {
	t.Helper()
	store := must[*storage.Store](t)(storage.Open(t.Context(), t.TempDir()))
	r := &room{Library: knowledge.New(store.DB, plain{}), t: t, db: store.DB, model: &meaning{id: "small"}, index: &compare{}, limits: knowledge.DefaultLimits, failed: make(chan error, 9)}
	r.Limits = func() knowledge.Limits { return r.limits }
	r.set = must[knowledge.Set](t)(r.Create(t.Context(), "Nội quy", "")).ID
	begin(r)
	r.Preparer = knowledge.NewPreparer(knowledge.Finder{
		Library: r.Library, Models: r.model, Model: r.model.name, Index: r.index,
		Prefix: func(string) (string, string) { return "hỏi: ", "đoạn: " },
		Turn:   func(context.Context) (func(), error) { return func() {}, nil }, Worked: func(time.Duration) {}, Tell: func() {},
		Fail: func(_ string, err error) { r.failed <- err },
	})
	r.Library.Near = r.Preparer.Near
	t.Cleanup(func() { r.Close(); _ = store.Close() })
	return r
}

func (r *room) add(name, text string) knowledge.Source {
	r.t.Helper()
	return must[knowledge.Source](r.t)(r.Add(r.t.Context(), r.set, name, "/x/"+name, []byte(text)))
}

// ready waits until so many pieces have a vector and nothing is left to do.
func (r *room) ready(want int) {
	r.t.Helper()
	r.Wake()
	for i := 0; ; i++ {
		sets, all, err := r.Prepared(r.t.Context(), r.model.name(nil))
		if err != nil {
			r.t.Fatal(err)
		}
		if working, _ := r.State(); all == want && !working {
			return
		}
		if i > 2000 {
			r.t.Fatalf("%d of %d are ready: %+v", all, want, sets)
		}
		time.Sleep(time.Millisecond)
	}
}

// given returns the names of the documents the model that answers gets to see.
func (r *room) given(question string) (names []string) {
	r.t.Helper()
	m := &llmtest.Model{Size: 8192, Reply: func(q llm.Request) (string, error) {
		for line := range strings.Lines(q.Messages[1].Content) {
			if strings.HasPrefix(line, "[") {
				_, name, _ := strings.Cut(strings.TrimSpace(line), "] ")
				names = append(names, strings.TrimSuffix(name, ","))
			}
		}
		return "KHONG_THAY", nil
	}}
	if _, err := r.Ask(r.t.Context(), one{m}, r.set, question); err != nil {
		r.t.Error(err)
	}
	return names
}

type one struct{ llm.Model }

func (o one) Use(context.Context, llm.Role) (llm.Model, func(), error) {
	return o.Model, func() {}, nil
}

func documents(r *room) {
	r.add("phep.txt", "Nhân viên được nghỉ phép 12 ngày.")
	r.add("kho.txt", "Đơn DH-0042 vận chuyển trong ngày.")
	r.add("luong.txt", "Thưởng trả vào tháng 1.")
}

func TestOtherWordsForTheSameThingAreFound(t *testing.T) {
	r := newRoom(t, documents)
	r.ready(3)
	if got := r.given("Vắng mặt?"); len(got) != 3 || !strings.HasPrefix(got[0], "phep.txt") {
		t.Error("by its meaning:", got)
	}
	if got := r.given("DH-0042"); len(got) == 0 || !strings.HasPrefix(got[0], "kho.txt") {
		t.Error("by its words:", got)
	}
	if !slices.Contains(r.model.read, "hỏi: Vắng mặt?") || !slices.Contains(r.model.read, "đoạn: luong\nThưởng trả vào tháng 1.") {
		t.Errorf("%q", r.model.read)
	}
	if hits := must[[]knowledge.Hit](t)(r.Search(t.Context(), r.set, "vắng mặt", 9)); len(hits) != 0 {
		t.Error("looking for words found", hits)
	}
}

func TestAPieceIsReadWithItsDocumentAndHeading(t *testing.T) {
	r := newRoom(t, func(r *room) {
		r.add("noi-quy.docx", "# Nghỉ thai sản\n"+strings.Repeat("Hồ sơ nộp cho phòng nhân sự, có xác nhận của trưởng nhóm.\n", 30))
		r.add("kho.txt", "Hồ sơ vận chuyển nộp cho phòng kho.")
	})
	pieces := must[[]knowledge.Source](t)(r.Sources(t.Context(), r.set))
	r.ready(pieces[0].Pieces + pieces[1].Pieces)
	r.model.mu.Lock()
	defer r.model.mu.Unlock()
	for _, text := range r.model.read {
		if strings.Contains(text, "trưởng nhóm") && !strings.HasPrefix(text, "đoạn: noi-quy\nNghỉ thai sản\n") {
			t.Errorf("%.80q", text)
		}
	}
	if len(r.model.read) < 4 {
		t.Error(len(r.model.read))
	}
}

func TestSeveralSetsAreSearchedTogether(t *testing.T) {
	r := newRoom(t, documents)
	second, third := must[knowledge.Set](t)(r.Create(t.Context(), "Kho", "")).ID, must[knowledge.Set](t)(r.Create(t.Context(), "Riêng", "")).ID
	for name, text := range map[string]string{"nghi.txt": "Nghỉ phép, vắng mặt, nghỉ bù.", "xe.txt": "Vận chuyển DH-0077."} {
		must[knowledge.Source](t)(r.Add(t.Context(), second, name, "/x/"+name, []byte(text)))
	}
	must[knowledge.Source](t)(r.Add(t.Context(), third, "mat.txt", "/x/mat.txt", []byte("Nghỉ phép vắng mặt của ban giám đốc.")))
	r.ready(6)
	names := func(question string, sets ...string) (names []string) {
		for _, h := range must[[]knowledge.Hit](t)(r.Find(t.Context(), sets, question)) {
			names = append(names, h.Name)
		}
		return names
	}
	if got := names("Vắng mặt?", r.set, second); len(got) != 5 || got[0] != "nghi.txt" || got[1] != "phep.txt" {
		t.Error("by meaning, over both:", got)
	}
	for _, sets := range [][]string{{r.set, second}, {r.set}, {}, {"gone"}} {
		if got := names("Nghỉ phép vắng mặt của ban giám đốc", sets...); slices.Contains(got, "mat.txt") || len(sets) == 0 && got != nil {
			t.Error(sets, "found what was not asked for:", got)
		}
	}
	r.index.err = errors.New("no index")
	if got := names("DH-0077", r.set, second); len(got) != 2 || got[0] != "xe.txt" { // the other one has only DH
		t.Error("by words, over both:", got)
	}
}

func TestWordsDoWhenTheRestFails(t *testing.T) {
	r := newRoom(t, documents)
	r.ready(3)
	r.index.err = errors.New("no index")
	if got := r.given("thưởng tháng mấy?"); len(got) != 1 || !strings.HasPrefix(got[0], "luong.txt") {
		t.Error(got)
	}
	if err := <-r.failed; !errors.Is(err, r.index.err) {
		t.Error(err)
	}
	r.model.set(func(m *meaning) { m.fail = llm.ErrNoMemory })
	r.add("moi.txt", "Giao hàng buổi sáng.")
	r.Wake()
	if err := <-r.failed; !errors.Is(err, llm.ErrNoMemory) {
		t.Error(err)
	}
	r.model.set(func(m *meaning) { m.fail = nil })
	r.ready(4)
	if _, failed := r.State(); failed {
		t.Error("it is still said to have failed")
	}
	r.model.set(func(m *meaning) { m.id = "" }) // switched off, or the model was removed
	r.index.err = nil
	if got := r.given("Vắng mặt?"); len(got) != 0 {
		t.Error(got)
	}
}

func TestAnotherModelReadsEverythingAgain(t *testing.T) {
	r := newRoom(t, documents)
	r.ready(3)
	r.model.set(func(m *meaning) { m.id = "large" })
	r.ready(3)
	var models string
	if err := r.db.QueryRow(`SELECT group_concat(DISTINCT model) FROM knowledge_vector`).Scan(&models); err != nil || models != "large" {
		t.Error(models, err)
	}
}

func TestOnlySoManyPiecesGetVectors(t *testing.T) {
	r := newRoom(t, func(r *room) { r.limits.Vectors = 2; documents(r) })
	r.ready(2)
	sets, _, err := r.Prepared(t.Context(), "small")
	if err != nil || len(sets) != 1 || sets[0] != (knowledge.Prepared{Set: r.set, Pieces: 3, Ready: 2}) {
		t.Error(sets, err)
	}
	if got := r.given("Thưởng trả tháng mấy?"); len(got) == 0 || !strings.HasPrefix(got[0], "luong.txt") {
		t.Error("the rest is still found by its words:", got)
	}
	if err := r.Drop(t.Context(), must[[]knowledge.Source](t)(r.Sources(t.Context(), r.set))[2].ID); err != nil {
		t.Fatal(err)
	}
	r.ready(2) // the room of the document that left is used
}

func TestAPieceThatIsTooLongIsCut(t *testing.T) {
	r := newRoom(t, func(r *room) {
		r.model.window = 80
		r.add("dai.txt", "Nghỉ phép. "+strings.Repeat("Chữ rất dài ở phía sau. ", 20))
		r.add("ngan.txt", "Vận chuyển.")
	})
	r.ready(2)
	if got := r.given("Vắng mặt?"); len(got) != 2 || !strings.HasPrefix(got[0], "dai.txt") {
		t.Error(got)
	}
	r.model.set(func(m *meaning) { m.window, m.id = 3, "tiny" })
	r.ready(2) // it can read nothing at all, and must not try for ever
	if got := r.given("Vắng mặt?"); len(got) != 0 {
		t.Error(got)
	}
}

func TestADocumentThatLeavesInTheMeantimeGetsNoVector(t *testing.T) {
	r := newRoom(t, func(r *room) {
		old := r.add("cu.txt", "Nghỉ phép 12 ngày.")
		r.model.before = func() { // its number is given to a piece of another document while the model reads
			if err := r.Drop(context.Background(), old.ID); err != nil {
				t.Error(err)
			}
			r.add("moi.txt", "Vận chuyển trong ngày.")
		}
	})
	r.ready(1)
	r.model.mu.Lock()
	defer r.model.mu.Unlock()
	if last := r.model.read[len(r.model.read)-1]; last != "đoạn: moi\nVận chuyển trong ngày." {
		t.Error("the new document has the vector of the old one:", r.model.read)
	}
}
