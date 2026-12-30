package api

import (
	"context"
	"path/filepath"
	"time"

	"localai/internal/engines"
	"localai/internal/knowledge"
	"localai/internal/llm"
	"localai/internal/storage"
	"localai/internal/vectors"
)

// Meaning says how documents are searched: by their words, or also by what they mean.
type Meaning struct {
	Available bool                 `json:"available"` // this build and this system have what it needs
	On        bool                 `json:"on"`
	Model     string               `json:"model"` // the one that is used now; empty when none is installed
	Working   bool                 `json:"working"`
	Failed    bool                 `json:"failed"` // the last try to prepare documents; it is tried again by itself
	Full      bool                 `json:"full"`   // there is no room for more, so the rest is only found by its words
	Sets      []knowledge.Prepared `json:"sets"`
}

// openMeaning prepares documents in the background. Its model stays beside that of the chat: a question needs both, one after the other.
func (c *Core) openMeaning() error {
	if !vectors.Installed(c.Vectors) || c.engines == nil {
		return nil
	}
	program, err := vectors.Self()
	if err != nil {
		return err
	}
	idle := func() time.Duration { return time.Duration(c.settings.Int("engine.idle_unload_minutes")) * time.Minute }
	c.finders = engines.New(engines.Config{Resolve: c.models.Resolve, Idle: idle, OnState: c.models.Engine, OnSpeed: c.models.Speed, Log: c.log})
	c.index = vectors.New(vectors.Options{
		Library: c.Vectors, Dir: filepath.Join(storage.CacheDir(c.store.Dir), "vectors"), Program: program, Idle: idle,
		Most: func() int { return c.settings.Int("knowledge.vectors") },
	})
	p := knowledge.NewPreparer(knowledge.Finder{
		Library: c.library, Models: c.finders, Model: c.finder, Index: c.index,
		Prefix: func(model string) (string, string) { p := c.models.Prefix(model); return p.Question, p.Text },
		Turn: func(ctx context.Context) (func(), error) {
			if err := c.breath.Wait(ctx); err != nil {
				return nil, err
			}
			if err := c.behind.Wait(ctx); err != nil {
				return nil, err
			}
			return c.heavy.Take(ctx)
		},
		Worked: c.breath.Worked,
		Tell:   func() { c.emit("knowledge.meaning", nil) },
		Fail:   func(what string, _ error) { c.log.Fail(what) },
	})
	c.library.Near = p.Near
	c.preparer.Store(p)
	c.settings.OnChange(func(string) { p.Wake() })
	return nil
}

// finder is the model that finds by meaning now, or empty.
func (c *Core) finder(ctx context.Context) string {
	if !c.settings.Bool("knowledge.meaning") {
		return ""
	}
	return c.models.Chosen(ctx, llm.Embed)
}

func (c *Core) closeMeaning() {
	p := c.preparer.Load()
	if p == nil {
		return
	}
	p.Close()
	c.index.Close()
	c.finders.Close()
}

// Meaning says how documents are searched and how far they are prepared. Event: knowledge.meaning, at most once a second, when this is another answer.
func (s *KnowledgeService) Meaning(ctx context.Context) Result[Meaning] {
	return with(s.core, "Meaning", func() (Meaning, error) {
		c := s.core
		p := c.preparer.Load()
		m := Meaning{Available: p != nil, On: c.settings.Bool("knowledge.meaning"), Sets: []knowledge.Prepared{}}
		if !m.Available {
			return m, nil
		}
		m.Working, m.Failed = p.State()
		if m.Model = c.finder(ctx); m.Model == "" {
			return m, nil
		}
		var all int
		var err error
		m.Sets, all, err = c.library.Prepared(ctx, m.Model)
		m.Full = all >= c.settings.Int("knowledge.vectors")
		return m, err
	})
}
