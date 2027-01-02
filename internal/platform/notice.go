package platform

import (
	"context"
	"errors"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

// notices starts the notifications of the system at the first use. It is not a service of Wails, because one that cannot start ends the app: on
// macOS they work only in a packaged app, and on Linux only with a desktop that shows them.
func (s *Shell) notices() (*notifications.NotificationService, error) {
	s.noticeOnce.Do(func() {
		n := notifications.New()
		n.OnNotificationResponse(func(r notifications.NotificationResult) {
			if r.Error == nil && r.Response.ActionIdentifier == notifications.DefaultActionIdentifier { // a click, not a dismissal
				s.Show()
				s.onNotice(r.Response.ID)
			}
		})
		if s.noticeErr = n.ServiceStartup(context.Background(), application.ServiceOptions{}); s.noticeErr == nil {
			s.notice = n
		}
	})
	return s.notice, s.noticeErr
}

// CanNotify says whether notifications work here. Windows has them always, and there starting them writes to the registry, so that waits until
// the person wants them.
func (s *Shell) CanNotify() bool {
	if runtime.GOOS == "windows" {
		return true
	}
	_, err := s.notices()
	return err == nil
}

// MayNotify says whether the person allows them. It never asks.
func (s *Shell) MayNotify() (bool, error) {
	n, err := s.notices()
	if err != nil {
		return false, err
	}
	return n.CheckNotificationAuthorization()
}

// AskNotify lets the system ask the person. It returns when they have answered, or at once when they did before.
func (s *Shell) AskNotify() (bool, error) {
	n, err := s.notices()
	if err != nil {
		return false, err
	}
	return n.RequestNotificationAuthorization()
}

// Notify shows a notification. A click on it brings the window to the front and calls OnNotice with the id.
func (s *Shell) Notify(id, title, text string) error {
	if id == "" {
		return errors.New("a notification needs an id")
	}
	n, err := s.notices()
	if err != nil {
		return err
	}
	return n.SendNotification(notifications.NotificationOptions{ID: id, Title: title, Body: text})
}
