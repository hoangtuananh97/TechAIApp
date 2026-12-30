package files_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"localai/internal/files"
)

func TestListPicked(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"IMG_10.JPG", "IMG_2.jpg", "._IMG_2.jpg", filepath.Join("sub", "IMG_1.jpg")} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(dir, "IMG_2.jpg"), filepath.Join(dir, "IMG_3.jpg")); err != nil {
		t.Log("no links here:", err)
	}
	got, err := files.ListPicked(dir)
	if err != nil || !slices.Equal(got, []string{"IMG_2.jpg", "IMG_10.JPG"}) {
		t.Fatalf("%q %v", got, err)
	}
	if _, err := files.ListPicked(filepath.Join(dir, "gone")); !errors.Is(err, files.ErrUnavailable) {
		t.Fatal(err)
	}
}
