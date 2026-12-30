package vectors

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"
)

// Program is what starts the process: the app itself with "worker vectors". Tests replace it.
type Program struct {
	Path string
	Args []string
}

// Self is the app's own program.
func Self() (Program, error) {
	self, err := os.Executable()
	return Program{Path: self, Args: []string{"worker", "vectors"}}, err
}

// Installed reports whether the library is in the folder.
func Installed(library string) bool {
	info, err := os.Stat(libraryFile(library))
	return err == nil && info.Mode().IsRegular()
}

// engine is one running process. It answers one question at a time.
type engine struct {
	mu   sync.Mutex
	cmd  *exec.Cmd
	in   io.WriteCloser
	out  *bufio.Reader
	gone bool
	once sync.Once
	end  context.CancelFunc
}

// start begins with an empty folder, which the caller removes when the process has ended.
func start(p Program, library, dir string) (*engine, error) {
	if !Installed(library) {
		return nil, ErrMissing
	}
	life, end := context.WithCancel(context.Background())
	cmd := exec.CommandContext(life, p.Path, p.Args...)
	cmd.Env = environment()
	cmd.Dir = library
	cmd.WaitDelay = time.Second
	hideWindow(cmd)
	in, err := cmd.StdinPipe()
	if err != nil {
		end()
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		end()
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		end()
		return nil, err
	}
	e := &engine{cmd: cmd, in: in, out: bufio.NewReader(out), end: end}
	if _, err := e.ask(question{Do: "open", Library: libraryFile(library), Dir: dir}, nil, mostOpen); err != nil {
		e.close()
		return nil, err
	}
	return e, nil
}

func (e *engine) ask(q question, body []byte, most time.Duration) ([]int64, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.gone {
		return nil, ErrLost
	}
	late := time.AfterFunc(most, e.end) // ends the process, which ends the reading below
	defer late.Stop()
	head, err := json.Marshal(q)
	if err != nil {
		return nil, err
	}
	var a reply
	if _, err = e.in.Write(append(head, '\n')); err == nil {
		_, err = e.in.Write(body)
	}
	if err == nil {
		var line []byte
		if line, err = readLine(e.out); err == nil {
			err = json.Unmarshal(line, &a)
		}
	}
	switch {
	case err != nil:
		e.gone = true
		e.end()
		return nil, ErrLost
	case a.Error != "":
		return nil, fmt.Errorf("%w: %s", ErrRefused, a.Error)
	}
	return a.IDs, nil
}

// close ends the process and frees its memory. It may be called more than once, also while a question is open.
func (e *engine) close() {
	e.once.Do(func() {
		e.end()
		e.mu.Lock()
		defer e.mu.Unlock()
		e.gone = true
		_ = e.in.Close()
		_ = e.cmd.Wait()
	})
}

// environment passes only what the system's own libraries need. Everything else may hold secrets or change the library.
func environment() []string {
	var out []string
	for _, k := range []string{"HOME", "TMPDIR", "SystemRoot", "windir", "TEMP", "TMP", "LOCALAPPDATA"} {
		if v, ok := os.LookupEnv(k); ok {
			out = append(out, k+"="+v)
		}
	}
	return out
}
