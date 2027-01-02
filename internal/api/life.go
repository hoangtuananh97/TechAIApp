package api

import (
	"context"
	"sync"
)

// life ends work in the background before the data is deleted, which would have to wait for it.
type life struct {
	mu  sync.Mutex
	ctx context.Context
	end context.CancelFunc
}

func (l *life) now() context.Context {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.ctx == nil {
		l.ctx, l.end = context.WithCancel(context.Background())
	}
	return l.ctx
}

// hush ends all that runs. What begins later is not touched, because the deletion may be refused.
func (l *life) hush() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.end != nil {
		l.end()
	}
	l.ctx, l.end = nil, nil
}

// during also ends when the app closes or its data is about to be deleted.
func (c *Core) during(ctx context.Context, l *life) (context.Context, func()) {
	ctx, stop := c.whileListening(ctx)
	ctx, end := context.WithCancel(ctx)
	forget := context.AfterFunc(l.now(), end)
	return ctx, func() { forget(); end(); stop() }
}
