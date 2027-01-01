package api

import (
	"context"
	"encoding/base64"
	"errors"
	"time"

	"localai/internal/clock"
	"localai/internal/lang"
	"localai/internal/news"
	"localai/internal/web"
)

const (
	firstNews  = 40 * time.Second // after the start, when the app has done its own work
	nextNews   = 5 * time.Minute  // how often it is checked whether an update is due; most of the time none is
	mostShown  = 1000
	reviewStep = 5 // articles the model looks at before the list is shown in its new order
)

// NewsService follows websites and topics for the person. An article is only ever named by its number.
// Events: news.changed when there is something else to show, news.state when an update begins or ends, news.review while the model looks at articles.
type NewsService struct{ core *Core }

func NewNewsService(c *Core) *NewsService { return &NewsService{c} }

// NewsState says whether an update runs.
type NewsState struct {
	Working bool `json:"working"`
}

// NewsReview says how many articles the model has looked at.
type NewsReview struct {
	Done int `json:"done"`
	Of   int `json:"of"`
}

// NewsView is all that the page shows.
type NewsView struct {
	news.View
	Working bool `json:"working"`
}

// Followed is the answer to a website that was added. Ask names another website it leads to, which the person has to allow first; nothing is
// followed then.
type Followed struct {
	Site int64  `json:"site"`
	Ask  string `json:"ask"`
}

func (c *Core) openNews() error {
	worker, err := c.newWorker()
	if err != nil {
		return err
	}
	c.newsLife.Store(newNewsLife())
	c.news = news.New(c.store.DB, c.web.Behind(c.gate.ForNews()), worker, news.Options{
		KeepDays: func() int { return c.settings.Int("news.keep_days") }, Now: clock.Now, Zone: func() *time.Location { return clock.Now().Location() }, Model: c.first(), Picture: c.gate.ForNews().ReadPicture,
	})
	go c.followNews()
	return nil
}

// newsLife ends the work for news before the data is deleted, which would have to wait for it.
type newsLife struct {
	context.Context
	end context.CancelFunc
}

func newNewsLife() *newsLife {
	ctx, end := context.WithCancel(context.Background())
	return &newsLife{ctx, end}
}

// hushNews ends all work for news. What begins later is not touched, because the deletion may be refused.
func (c *Core) hushNews() {
	if old := c.newsLife.Swap(newNewsLife()); old != nil {
		old.end()
	}
}

// whileNews also ends when the app closes or its data is about to be deleted.
func (c *Core) whileNews(ctx context.Context) (context.Context, func()) {
	ctx, stop := c.whileListening(ctx)
	ctx, end := context.WithCancel(ctx)
	forget := context.AfterFunc(c.newsLife.Load(), end)
	return ctx, func() { forget(); end(); stop() }
}

// followNews updates by itself when the person has switched that on.
func (c *Core) followNews() {
	wait := time.NewTimer(firstNews)
	defer wait.Stop()
	for {
		select {
		case <-c.listening.Done():
			return
		case <-wait.C:
			wait.Reset(nextNews)
		}
		c.dueNews()
	}
}

// dueNews deletes what is old, and updates once when it is time for that, however long the computer slept.
func (c *Core) dueNews() {
	if !c.use.TryRLock() {
		return
	}
	defer c.use.RUnlock()
	if c.problem() != nil {
		return
	}
	ctx, stop := c.whileNews(context.Background())
	defer stop()
	if c.news.Clean(ctx) != nil || !c.settings.Bool("news.auto_update") || c.web.Offline() {
		return
	}
	if due, err := c.news.Due(ctx, time.Duration(c.settings.Int("news.every_hours"))*time.Hour); err == nil && due {
		_ = c.updateNews(ctx) // it is tried again, and the page shows the trouble of each website
	}
}

func (c *Core) updateNews(ctx context.Context) error {
	if c.news.Working() {
		return nil // one is enough
	}
	c.emit("news.state", NewsState{true})
	err := c.news.Update(ctx)
	if errors.Is(err, news.ErrBusy) {
		return nil
	}
	c.emit("news.state", NewsState{false})
	c.emit("news.changed", nil)
	return err
}

// View returns the most important articles of a time, of a website or a topic, or of all when both are 0.
func (s *NewsService) View(ctx context.Context, f news.Filter, p news.Period, most int) Result[NewsView] {
	return with(s.core, "View", func() (NewsView, error) {
		v, err := s.core.news.Top(ctx, f, p, min(max(most, 1), mostShown))
		for i, one := range v.Sites {
			if one.Moved != "" {
				v.Sites[i].Reason = lang.T("Trang này đã chuyển sang %s. App dừng lại để hỏi bạn.", one.Moved)
			} else if why := news.Reason(one.Error); why != nil {
				v.Sites[i].Reason = failure(why).Message
			}
		}
		return NewsView{v, s.core.news.Working()}, err
	})
}

// Papers returns the newspapers the app offers. None is followed before the person chooses it.
func (s *NewsService) Papers() []news.Paper { return news.Papers() }

func (s *NewsService) change(call string, f func() error) Result[bool] {
	r := with(s.core, call, func() (bool, error) { err := f(); return err == nil, err })
	if r.OK {
		s.core.emit("news.changed", nil)
	}
	return r
}

// Follow begins to follow a website. also are the websites the person allowed after Followed.Ask named them.
func (s *NewsService) Follow(ctx context.Context, address string, subdomains bool, also []string) Result[Followed] {
	r := with(s.core, "Follow", func() (Followed, error) {
		ctx, stop := s.core.whileNews(ctx)
		defer stop()
		id, err := s.core.news.Follow(ctx, address, subdomains, also)
		if other := new(web.Redirect); errors.As(err, &other) {
			return Followed{Ask: other.To.Host}, nil
		}
		return Followed{Site: id}, err
	})
	if r.OK && r.Data.Site != 0 {
		s.core.emit("news.changed", nil)
	}
	return r
}

// AllowMoved lets a website go on at the host it moved to.
func (s *NewsService) AllowMoved(ctx context.Context, site int64, host string) Result[bool] {
	return s.change("AllowMoved", func() error { return s.core.news.Allow(ctx, site, host) })
}

// Unfollow forgets a website and its articles.
func (s *NewsService) Unfollow(ctx context.Context, site int64) Result[bool] {
	return s.change("Unfollow", func() error { return s.core.news.Unfollow(ctx, site) })
}

// SaveTopic writes a topic, a new one when id is 0.
func (s *NewsService) SaveTopic(ctx context.Context, id int64, name, words string) Result[bool] {
	return s.change("SaveTopic", func() error { _, err := s.core.news.SaveTopic(ctx, id, name, words); return err })
}

// DropTopic forgets a topic. The articles stay.
func (s *NewsService) DropTopic(ctx context.Context, id int64) Result[bool] {
	return s.change("DropTopic", func() error { return s.core.news.DropTopic(ctx, id) })
}

// Update looks at all websites now. While that is being done it does nothing.
func (s *NewsService) Update(ctx context.Context) Result[bool] {
	return with(s.core, "Update", func() (bool, error) {
		ctx, stop := s.core.whileNews(ctx)
		defer stop()
		err := s.core.updateNews(ctx)
		return err == nil, err
	})
}

// Summarize reads an article and gives its points. Cancelling the call stops the model.
func (s *NewsService) Summarize(ctx context.Context, item int64) Result[news.Summary] {
	r := with(s.core, "Summarize", func() (news.Summary, error) {
		ctx, stop := s.core.whileNews(ctx)
		defer stop()
		out, err := s.core.news.Summarize(ctx, item)
		if ctx.Err() != nil {
			err = context.Canceled
		}
		return out, err
	})
	s.core.emit("news.changed", nil) // it counts as seen, whatever came out
	return r
}

// Review lets the model look at articles of a list that it has not seen yet, which changes their labels and their order. Cancelling the call stops it;
// what is done stays.
func (s *NewsService) Review(ctx context.Context, f news.Filter, p news.Period) Result[news.Reviewed] {
	r := with(s.core, "Review", func() (news.Reviewed, error) {
		ctx, stop := s.core.whileNews(ctx)
		defer stop()
		out, err := s.core.news.Review(ctx, f, p, func(done, of int) {
			s.core.emit("news.review", NewsReview{done, of})
			if done > 0 && done < of && done%reviewStep == 0 {
				s.core.emit("news.changed", nil)
			}
		})
		if ctx.Err() != nil {
			err = context.Canceled
		}
		return out, err
	})
	s.core.emit("news.changed", nil) // also after a stop: what was done by then counts
	return r
}

// Picture returns the picture of an article as an address that the page can show. The page asks when the person looks at the article.
func (s *NewsService) Picture(ctx context.Context, item int64) Result[string] {
	return with(s.core, "Picture", func() (string, error) {
		if !s.core.settings.Bool("news.pictures") {
			return "", nil
		}
		ctx, stop := s.core.whileNews(ctx)
		defer stop()
		b, err := s.core.news.Picture(ctx, item)
		if err != nil {
			return "", err
		}
		return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(b), nil
	})
}

// Open shows an article in the browser of the system.
func (s *NewsService) Open(ctx context.Context, item int64) Result[bool] {
	return s.change("Open", func() error {
		address, err := s.core.news.Address(ctx, item)
		if err != nil {
			return err
		}
		return errors.Join(s.core.System.OpenPage(address), s.core.news.Seen(ctx, item))
	})
}

// SeenAll marks all articles of a website or topic as seen, or all when both are 0.
func (s *NewsService) SeenAll(ctx context.Context, f news.Filter) Result[bool] {
	return s.change("SeenAll", func() error { return s.core.news.SeenAll(ctx, f) })
}
