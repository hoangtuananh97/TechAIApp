package vectors

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync/atomic"

	chroma "github.com/amikos-tech/chroma-go-local"
)

func libraryFile(folder string) string {
	name := map[string]string{"windows": "chroma_shim.dll", "darwin": "libchroma_shim.dylib"}[runtime.GOOS]
	if name == "" {
		name = "libchroma_shim.so"
	}
	return filepath.Join(folder, name)
}

// RunChild answers questions until its input ends, which also happens when the app is gone. The app calls it in a process of its own, as "worker vectors".
func RunChild(stdin io.Reader, stdout io.Writer) error {
	return serve(stdin, stdout, openShelf)
}

// shelf is what holds the vectors: Chroma, or something simple in tests.
type shelf interface {
	put(space string, ids []int64, vectors [][]float32) error
	drop(space string, ids []int64) error
	forget(space string) error
	find(space string, vector []float32, most int) ([]int64, error)
}

func serve(stdin io.Reader, stdout io.Writer, open func(library, dir string) (shelf, error)) error {
	from, to := io.Pipe()
	var working atomic.Bool
	go func() {
		_, err := io.Copy(to, stdin)
		if working.Load() {
			os.Exit(1) // the app is gone and nobody waits for the answer
		}
		_ = to.CloseWithError(err)
	}()
	in, out := bufio.NewReaderSize(from, maxLine), json.NewEncoder(stdout)
	var s shelf
	for {
		line, err := readLine(in)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		var q question
		if err := json.Unmarshal(line, &q); err != nil || !q.ok() || (q.Do == "open") != (s == nil) {
			return errors.New("bad question")
		}
		body := make([]byte, q.body())
		if _, err := io.ReadFull(in, body); err != nil {
			return err
		}
		working.Store(true)
		var a reply
		switch q.Do {
		case "open":
			s, err = open(q.Library, q.Dir)
		case "put":
			err = s.put(q.Space, q.IDs, unpack(body, q.Size))
		case "drop":
			err = s.drop(q.Space, q.IDs)
		case "forget":
			err = s.forget(q.Space)
		case "find":
			if v := unpack(body, q.Size); len(v) == 1 {
				a.IDs, err = s.find(q.Space, v[0], q.Most)
			}
		default:
			return errors.New("bad question")
		}
		working.Store(false)
		if err != nil {
			a = reply{Error: q.Do}
		}
		if err := out.Encode(a); err != nil {
			return err
		}
		if s == nil {
			return errors.New("not opened")
		}
	}
}

// inChroma keeps each space as a collection.
type inChroma struct {
	e      *chroma.Embedded
	spaces map[string]string // the id of a collection by its name
}

func openShelf(library, dir string) (shelf, error) {
	if err := chroma.Init(library); err != nil {
		return nil, err
	}
	e, err := chroma.NewEmbedded(chroma.WithEmbeddedPersistPath(dir))
	if err != nil {
		return nil, err
	}
	return &inChroma{e, map[string]string{}}, nil
}

// never is above any number of vectors here: the graph stays in memory and is not written, because nothing reads it again.
const never = 1_000_000

func (c *inChroma) space(name string) (string, error) {
	if id, ok := c.spaces[name]; ok {
		return id, nil
	}
	made, err := c.e.CreateCollection(chroma.EmbeddedCreateCollectionRequest{Name: name, GetOrCreate: true, Configuration: map[string]any{
		"hnsw": map[string]any{"space": "cosine", "ef_search": 200, "sync_threshold": never, "batch_size": never},
	}})
	if err != nil {
		return "", err
	}
	c.spaces[name] = made.ID
	return made.ID, nil
}

func names(ids []int64) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = strconv.FormatInt(id, 10)
	}
	return out
}

func (c *inChroma) put(space string, ids []int64, vectors [][]float32) error {
	id, err := c.space(space)
	if err != nil {
		return err
	}
	return c.e.UpsertRecords(chroma.EmbeddedUpsertRecordsRequest{CollectionID: id, IDs: names(ids), Embeddings: vectors})
}

func (c *inChroma) drop(space string, ids []int64) error {
	id, err := c.space(space)
	if err != nil {
		return err
	}
	return c.e.DeleteRecords(chroma.EmbeddedDeleteRecordsRequest{CollectionID: id, IDs: names(ids)})
}

func (c *inChroma) forget(space string) error {
	if _, ok := c.spaces[space]; !ok {
		return nil
	}
	delete(c.spaces, space)
	return c.e.DeleteCollection(chroma.EmbeddedDeleteCollectionRequest{Name: space})
}

func (c *inChroma) find(space string, vector []float32, most int) ([]int64, error) {
	id, err := c.space(space)
	if err != nil {
		return nil, err
	}
	got, err := c.e.Query(chroma.EmbeddedQueryRequest{CollectionID: id, QueryEmbeddings: [][]float32{vector}, NResults: uint32(most)})
	if err != nil || len(got.IDs) == 0 {
		return nil, err
	}
	var out []int64
	for _, name := range got.IDs[0] {
		n, err := strconv.ParseInt(name, 10, 64)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}
