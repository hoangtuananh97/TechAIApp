package parsers

import (
	"runtime"
	"sync"
	"testing"

	"github.com/ebitengine/purego/objc"
)

// Go moves its work between threads, and a pool that is emptied on another thread ends the process.
func TestAPoolStaysOnItsThread(t *testing.T) {
	if !ReadsScans() {
		t.Skip("this macOS cannot read Vietnamese from pictures")
	}
	var all sync.WaitGroup
	for range 200 {
		all.Go(func() {
			for range 50 {
				done := pool()
				objc.ID(objc.GetClass("NSMutableArray")).Send(sel("array"))
				runtime.Gosched()
				done()
			}
		})
	}
	all.Wait()
}

func TestWhatTheSystemRefusesIsNotABadPhoto(t *testing.T) {
	if !ReadsScans() {
		t.Skip("this macOS cannot read Vietnamese from pictures")
	}
	if _, _, err := wordsIn([]byte("x")); code(err) != CodeCrashed {
		t.Fatal(err)
	}
}
