// Changed for TechAIApp. Original: Emree - Local AI, see NOTICE.

package api

import (
	"context"
	"errors"
	"os"
	"time"

	"localai/internal/lang"
	"localai/internal/logging"
	"localai/internal/netgate"
	"localai/internal/privacy"
	"localai/internal/storage"
)

// PrivacyService shows what left this machine and what is kept on it, and deletes it.
type PrivacyService struct{ core *Core }

func NewPrivacyService(c *Core) *PrivacyService { return &PrivacyService{c} }

func (s *PrivacyService) GetNetLedger(ctx context.Context) Result[[]netgate.Entry] {
	return with(s.core, "GetNetLedger", func() ([]netgate.Entry, error) { return s.core.gate.Ledger(ctx, 200) })
}

// DataSizes holds bytes per kind. Database is chats and settings together with their safety copies.
type DataSizes struct {
	Models     int64  `json:"models"`
	Recordings int64  `json:"recordings"`
	Pictures   int64  `json:"pictures"`
	Results    int64  `json:"results"`
	Database   int64  `json:"database"`
	Logs       int64  `json:"logs"`
	Others     int64  `json:"others"`
	Total      int64  `json:"total"`
	Place      string `json:"place"` // where all of it is
}

func (s *PrivacyService) GetDataSizes() Result[DataSizes] {
	return with(s.core, "GetDataSizes", func() (DataSizes, error) {
		n, err := storage.Sizes(s.core.store.Dir)
		if err != nil {
			return DataSizes{}, err
		}
		d := DataSizes{Models: n[storage.Models], Recordings: n[storage.Recordings], Pictures: n[storage.Pictures], Results: n[storage.Results], Database: n[storage.Database], Logs: n[storage.Logs], Others: n[storage.Others]}
		home, _ := os.UserHomeDir()
		d.Place = place(s.core.store.Dir, home)
		for _, v := range n {
			d.Total += v
		}
		return d, nil
	})
}

// CreateSupportFile makes a file the person can look at and send themselves.
func (s *PrivacyService) CreateSupportFile(ctx context.Context) Result[privacy.SupportFile] {
	return with(s.core, "CreateSupportFile", func() (privacy.SupportFile, error) {
		return privacy.CreateSupportFile(ctx, s.core.store, time.Now())
	})
}

const mostProblems = 100 // that the page shows

// Problem is something that went wrong, in the words the person saw. Line is for somebody who looks for the cause: codes and numbers, nothing the person wrote.
type Problem struct {
	At   time.Time `json:"at"`
	Text string    `json:"text"`
	Line string    `json:"line"`
}

// GetLog returns what went wrong lately, the newest first.
func (s *PrivacyService) GetLog(context.Context) Result[[]Problem] {
	return with(s.core, "GetLog", func() ([]Problem, error) {
		out := []Problem{}
		for _, e := range s.core.log.Failures(mostProblems) {
			if e.Fields["code"] != "stopped" { // by the person
				out = append(out, Problem{e.At, problemText(e), e.Line()})
			}
		}
		return out, nil
	})
}

func problemText(e logging.Entry) string {
	switch e.Event {
	case "call.failed":
		for _, k := range known {
			if k.code == e.Fields["code"] {
				return lang.T(k.message)
			}
		}
		if e.Fields["code"] != unexpected {
			return lang.T("App chưa làm được việc này.")
		}
		return lang.T("Có lỗi ngoài dự kiến. Bạn thử lại giúp nhé.")
	case pageFailed:
		return lang.T("Có lỗi ở phần giao diện của app.")
	}
	return lang.T("Một việc app tự làm bị lỗi.")
}

const pageFailed = "page.failed"

// PageFault notes what went wrong in the page itself, which no call would tell.
func (s *PrivacyService) PageFault(_ context.Context, where, what string) Result[bool] {
	return with(s.core, "PageFault", func() (bool, error) {
		s.core.log.Fail(pageFailed, logging.ID("where", where), logging.Words("why", what))
		return true, nil
	})
}

// DeleteReport is the answer to DeleteAllData. When Quitting is false something could not be removed: the page shows it and then calls SystemService.Quit.
// The next start of the app finishes a deletion that left files in Failed.
type DeleteReport struct {
	Failed       []string `json:"failed"`         // the app's own, but could not be removed
	Kept         []string `json:"kept"`           // not made by the app
	StartAtLogin bool     `json:"start_at_login"` // the login entry could not be removed
	Quitting     bool     `json:"quitting"`
}

// DeleteAllData removes everything the app stored and ends the app. An error means nothing was deleted.
// It takes no context on purpose: closing the page must not stop it half way.
func (s *PrivacyService) DeleteAllData() Result[DeleteReport] {
	c := s.core
	c.endImport()
	c.newsLife.hush()
	c.dailyLife.hush()
	defer func() {
		if c.problem() == nil { // refused: nothing was deleted and the app goes on
			c.allowImport()
		}
	}()
	return alone(c, "DeleteAllData", func() (DeleteReport, error) {
		var r DeleteReport
		granted, err := c.granted(context.Background())
		if err != nil {
			return r, err
		}
		// The check reads the database file itself, so what is still in the write-ahead log goes there first.
		if _, err := c.store.DB.Exec(`PRAGMA wal_checkpoint(TRUNCATE)`); err != nil {
			return r, err
		}
		if err := storage.CheckErasable(c.store.Dir, granted); err != nil {
			return r, err
		}
		c.setProblem(errDeleted)
		c.release()
		got, err := storage.Erase(c.store.Dir, granted)
		if err != nil {
			c.setProblem(errReopen) // nothing was deleted, so the page must not say it was
			return r, errors.Join(errReopen, err)
		}
		r.Failed, r.Kept = append([]string{}, got.Failed...), append([]string{}, got.Kept...)
		if c.web.Keys().RemoveAll() != nil {
			r.Failed = append(r.Failed, lang.T("Khoá tìm kiếm trong kho mật khẩu của máy"))
		}
		r.StartAtLogin = c.System.SetStartAtLogin(false) != nil
		r.Quitting = !r.StartAtLogin && len(r.Failed) == 0
		if r.Quitting {
			c.quitSoon()
		}
		return r, nil
	})
}

// granted returns the paths of the folders the person allowed.
func (c *Core) granted(ctx context.Context) ([]string, error) {
	list, err := c.files.List(ctx)
	out := make([]string, len(list))
	for i, g := range list {
		out[i] = g.Path
	}
	return out, err
}
