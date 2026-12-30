package vectors

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"slices"
	"sync"
	"time"

	"localai/internal/storage"
)

// Options of an Index.
type Options struct {
	Library string              // the folder with the library of Chroma
	Dir     storage.VectorCache // everything in it is removed
	Program Program
	Most    func() int           // vectors that are held at once
	Idle    func() time.Duration // how long the process stays after the last question
}

// Index holds the vectors of the spaces that were asked for last.
type Index struct {
	o Options

	turn   chan struct{} // one question at a time
	engine *engine       // these four belong to who has the turn
	dir    string
	spaces map[string]*space
	asks   int // questions so far. They give the order: the clock of Windows can stand still between two of them

	mu      sync.Mutex
	running *engine // the same as engine, for Close
	closed  bool
	rest    *time.Timer
}

type space struct {
	have  map[int64]bool
	asked int // the number of the last question
}

// New starts nothing.
func New(o Options) *Index {
	return &Index{o: o, turn: make(chan struct{}, 1), spaces: map[string]*space{}}
}

// Load gives the vectors for some ids, packed one after the other, all of the same size. An id that is gone meanwhile makes it fail.
type Load func(ctx context.Context, ids []int64) (packed []byte, err error)

// Find returns the ids nearest to a vector, the nearest first. ids are all that the space holds now; what the index lacks is loaded first, and what it has
// besides is dropped. An id must stand for the same vector forever. The first question to a large space takes some seconds.
func (x *Index) Find(ctx context.Context, name string, ids []int64, load Load, vector []float32, most int) ([]int64, error) {
	if len(ids) == 0 || len(vector) == 0 || len(vector) > mostSize || most <= 0 {
		return nil, nil
	}
	select {
	case x.turn <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	defer func() { <-x.turn }()
	defer x.later()
	sum := sha256.Sum256([]byte(name))
	name = "s" + hex.EncodeToString(sum[:16]) // what Chroma takes as a name
	for again := false; ; again = true {
		got, err := x.find(ctx, name, ids, load, vector, min(most, len(ids)))
		if err == nil || ctx.Err() != nil {
			return got, errors.Join(err, ctx.Err())
		}
		if !errors.Is(err, ErrLost) && !errors.Is(err, ErrRefused) {
			return nil, err
		}
		x.stop() // everything is made anew once, whatever was wrong
		if again {
			return nil, err
		}
	}
}

func (x *Index) find(ctx context.Context, name string, ids []int64, load Load, vector []float32, most int) ([]int64, error) {
	if err := x.start(); err != nil {
		return nil, err
	}
	s := x.spaces[name]
	if s == nil {
		s = &space{have: map[int64]bool{}}
	}
	want := make(map[int64]bool, len(ids))
	for _, id := range ids {
		want[id] = true
	}
	var gone, missing []int64
	for id := range s.have {
		if !want[id] {
			gone = append(gone, id)
		}
	}
	if len(gone)*2 > len(s.have) { // a graph with so many holes is slower than a new one
		if err := x.forget(name); err != nil {
			return nil, err
		}
		gone, s = nil, &space{have: map[int64]bool{}}
	}
	for _, id := range ids {
		if !s.have[id] {
			missing = append(missing, id)
		}
	}
	x.asks++
	x.spaces[name], s.asked = s, x.asks
	if err := x.makeRoom(name, len(ids)); err != nil {
		return nil, err
	}
	for part := range slices.Chunk(gone, batch) {
		if _, err := x.engine.ask(question{Do: "drop", Space: name, IDs: part}, nil, mostWork); err != nil {
			return nil, err
		}
		for _, id := range part {
			delete(s.have, id)
		}
	}
	for part := range slices.Chunk(missing, batch) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		packed, err := load(ctx, part)
		if err != nil {
			return nil, err
		}
		if len(packed) != len(part)*len(vector)*4 {
			return nil, errors.New("vectors of another size")
		}
		if _, err := x.engine.ask(question{Do: "put", Space: name, IDs: part, Size: len(vector), Vectors: len(part)}, packed, mostWork); err != nil {
			return nil, err
		}
		for _, id := range part {
			s.have[id] = true
		}
	}
	return x.engine.ask(question{Do: "find", Space: name, Size: len(vector), Vectors: 1, Most: most}, Pack(vector), mostWork)
}

// makeRoom forgets the spaces that were not asked for the longest until the one that is wanted fits.
func (x *Index) makeRoom(wanted string, size int) error {
	for {
		all, oldest := size, ""
		for name, s := range x.spaces {
			if name == wanted {
				continue
			}
			all += len(s.have)
			if oldest == "" || s.asked < x.spaces[oldest].asked {
				oldest = name
			}
		}
		if oldest == "" || all <= x.o.Most() {
			return nil
		}
		if err := x.forget(oldest); err != nil {
			return err
		}
	}
}

func (x *Index) forget(name string) error {
	delete(x.spaces, name)
	_, err := x.engine.ask(question{Do: "forget", Space: name}, nil, mostWork)
	return err
}

// start makes sure of a process. It gets a new folder each time, so that nothing old is ever read.
func (x *Index) start() error {
	if x.engine != nil {
		return nil
	}
	x.mu.Lock()
	closed := x.closed
	x.mu.Unlock()
	if closed {
		return ErrMissing
	}
	dir, err := x.o.Dir.Fresh()
	if err != nil {
		return err
	}
	e, err := start(x.o.Program, x.o.Library, dir)
	if err != nil {
		return err
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.closed {
		e.close()
		return ErrMissing
	}
	x.engine, x.running, x.spaces = e, e, map[string]*space{}
	return nil
}

// stop ends the process. Who calls it has the turn.
func (x *Index) stop() {
	if x.engine != nil {
		x.engine.close()
	}
	x.mu.Lock()
	x.engine, x.running = nil, nil
	x.mu.Unlock()
	x.spaces = map[string]*space{}
	x.o.Dir.Clear()
}

// later ends the process when nobody asks for a while.
func (x *Index) later() {
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.rest != nil {
		x.rest.Stop()
	}
	if x.closed || x.running == nil {
		return
	}
	var mine *time.Timer
	mine = time.AfterFunc(x.o.Idle(), func() {
		x.turn <- struct{}{}
		defer func() { <-x.turn }()
		x.mu.Lock()
		still := x.rest == mine
		x.mu.Unlock()
		if still {
			x.stop()
		}
	})
	x.rest = mine
}

// Rest ends the process when nobody asks just now. The next question starts it again.
func (x *Index) Rest() {
	select {
	case x.turn <- struct{}{}:
		defer func() { <-x.turn }()
		x.stop()
	default:
	}
}

// Close ends the process, also in the middle of a question, and removes its folder. Nothing can be found afterwards.
func (x *Index) Close() {
	x.mu.Lock()
	x.closed = true
	if x.rest != nil {
		x.rest.Stop()
	}
	running := x.running
	x.mu.Unlock()
	if running != nil {
		running.close()
	}
	x.turn <- struct{}{}
	defer func() { <-x.turn }()
	x.stop()
}
