package storage

import (
	"crypto/rand"
	"os"
	"path/filepath"
)

// VectorCache is the folder in the cache where vectors lie while they are searched. All of it is made again when it is needed.
type VectorCache string

// VectorCache names that folder. It does not have to exist.
func (s *Store) VectorCache() VectorCache {
	return VectorCache(filepath.Join(CacheDir(s.Dir), "vectors"))
}

// Fresh removes what is there and makes an empty folder with a name of its own, so that nothing old is ever read.
func (v VectorCache) Fresh() (string, error) {
	v.Clear() // what cannot be removed now goes the next time
	dir := filepath.Join(string(v), rand.Text())
	return dir, os.MkdirAll(dir, 0o700)
}

// Clear removes everything in it.
func (v VectorCache) Clear() { _ = os.RemoveAll(string(v)) }
