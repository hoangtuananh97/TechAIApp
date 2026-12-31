package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"localai/internal/catalogue"
	"localai/internal/llm"
	"localai/internal/storage"
)

// meaningEngine plays llama-server with a model that knows two themes.
func meaningEngine() {
	if os.Args[1] == "--list-devices" {
		fmt.Println("Available devices:")
		return
	}
	time.AfterFunc(time.Minute, func() { os.Exit(9) }) // whatever a test does wrong, nothing stays behind
	arg := func(name string) string { return os.Args[slices.Index(os.Args, name)+1] }
	if !slices.Contains(os.Args, "--embeddings") {
		os.Exit(1)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, `{"status":"ok"}`) })
	mux.HandleFunc("GET /props", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `{"model_alias":%q,"default_generation_settings":{"n_ctx":%s}}`, os.Getenv("LLAMA_ARG_ALIAS"), arg("--ctx-size"))
	})
	mux.HandleFunc("POST /v1/embeddings", func(w http.ResponseWriter, r *http.Request) {
		var q struct{ Input []string }
		_ = json.NewDecoder(r.Body).Decode(&q)
		type item struct {
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		}
		var data []item
		for i, text := range q.Input {
			v := []float32{0.1, 0.1, 0}
			for _, word := range []string{"nghỉ phép", "vắng mặt"} {
				v[0] += float32(strings.Count(strings.ToLower(text), word))
			}
			for _, word := range []string{"giao hàng", "vận chuyển"} {
				v[1] += float32(strings.Count(strings.ToLower(text), word))
			}
			if !strings.HasPrefix(text, "query: ") && !strings.HasPrefix(text, "passage: ") {
				v = []float32{0, 0, 1} // it was not asked the way this model wants
			}
			data = append(data, item{i, v})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	})
	_ = http.ListenAndServe(arg("--host")+":"+arg("--port"), mux)
}

// quiet leaves the events out, which come from the background here, but counts one kind.
type quiet struct {
	*desktop
	told atomic.Int32
}

func (q *quiet) Emit(name string, _ any) {
	if name == "knowledge.meaning" {
		q.told.Add(1)
	}
}

// Everything between a document and an answer, with the real library: LOCALAI_VECTORS is its folder. Only the engine and the model are played.
func TestDocumentsAreFoundByTheirMeaning(t *testing.T) {
	library := os.Getenv("LOCALAI_VECTORS")
	if library == "" {
		t.Skip("LOCALAI_VECTORS is not set")
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	base := t.TempDir()
	home := filepath.Join(base, "data")
	d := &quiet{desktop: &desktop{quit: make(chan struct{})}}
	c := New(home)
	c.System, c.Engine, c.Vectors = d, self, library
	c.Open(t.Context())
	defer c.Close()
	s := NewKnowledgeService(c)
	set := s.Create(t.Context(), "Nội quy", "").Data
	for name, text := range map[string]string{"phep.txt": "Nhân viên được nghỉ phép 12 ngày.", "kho.txt": "Đơn DH-0042 vận chuyển trong ngày."} {
		d.pick = filepath.Join(base, name)
		if err := os.WriteFile(d.pick, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if r := s.AddFiles(t.Context(), set.ID); !r.OK {
			t.Fatalf("%+v", r.Error)
		}
	}
	if m := s.Meaning(t.Context()); !m.OK || !m.Data.Available || !m.Data.On || m.Data.Model != "" || len(m.Data.Sets) != 0 {
		t.Fatalf("without a model: %+v %+v", m.Data, m.Error)
	}

	md := c.list().Find("multilingual-e5-small-q8") // it arrives, without its content
	placeModel(t, c.store, md)
	c.preparer.Load().Wake()
	for i := 0; ; i++ {
		m := s.Meaning(t.Context())
		if m.OK && len(m.Data.Sets) == 1 && m.Data.Sets[0].Ready == 2 && !m.Data.Working {
			break
		}
		if i > 400 {
			t.Fatalf("%+v %+v", m.Data, m.Error)
		}
		time.Sleep(25 * time.Millisecond)
	}
	if d.told.Load() == 0 {
		t.Error("the page was told nothing")
	}
	first := func(question string) string {
		t.Helper()
		ids := c.library.Near(t.Context(), []string{set.ID}, question, 5)
		if len(ids) != 2 {
			t.Fatal(question, "found", ids)
		}
		var text string
		if err := c.store.DB.QueryRow(`SELECT text FROM knowledge_piece JOIN knowledge_vector v ON v.piece_id = knowledge_piece.id WHERE v.id = ?`, ids[0]).Scan(&text); err != nil {
			t.Fatal(err)
		}
		return text
	}
	if got := first("Vắng mặt mấy hôm?"); !strings.HasPrefix(got, "Nhân viên") {
		t.Error(got)
	}
	if got := first("Bao giờ giao hàng?"); !strings.HasPrefix(got, "Đơn") {
		t.Error(got)
	}
	if _, err := storage.Sizes(home); err != nil {
		t.Error(err)
	}
	models := NewModelsService(c)
	if r := models.Remove(t.Context(), md.ID); !r.OK {
		t.Fatalf("%+v", r.Error)
	}
	if m := s.Meaning(t.Context()); m.Data.Model != "" || c.library.Near(t.Context(), []string{set.ID}, "Vắng mặt?", 5) != nil {
		t.Errorf("after the model was removed: %+v", m.Data)
	}
	if r := NewPrivacyService(c).DeleteAllData(); !r.OK || len(r.Data.Failed)+len(r.Data.Kept) > 0 {
		t.Errorf("%+v %+v", r.Data, r.Error)
	}
	if left, _ := os.ReadDir(home); len(left) > 0 {
		t.Error("left behind:", left)
	}
}

func placeModel(t *testing.T, store *storage.Store, md *catalogue.Model) {
	t.Helper()
	if !slices.Contains(md.Roles, string(llm.Embed)) {
		t.Fatal(md.ID)
	}
	f := md.Files[0]
	rel := md.ID + "/" + f.Name
	p := filepath.Join(store.Dir, "models", filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(p, f.Size); err != nil { // no room is taken on most disks
		t.Fatal(err)
	}
	if _, err := store.DB.Exec(`INSERT INTO installed_model (model_id, file, path, sha256, size, installed_at, source) VALUES (?, ?, ?, ?, ?, 0, 'download')`, md.ID, f.Name, rel, f.SHA256, f.Size); err != nil {
		t.Fatal(err)
	}
}
