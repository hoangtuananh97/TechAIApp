package speech

import (
	"errors"
	"path/filepath"
	"testing"
)

// The small engine is built apart from the other one, so it can be the only thing that is missing.
func TestAMissingSmallEngineIsNamed(t *testing.T) {
	dir := t.TempDir()
	_, _, err := loadTiny(load{Library: dir, Model: filepath.Join(dir, "vi.tzf.gz")})
	if !errors.Is(err, &Error{CodeSmall}) {
		t.Error(err)
	}
}
