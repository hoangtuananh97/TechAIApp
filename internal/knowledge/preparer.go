package knowledge

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"localai/internal/llm"
	"localai/internal/vectors"
)

const (
	batch     = 8                // pieces that are read at once; a question waits for at most this many
	leastText = 40               // letters of a piece that is cut to fit into a small window
	mostNear  = 30 * time.Second // to find by meaning, with loading what it needs. After that the words have to do
	tellEvery = time.Second
	firstRest = time.Minute // after a failure; twice as long each time
	mostRest  = time.Hour
)

var errSwitched = errors.New("another model was chosen just now")

// Finder is what a Preparer needs from the app.
type Finder struct {
	Library *Library
	Models  llm.Source // its models for llm.Embed are an llm.Embedder
	// Model names the model to use now. Empty means that only words are looked for.
	Model func(ctx context.Context) string
	// Prefix is what a model wants in front of a question and of a text.
	Prefix func(model string) (question, text string)
	Index  interface {
		Find(ctx context.Context, space string, ids []int64, load vectors.Load, vector []float32, most int) ([]int64, error)
	}
	// Turn waits until the computer has time for work in the background, and Worked is told how long a piece of it took.
	Turn   func(ctx context.Context) (release func(), err error)
	Worked func(took time.Duration)
	Tell   func()                       // something changed; at most once a second while it works
	Fail   func(what string, err error) // for the log
}

// Preparer gives every piece of the documents a vector, in the background, and finds the pieces whose meaning is nearest to a question.
type Preparer struct {
	f    Finder
	bell chan struct{}
	stop context.CancelFunc
	done chan struct{}

	busy sync.Mutex // held while some pieces are read

	mu      sync.Mutex
	working bool
	failed  bool
}

// NewPreparer begins at once.
func NewPreparer(f Finder) *Preparer {
	ctx, stop := context.WithCancel(context.Background())
	p := &Preparer{f: f, bell: make(chan struct{}, 1), stop: stop, done: make(chan struct{})}
	p.Wake()
	go p.run(ctx)
	return p
}

// Wake makes it look for work: a document came, a model came, or a setting changed. It may be called on nil.
func (p *Preparer) Wake() {
	if p == nil {
		return
	}
	select {
	case p.bell <- struct{}{}:
	default: // it will look anyway
	}
}

// Hold waits for the pieces that are being read, and nothing more is read until the end is called. So its model can be removed. It may be called on nil.
func (p *Preparer) Hold() (end func()) {
	if p == nil {
		return func() {}
	}
	p.busy.Lock()
	return p.busy.Unlock
}

// Close ends the work and waits for it.
func (p *Preparer) Close() {
	p.stop()
	<-p.done
}

// State says whether it works now and whether the last try failed.
func (p *Preparer) State() (working, failed bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.working, p.failed
}

func (p *Preparer) set(working, failed bool) {
	p.mu.Lock()
	changed := p.working != working || p.failed != failed
	p.working, p.failed = working, failed
	p.mu.Unlock()
	if changed {
		p.f.Tell()
	}
}

func (p *Preparer) run(ctx context.Context) {
	defer close(p.done)
	rest := firstRest
	var again <-chan time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case <-p.bell:
		case <-again:
		}
		again = nil
		err := p.prepare(ctx)
		switch {
		case ctx.Err() != nil:
			return
		case err != nil:
			p.f.Fail("knowledge.not_prepared", err)
			again, rest = time.After(rest), min(2*rest, mostRest)
		default:
			rest = firstRest
		}
		p.set(false, err != nil)
	}
}

// prepare works until nothing is left to do.
func (p *Preparer) prepare(ctx context.Context) error {
	var told time.Time
	for {
		model := p.f.Model(ctx)
		if model == "" {
			return ctx.Err()
		}
		if err := p.f.Library.only(ctx, model); err != nil {
			return err
		}
		pieces, err := p.f.Library.unprepared(ctx, batch)
		if err != nil || len(pieces) == 0 {
			return err
		}
		p.set(true, false)
		if err := p.some(ctx, model, pieces); errors.Is(err, errSwitched) {
			return nil // whoever chose it also rings the bell
		} else if err != nil {
			return err
		}
		if time.Since(told) >= tellEvery {
			told = time.Now()
			p.f.Tell()
		}
	}
}

func (p *Preparer) some(ctx context.Context, model string, pieces []unread) error {
	release, err := p.f.Turn(ctx)
	if err != nil {
		return err
	}
	defer release()
	p.busy.Lock()
	defer p.busy.Unlock()
	began := time.Now()
	defer func() { p.f.Worked(time.Since(began)) }()
	e, id, done, err := p.open(ctx)
	if err != nil {
		return err
	}
	defer done()
	if id != model {
		return errSwitched
	}
	_, front := p.f.Prefix(model)
	texts := make([]string, len(pieces))
	for i, u := range pieces {
		texts[i] = front + u.about + u.text
	}
	packed := make([][]byte, len(pieces))
	got, err := e.Embed(ctx, texts)
	switch {
	case errors.Is(err, llm.ErrTooLong):
		for i, u := range pieces {
			if packed[i], err = fitting(ctx, e, front+u.about, u.text); err != nil {
				return err
			}
		}
	case err != nil:
		return err
	default:
		for i, v := range got {
			packed[i] = vectors.Pack(v)
		}
	}
	return p.f.Library.save(ctx, model, pieces, packed)
}

// fitting reads a piece alone, and only its beginning when it does not fit. Nothing comes back for a piece the model cannot read at all.
func fitting(ctx context.Context, e llm.Embedder, front, text string) ([]byte, error) {
	for letters := []rune(text); ; letters = letters[:len(letters)/2] {
		got, err := e.Embed(ctx, []string{front + string(letters)})
		if err == nil {
			return vectors.Pack(got[0]), nil
		}
		if !errors.Is(err, llm.ErrTooLong) {
			return nil, err
		}
		if len(letters) < 2*leastText {
			return []byte{}, nil
		}
	}
}

func (p *Preparer) open(ctx context.Context) (e llm.Embedder, id string, done func(), err error) {
	m, done, err := p.f.Models.Use(ctx, llm.Embed)
	if err != nil {
		return nil, "", nil, err
	}
	e, ok := m.(llm.Embedder)
	if !ok {
		done()
		return nil, "", nil, llm.ErrNoModel
	}
	return e, m.ID(), done, nil
}

// Near is meant for Library.Near.
func (p *Preparer) Near(ctx context.Context, sets []string, text string, most int) []int64 {
	limited, stop := context.WithTimeout(ctx, mostNear)
	defer stop()
	got, err := p.near(limited, sets, text, most)
	if err != nil && ctx.Err() == nil {
		p.f.Fail("knowledge.only_words", err)
	}
	return got
}

func (p *Preparer) near(ctx context.Context, sets []string, text string, most int) ([]int64, error) {
	model := p.f.Model(ctx)
	if model == "" {
		return nil, nil
	}
	ready := map[string][]int64{}
	for _, set := range sets {
		ids, err := p.f.Library.prepared(ctx, set, model)
		if err != nil {
			return nil, err
		}
		if len(ids) > 0 {
			ready[set] = ids
		}
	}
	if len(ready) == 0 {
		return nil, nil // no model is loaded for nothing
	}
	e, id, done, err := p.open(ctx)
	if err != nil {
		return nil, err
	}
	defer done()
	if id != model {
		return nil, nil
	}
	front, _ := p.f.Prefix(model)
	question := []rune(strings.Join(strings.Fields(text), " "))
	var v [][]float32
	for { // of a very long question the beginning counts
		if v, err = e.Embed(ctx, []string{front + string(question)}); !errors.Is(err, llm.ErrTooLong) || len(question) < 2*leastText {
			break
		}
		question = question[:len(question)/2]
	}
	if err != nil {
		return nil, err
	}
	var near []int64
	for set, ids := range ready { // every set has an index of its own, which stays when the sets of an assistant change
		some, err := p.f.Index.Find(ctx, set+"|"+model, ids, p.f.Library.packed, v[0], most)
		if err != nil {
			return nil, err
		}
		near = append(near, some...)
	}
	if len(ready) > 1 {
		if near, err = p.f.Library.nearest(ctx, near, v[0]); err != nil {
			return nil, err
		}
	}
	return near[:min(most, len(near))], nil
}
