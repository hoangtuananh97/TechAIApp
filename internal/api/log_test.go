package api

import (
	"context"
	"errors"
	"strings"
	"testing"

	"localai/internal/speech"
)

func TestTheLogSaysWhatWentWrong(t *testing.T) {
	c, _, _, _ := withDaily(t, evening)
	s := NewPrivacyService(c)
	with(c, "Hear", func() (bool, error) { return false, &speech.Error{Code: speech.CodeCrashed} })
	with(c, "View", func() (bool, error) { return false, errors.New("row is odd") })
	if r := s.PageFault(t.Context(), "microphone", `NotReadableError: Could not start "Micro của An"`); !r.OK {
		t.Fatalf("%+v", r)
	}
	r := s.GetLog(t.Context())
	if !r.OK || len(r.Data) != 3 {
		t.Fatalf("%+v", r)
	}
	for i, want := range []struct{ text, line string }{
		{"Có lỗi ở phần giao diện của app.", "page.failed where=microphone why=NotReadableError_Could_not_start"},
		{"Có lỗi ngoài dự kiến. Bạn thử lại giúp nhé.", "call.failed call=View code=unexpected why=row_is_odd"},
		{"Bộ nghe giọng nói dừng giữa chừng. Bạn thử lại, nếu vẫn lỗi thì đóng rồi mở lại app nhé.", "call.failed call=Hear code=speech_failed why=speech_engine_crashed"},
	} {
		if got := r.Data[i]; got.Text != want.text || !strings.HasSuffix(got.Line, want.line) || got.At.IsZero() {
			t.Errorf("%+v, want %+v", got, want)
		}
	}
}

func TestWhatThePersonStoppedIsNoProblem(t *testing.T) {
	c, _, _, _ := withDaily(t, evening)
	with(c, "Hear", func() (bool, error) { return false, context.Canceled })
	if r := NewPrivacyService(c).GetLog(t.Context()); !r.OK || r.Data == nil || len(r.Data) != 0 {
		t.Errorf("%+v", r)
	}
}
