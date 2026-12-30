// Package vectors finds the pieces of text whose meaning is nearest to a question, with Chroma in a process of its own.
//
// What Chroma holds is only an index. The vectors themselves are kept by the caller and given to it again after each start, because Chroma can end its
// process when it opens a folder in which much was deleted, or which was cut off while it was written. So no folder is ever opened twice.
package vectors

import (
	"encoding/binary"
	"errors"
	"io"
	"math"
	"time"
)

const (
	batch    = 500              // vectors in one question
	mostSize = 4096             // numbers in a vector
	maxLine  = 64 << 10         // bytes of one line, either way
	mostOpen = 60 * time.Second // a slow disk, and a system that looks through a new library first
	mostWork = 60 * time.Second // one question
)

// ErrMissing means that the library of Chroma is not there.
var ErrMissing = errors.New("the library for vectors is missing")

// ErrLost means that the process has ended or gave no answer. Whatever it held is gone.
var ErrLost = errors.New("the process for vectors is lost")

// ErrRefused means that Chroma could not do what it was asked for.
var ErrRefused = errors.New("chroma refused")

// A question is one line of JSON, and then the vectors it needs. An answer is one line of JSON.
type question struct {
	Do      string  `json:"do"` // open, put, drop, forget or find
	Library string  `json:"library,omitempty"`
	Dir     string  `json:"dir,omitempty"`
	Space   string  `json:"space,omitempty"`
	IDs     []int64 `json:"ids,omitempty"`
	Size    int     `json:"size,omitempty"` // numbers in each vector
	Vectors int     `json:"vectors,omitempty"`
	Most    int     `json:"most,omitempty"`
}

func (q question) body() int { return q.Vectors * q.Size * 4 }

func (q question) ok() bool {
	return q.Vectors >= 0 && q.Vectors <= batch && q.Size >= 0 && q.Size <= mostSize && len(q.IDs) <= batch && (q.Do != "put" || len(q.IDs) == q.Vectors) && (q.Do != "find" || q.Vectors == 1)
}

type reply struct {
	Error string  `json:"error,omitempty"` // for the log of a developer, never with content
	IDs   []int64 `json:"ids,omitempty"`
}

// Pack turns a vector into bytes, the lowest first. Unpack turns them back.
func Pack(v []float32) []byte {
	out := make([]byte, 0, 4*len(v))
	for _, x := range v {
		out = binary.LittleEndian.AppendUint32(out, math.Float32bits(x))
	}
	return out
}

// Unpack reads vectors of one size that stand one after the other.
func Unpack(b []byte, size int) [][]float32 {
	var out [][]float32
	for ; size > 0 && len(b) >= 4*size; b = b[4*size:] {
		v := make([]float32, size)
		for i := range v {
			v[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[4*i:]))
		}
		out = append(out, v)
	}
	return out
}

func readLine(r io.ByteReader) ([]byte, error) {
	var line []byte
	for {
		b, err := r.ReadByte()
		if err != nil {
			return nil, err
		}
		if b == '\n' {
			return line, nil
		}
		if line = append(line, b); len(line) > maxLine {
			return nil, errors.New("line too long")
		}
	}
}
