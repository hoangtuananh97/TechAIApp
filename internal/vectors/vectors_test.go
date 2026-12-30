package vectors

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"localai/internal/storage"
)

// The test binary also plays the process with the library. A file beside the library says how it behaves.
func TestMain(m *testing.M) {
	switch {
	case len(os.Args) == 2 && os.Args[1] == "real":
		if RunChild(os.Stdin, os.Stdout) != nil {
			os.Exit(1)
		}
		return
	case len(os.Args) == 2 && os.Args[1] == "fake":
		time.AfterFunc(30*time.Second, func() { os.Exit(9) })
		if serve(os.Stdin, os.Stdout, openPlain) != nil {
			os.Exit(1)
		}
		return
	}
	os.Exit(m.Run())
}

// plain compares with everything it has.
type plain struct {
	log    string
	spaces map[string]map[int64][]float32
}

func openPlain(library, dir string) (shelf, error) {
	p := &plain{log: filepath.Join(filepath.Dir(library), "log"), spaces: map[string]map[int64][]float32{}}
	left, err := os.ReadDir(dir)
	if err != nil || len(left) > 0 {
		return nil, errors.New("the folder is not a new one")
	}
	p.say("open")
	return p, os.WriteFile(filepath.Join(dir, "x"), nil, 0o600)
}

func (p *plain) say(format string, args ...any) {
	f, _ := os.OpenFile(p.log, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	fmt.Fprintf(f, format+"\n", args...)
	_ = f.Close()
	if mode, _ := os.ReadFile(p.log + ".crash"); len(mode) > 0 && strings.HasPrefix(fmt.Sprintf(format, args...), string(mode)) {
		_ = os.Remove(p.log + ".crash")
		os.Exit(3)
	}
}

func (p *plain) put(space string, ids []int64, vectors [][]float32) error {
	p.say("put %d", len(ids))
	if p.spaces[space] == nil {
		p.spaces[space] = map[int64][]float32{}
	}
	for i, id := range ids {
		p.spaces[space][id] = vectors[i]
	}
	return nil
}

func (p *plain) drop(space string, ids []int64) error {
	p.say("drop %d", len(ids))
	for _, id := range ids {
		delete(p.spaces[space], id)
	}
	return nil
}

func (p *plain) forget(space string) error {
	p.say("forget")
	delete(p.spaces, space)
	return nil
}

func (p *plain) find(space string, v []float32, most int) ([]int64, error) {
	p.say("find")
	return nearest(p.spaces[space], v, most), nil
}

func nearest(all map[int64][]float32, v []float32, most int) []int64 {
	type hit struct {
		id   int64
		near float32
	}
	var hits []hit
	for id, w := range all {
		var sum float32
		for i := range w {
			sum += w[i] * v[i]
		}
		hits = append(hits, hit{id, sum})
	}
	slices.SortFunc(hits, func(a, b hit) int { return cmp.Or(cmp.Compare(b.near, a.near), cmp.Compare(a.id, b.id)) })
	var out []int64
	for _, h := range hits[:min(most, len(hits))] {
		out = append(out, h.id)
	}
	return out
}

type bench struct {
	*Index
	t   *testing.T
	log string
	all map[int64][]float32
}

func newBench(t *testing.T, most int) *bench {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	library := t.TempDir()
	if err := os.WriteFile(libraryFile(library), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	b := &bench{t: t, log: filepath.Join(library, "log"), all: map[int64][]float32{}}
	b.Index = New(Options{Library: library, Dir: storage.VectorCache(filepath.Join(t.TempDir(), "vectors")), Program: Program{self, []string{"fake"}}, Most: func() int { return most }, Idle: func() time.Duration { return time.Hour }})
	t.Cleanup(b.Close)
	return b
}

// load knows a vector for every id: it points a little further round with each.
func (b *bench) load(_ context.Context, ids []int64) (out []byte, _ error) {
	for _, id := range ids {
		out = append(out, Pack(at(id))...)
	}
	return out, nil
}

func at(id int64) []float32 {
	a := float64(id) / 1000
	return []float32{float32(math.Cos(a)), float32(math.Sin(a))}
}

func (b *bench) ask(space string, ids []int64, near int64, want ...int64) {
	b.t.Helper()
	got, err := b.Find(b.t.Context(), space, ids, b.load, at(near), len(want))
	if err != nil || !slices.Equal(got, want) {
		b.t.Errorf("near %d: %v %v, want %v", near, got, err, want)
	}
}

// did returns what the process did since the last time.
func (b *bench) did() string {
	raw, _ := os.ReadFile(b.log)
	_ = os.Remove(b.log)
	return strings.ReplaceAll(strings.TrimSpace(string(raw)), "\n", ", ")
}

func ids(from, to int64) (out []int64) {
	for ; from < to; from++ {
		out = append(out, from)
	}
	return out
}

func TestTheIndexFollowsWhatTheCallerHas(t *testing.T) {
	b := newBench(t, 10_000)
	for _, step := range []struct {
		ids  []int64
		near int64
		want int64
		did  string
	}{
		{ids(0, 700), 300, 300, "open, put 500, put 200, find"},
		{ids(0, 700), 650, 650, "find"},
		{ids(0, 710), 705, 705, "put 10, find"},
		{ids(20, 710), 0, 20, "drop 20, find"},              // a document was taken out
		{ids(600, 1000), 600, 600, "forget, put 400, find"}, // most is gone
	} {
		b.ask("a", step.ids, step.near, step.want)
		if did := b.did(); did != step.did {
			t.Errorf("did %q, want %q", did, step.did)
		}
	}
	if got, err := b.Find(t.Context(), "a", nil, b.load, at(1), 3); got != nil || err != nil {
		t.Error("nothing to look through gave", got, err)
	}
}

func TestSpacesLeaveWhenThereIsNoRoom(t *testing.T) {
	b := newBench(t, 100)
	b.ask("a", ids(0, 40), 3, 3)
	b.ask("b", ids(100, 140), 103, 103)
	b.ask("a", ids(0, 40), 3, 3)
	b.did()
	b.ask("c", ids(200, 250), 203, 203) // b was not asked for the longest
	if did := b.did(); did != "forget, put 50, find" {
		t.Error(did)
	}
	b.ask("a", ids(0, 40), 5, 5)
	if did := b.did(); did != "find" {
		t.Error(did)
	}
	b.ask("d", ids(300, 500), 303, 303) // more than there is room for: it stays alone
	if did := b.did(); did != "forget, forget, put 200, find" {
		t.Error(did)
	}
}

func TestACrashIsRepairedOnce(t *testing.T) {
	b := newBench(t, 1000)
	b.ask("a", ids(0, 30), 3, 3)
	for _, at := range []string{"find", "put"} {
		b.did()
		if err := os.WriteFile(b.log+".crash", []byte(at), 0o600); err != nil {
			t.Fatal(err)
		}
		b.ask("a", ids(0, 40), 35, 35)
		if did := b.did(); !strings.HasSuffix(did, "open, put 40, find") {
			t.Error("after a crash at", at, "it did", did)
		}
		b.stop()
	}
	b.o.Program.Args = []string{"-test.run=^$"} // it ends at once, each time
	if _, err := b.Find(t.Context(), "a", ids(0, 3), b.load, at(1), 1); !errors.Is(err, ErrLost) {
		t.Error(err)
	}
}

func TestWhatIsWrongIsSaid(t *testing.T) {
	b := newBench(t, 1000)
	gone := errors.New("gone")
	if _, err := b.Find(t.Context(), "a", ids(0, 3), func(context.Context, []int64) ([]byte, error) { return nil, gone }, at(1), 1); !errors.Is(err, gone) {
		t.Error(err)
	}
	if _, err := b.Find(t.Context(), "a", ids(0, 3), func(context.Context, []int64) ([]byte, error) { return make([]byte, 7), nil }, at(1), 1); err == nil {
		t.Error("vectors of another size were taken")
	}
	b.ask("a", ids(0, 3), 1, 1)
	b.Close()
	if _, err := b.Find(t.Context(), "a", ids(0, 3), b.load, at(1), 1); !errors.Is(err, ErrMissing) {
		t.Error("after closing:", err)
	}
	if left, _ := os.ReadDir(string(b.o.Dir)); len(left) > 0 {
		t.Error("left behind:", left)
	}
	none := New(Options{Library: t.TempDir(), Dir: storage.VectorCache(t.TempDir()), Most: b.o.Most, Idle: b.o.Idle})
	defer none.Close()
	if _, err := none.Find(t.Context(), "a", ids(0, 3), b.load, at(1), 1); !errors.Is(err, ErrMissing) {
		t.Error(err)
	}
}

func TestItRestsWhenNobodyAsks(t *testing.T) {
	b := newBench(t, 1000)
	b.o.Idle = func() time.Duration { return time.Millisecond }
	b.ask("a", ids(0, 3), 1, 1)
	for i := 0; ; i++ {
		b.mu.Lock()
		running := b.running
		b.mu.Unlock()
		if running == nil {
			break
		}
		if i > 1000 {
			t.Fatal("still there")
		}
		time.Sleep(5 * time.Millisecond)
	}
	b.ask("a", ids(0, 3), 2, 2)
}

// With the real library: LOCALAI_VECTORS is the folder that holds it.
func TestChroma(t *testing.T) {
	library := os.Getenv("LOCALAI_VECTORS")
	if library == "" {
		t.Skip("LOCALAI_VECTORS is not set")
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	const size = 384
	rng := rand.New(rand.NewPCG(1, 2))
	near := func(to []float32) []float32 {
		v, sum := make([]float32, size), 0.0
		for i := range v {
			v[i] = float32(rng.NormFloat64())
			if to != nil {
				v[i] = v[i]*0.6 + to[i]*float32(math.Sqrt(size))
			}
			sum += float64(v[i] * v[i])
		}
		for i := range v {
			v[i] /= float32(math.Sqrt(sum))
		}
		return v
	}
	var themes [][]float32
	for range 100 {
		themes = append(themes, near(nil))
	}
	all, next := map[int64][]float32{}, int64(1)
	add := func(n int) {
		for range n {
			all[next] = near(themes[rng.IntN(len(themes))])
			next++
		}
	}
	dir := filepath.Join(t.TempDir(), "vectors")
	x := New(Options{Library: library, Dir: storage.VectorCache(dir), Program: Program{self, []string{"real"}}, Most: func() int { return 20_000 }, Idle: func() time.Duration { return time.Hour }})
	defer x.Close()
	load := func(_ context.Context, ids []int64) (out []byte, _ error) {
		for _, id := range ids {
			out = append(out, Pack(all[id])...)
		}
		return out, nil
	}
	check := func(what string) {
		t.Helper()
		have := make([]int64, 0, len(all))
		for id := range all {
			have = append(have, id)
		}
		slices.Sort(have)
		found, began := 0, time.Now()
		var first time.Duration
		for i := range 20 {
			q := near(themes[rng.IntN(len(themes))])
			got, err := x.Find(t.Context(), "set", have, load, q, 30)
			if err != nil {
				t.Fatal(what, err)
			}
			if i == 0 {
				first = time.Since(began)
			}
			for _, id := range nearest(all, q, 30) {
				if slices.Contains(got, id) {
					found++
				}
			}
		}
		t.Logf("%s: %d vectors, first question %v, found %d of 600", what, len(all), first, found)
		if found < 570 {
			t.Error(what, "misses too much")
		}
	}
	add(5000)
	check("new")
	for round := range 4 { // documents come and go
		for id := range all {
			if len(all) <= 3000 {
				break
			}
			delete(all, id)
		}
		add(2000)
		check(fmt.Sprint("round ", round))
	}
	x.engine.end() // the process is killed
	check("after a kill")
	x.Close()
	if runtime.GOOS != "windows" {
		if left, _ := os.ReadDir(dir); len(left) > 0 {
			t.Error("left behind:", left)
		}
	}
}
