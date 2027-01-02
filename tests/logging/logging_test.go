package logging_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"strings"
	"syscall"
	"testing"

	"localai/internal/logging"
)

func open(t *testing.T) *logging.Log {
	t.Helper()
	l, err := logging.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	return l
}

func TestWhySomethingFailedHoldsNothingPrivate(t *testing.T) {
	l := open(t)
	for _, c := range []struct {
		err  error
		want string
	}{
		{errors.New("line too long"), "line_too_long"},
		{fmt.Errorf("read /Users/an/Hợp đồng ABC.docx: %w", errors.New("speech engine: crashed")), "speech_engine_crashed"},
		{&fs.PathError{Op: "open", Path: "/Users/an/Luong thang 5.xlsx", Err: syscall.ENOENT}, "open_errno_2"},
		{&exec.Error{Name: "C:\\Users\\An Nam\\x.exe", Err: exec.ErrNotFound}, "exec_executable_file_not_found_in"},
		{errors.Join(nil, errors.New("first"), errors.New("second")), "first"},
		{errors.New(`invalid character 'x' after "Lương của chị Hoa" in hopdong.docx`), "invalid_character_after_in"},
		{errors.New("Việc riêng của tôi"), "(hidden)"},
		{errors.New("call 0912345678 failed"), "call_failed"},
		{&fs.PathError{Op: "open", Path: "x", Err: syscall.Errno(2147942405)}, "open_errno_2147942405"},
		{errors.New(strings.Repeat("word ", 40)), strings.TrimSuffix(strings.Repeat("word_", 13), "_")[:64]},
	} {
		l.Fail("call.failed", logging.Why(c.err))
		got := l.Failures(1)
		if len(got) != 1 || got[0].Fields["why"] != c.want {
			t.Errorf("%q: %+v, want %q", c.err, got, c.want)
		}
	}
}

func TestOnlyFailuresAreReadTheNewestFirst(t *testing.T) {
	l := open(t)
	if got := l.Failures(10); len(got) != 0 {
		t.Error(got)
	}
	l.Info("app.opened")
	l.Fail("call.failed", logging.ID("code", "busy"), logging.ID("call", "Hear"), logging.Num("n", 3), logging.Bool("again", true))
	l.Info("app.closed")
	l.Fail("daily.notify")
	got := l.Failures(10)
	if len(got) != 2 || got[0].Event != "daily.notify" || got[1].Event != "call.failed" || got[1].At.IsZero() {
		t.Fatalf("%+v", got)
	}
	if line := got[1].Line(); line != got[1].At.Format("2006-01-02 15:04:05")+" call.failed again=true call=Hear code=busy n=3" {
		t.Error(line)
	}
	if got := l.Failures(1); len(got) != 1 || got[0].Event != "daily.notify" {
		t.Errorf("%+v", got)
	}
}

func TestOlderFilesAreReadToo(t *testing.T) {
	l := open(t)
	const many = 30_000 // more than one file holds
	l.Fail("call.failed")
	for i := range many {
		l.Info("tick", logging.Num("n", int64(i)), logging.ID("filler", strings.Repeat("a", 40)))
	}
	if got := l.Failures(10); len(got) != 1 || got[0].Event != "call.failed" {
		t.Errorf("%+v", got)
	}
}
