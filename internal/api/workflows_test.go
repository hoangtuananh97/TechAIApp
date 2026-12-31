// Changed for TechAIApp. Original: Emree - Local AI, see NOTICE.

package api

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"localai/internal/flow"
	"localai/internal/flow/nodes"
	"localai/internal/llm"
	"localai/internal/llm/llmtest"
	"localai/internal/parsers"
)

func TestAWorkflowFromTheDialogToTheSavedFile(t *testing.T) {
	base := t.TempDir()
	d := &desktop{quit: make(chan struct{})}
	c := New(filepath.Join(base, "LocalAI"))
	c.System = d
	c.Models = &llmtest.Model{Size: 8192, Reply: func(r llm.Request) (string, error) {
		_, text, _ := strings.Cut(r.Messages[len(r.Messages)-1].Content, "TEXT:\n")
		return "Đây là bản dịch của " + text, nil
	}}
	c.Open(t.Context())
	defer c.Close()
	s := NewWorkflowService(c)
	list := s.List(t.Context())
	want := 18
	if parsers.ReadsScans() { // the workflow for ID cards needs that
		want = 19
	}
	if !list.OK || len(list.Data) != want || list.Data[0].Group == "" || list.Data[0].Source != flow.BuiltIn {
		t.Fatalf("%+v %+v", list.Data, list.Error)
	}
	for _, i := range list.Data {
		v := s.Get(t.Context(), i.ID, 0)
		if !v.OK || len(v.Data.Problems) != 0 || len(v.Data.Form) == 0 || len(v.Data.Results) == 0 {
			t.Fatalf("%s %+v %+v", i.ID, v.Data, v.Error)
		}
	}
	const id = "translate-documents"
	d.pick = filepath.Join(base, "ảnh.png")
	if err := os.WriteFile(d.pick, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if r := s.PickFiles(t.Context(), id, "files"); r.OK || r.Error.Code != "file_kind" || !strings.Contains(r.Error.Message, "loại tệp") {
		t.Fatalf("%+v", r.Error)
	}
	if r := s.PickFiles(t.Context(), id, "to"); r.OK || r.Error.Code != "workflow_node_gone" {
		t.Fatalf("%+v", r.Error)
	}
	if r := s.Start(t.Context(), id, flow.StartOptions{}); !r.OK || r.Data.Run != "" || len(r.Data.Problems) != 1 || r.Data.Problems[0].Code != "form_missing" {
		t.Fatalf("%+v %+v", r.Data, r.Error)
	}
	d.pick = filepath.Join(base, "thư.txt")
	if err := os.WriteFile(d.pick, []byte("Dear customer\n\nThank you for the order"), 0o600); err != nil {
		t.Fatal(err)
	}
	picked := s.PickFiles(t.Context(), id, "files")
	if !picked.OK || len(picked.Data) != 1 || picked.Data[0].Name != "thư.txt" {
		t.Fatalf("%+v %+v", picked.Data, picked.Error)
	}
	if r := s.ForgetFile(t.Context(), picked.Data[0].ID); !r.OK {
		t.Fatal(r.Error)
	}
	raw, _ := json.Marshal(picked.Data)
	o := flow.StartOptions{Form: map[string]json.RawMessage{"files": raw}}
	if r := s.Start(t.Context(), id, o); !r.OK || len(r.Data.Problems) != 1 || r.Data.Problems[0].Code != "file_gone" {
		t.Fatalf("%+v %+v", r.Data, r.Error)
	}
	d.events = nil
	s.PickFiles(t.Context(), id, "files")
	if n := strings.Count(strings.Join(d.events, " "), "workflow.copying"); n != 2 {
		t.Error("the page was told about the copy", n, "times")
	}
	run := s.Start(t.Context(), id, o)
	if !run.OK || run.Data.Run == "" {
		t.Fatalf("%+v %+v", run.Data, run.Error)
	}
	for end := time.Now().Add(10 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if v := s.View(t.Context(), run.Data.Run); v.OK && v.Data.State == "done" {
			break
		} else if time.Now().After(end) {
			t.Fatalf("%+v %+v", v.Data, v.Error)
		}
	}
	d.pick = filepath.Join(base, "ra")
	if err := os.Mkdir(d.pick, 0o755); err != nil {
		t.Fatal(err)
	}
	if r := s.SaveResult(t.Context(), run.Data.Run, "show", "", -1); !r.OK || len(r.Data) != 1 || r.Data[0] != "thư (vi).txt" {
		t.Fatalf("%+v %+v", r.Data, r.Error)
	}
	if b, err := os.ReadFile(filepath.Join(d.pick, "thư (vi).txt")); err != nil || !strings.HasPrefix(string(b), "Đây là bản dịch của Dear customer") {
		t.Fatal(string(b), err)
	}
	if r := s.SaveResult(t.Context(), run.Data.Run, "show", "", 5); r.OK || r.Error.Code != "workflow_result_gone" {
		t.Fatalf("%+v", r)
	}

	if r := s.Delete(t.Context(), id); r.OK || r.Error.Code != "workflow_built_in" {
		t.Fatalf("%+v", r)
	}
	name := s.Export(t.Context(), id)
	if !name.OK || name.Data != "Dịch nhiều tài liệu.workflow.json" {
		t.Fatalf("%+v %+v", name.Data, name.Error)
	}
	d.pick = filepath.Join(d.pick, name.Data)
	in := s.Import(t.Context())
	if !in.OK || in.Data.Source != flow.Imported || in.Data.Graph.ID == id || len(in.Data.Problems) != 0 {
		t.Fatalf("%+v %+v", in.Data, in.Error)
	}
	if r := s.Runs(t.Context(), in.Data.Graph.ID); !r.OK || len(r.Data) != 0 {
		t.Fatal("an import started something")
	}
	in.Data.Graph.Name = "Của tôi"
	if r := s.Save(t.Context(), *in.Data.Graph); !r.OK || r.Data.Graph.Rev != 2 {
		t.Fatalf("%+v", r.Error)
	}
	if r := s.Save(t.Context(), *in.Data.Graph); r.OK || r.Error.Code != "workflow_conflict" {
		t.Fatalf("%+v", r)
	}
	if err := os.WriteFile(d.pick, []byte(`{"format":99}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if r := s.Import(t.Context()); r.OK || r.Error.Code != "workflow_newer" {
		t.Fatalf("%+v", r)
	}
	if r := s.Copy(t.Context(), id, " Bản của tôi "); !r.OK || r.Data.Source != flow.Mine || r.Data.Graph.Name != "Bản của tôi" {
		t.Fatalf("%+v", r.Error)
	}
	// The file came from the app, so its copy can go back; what the graph says itself does not count.
	if r := s.Restore(t.Context(), in.Data.Graph.ID); !r.OK || r.Data.Base != id || r.Data.Source != flow.Imported || r.Data.Graph.Rev != 3 || r.Data.Graph.Name != "Của tôi" {
		t.Fatalf("%+v %+v", r.Data, r.Error)
	}
	if r := s.Restore(t.Context(), id); r.OK || r.Error.Code != "workflow_original" || !strings.Contains(r.Error.Message, "bản gốc") {
		t.Fatalf("%+v", r)
	}
	if err := os.WriteFile(d.pick, []byte(`{"format":1,"id":"x","rev":1,"name":"Lạ","nodes":[],"edges":[],"base":"https://example.com/x.json"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if r := s.Import(t.Context()); !r.OK || r.Data.Base != "" {
		t.Fatalf("%+v %+v", r.Data, r.Error)
	} else if r := s.Restore(t.Context(), r.Data.Graph.ID); r.OK || r.Error.Code != "workflow_no_origin" {
		t.Fatalf("%+v", r)
	}
	if r := s.Create(t.Context(), "Trống"); !r.OK || len(r.Data.Problems) != 1 || r.Data.Problems[0].Code != "empty" {
		t.Fatalf("%+v %+v", r.Data, r.Error)
	}
}

func TestARecordingWithoutASpeechEngine(t *testing.T) {
	d := &desktop{pick: filepath.Join(t.TempDir(), "hop.wav")}
	if err := os.WriteFile(d.pick, append([]byte("RIFF\x2c\x00\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00\x80\x3e\x00\x00\x00\x7d\x00\x00\x02\x00\x10\x00data\x40\x1f\x00\x00"), make([]byte, 8000)...), 0o600); err != nil {
		t.Fatal(err)
	}
	c := New(filepath.Join(t.TempDir(), "LocalAI"))
	c.System, c.Models = d, &llmtest.Model{Size: 8192}
	c.Open(t.Context())
	defer c.Close()
	s := NewWorkflowService(c)
	f := s.PickFiles(t.Context(), "meeting-minutes", "media")
	if !f.OK {
		t.Fatal(f.Error)
	}
	raw, _ := json.Marshal(f.Data[0])
	run := s.Start(t.Context(), "meeting-minutes", flow.StartOptions{Form: map[string]json.RawMessage{"media": raw}})
	if !run.OK || run.Data.Run == "" {
		t.Fatalf("%+v %+v", run.Data, run.Error)
	}
	for end := time.Now().Add(10 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		v := s.View(t.Context(), run.Data.Run)
		if v.OK && v.Data.State == "failed" {
			if v.Data.Code != "no_engine" || v.Data.Message == "" {
				t.Fatalf("%+v", v.Data)
			}
			break
		} else if time.Now().After(end) {
			t.Fatalf("%+v %+v", v.Data, v.Error)
		}
	}
}

func TestAFolderIsPicked(t *testing.T) {
	base := t.TempDir()
	d := &desktop{}
	c := New(filepath.Join(base, "LocalAI"))
	c.System, c.Models = d, &llmtest.Model{Size: 8192}
	c.Open(t.Context())
	defer c.Close()
	s := NewWorkflowService(c)
	v := s.Create(t.Context(), "Ảnh")
	if !v.OK {
		t.Fatal(v.Error)
	}
	g := *v.Data.Graph
	params := func(folder string) map[string]json.RawMessage {
		return map[string]json.RawMessage{"types": json.RawMessage(`["picture"]`), "folder": json.RawMessage(folder), "max": json.RawMessage(`2`), "max_mb": json.RawMessage(`1`)}
	}
	g.Nodes = []flow.Node{{ID: "on", Type: "in.files@1", Params: params(`true`)}, {ID: "off", Type: "in.files@1", Params: params(`false`)}, {ID: "one", Type: "in.file@1"}}
	if r := s.Save(t.Context(), g); !r.OK {
		t.Fatal(r.Error)
	}
	folder := func(sizes map[string]int) string {
		dir := t.TempDir()
		for name, size := range sizes {
			if err := os.WriteFile(filepath.Join(dir, name), make([]byte, size), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		return dir
	}

	d.pick = folder(map[string]int{"a.jpg": 1, "b.HEIC": 1})
	r := s.PickFolderFiles(t.Context(), g.ID, "on")
	if !r.OK || r.Data == nil || len(r.Data.Files) != 1 || r.Data.Files[0].Name != "a.jpg" || !slices.Equal(r.Data.Skipped, []string{"b.HEIC"}) {
		t.Fatalf("%+v %+v", r.Data, r.Error)
	}
	if n := strings.Count(strings.Join(d.events, " "), "workflow.copying"); n != 2 {
		t.Error("the page was told about the copy", n, "times")
	}
	// What is too large is left out too, and does not count against the most.
	d.pick = folder(map[string]int{"10.jpg": 1, "2.jpg": 1, "3.jpg": 1<<20 + 1, "b.HEIC": 1})
	if r := s.PickFolderFiles(t.Context(), g.ID, "on"); !r.OK || len(r.Data.Files) != 2 || r.Data.Files[0].Name != "2.jpg" || r.Data.Files[1].Name != "10.jpg" || !slices.Equal(r.Data.Skipped, []string{"3.jpg", "b.HEIC"}) {
		t.Fatalf("%+v %+v", r.Data, r.Error)
	}
	d.events, d.pick = nil, folder(map[string]int{"a.jpg": 1, "b.jpg": 1, "c.jpg": 1})
	if r := s.PickFolderFiles(t.Context(), g.ID, "on"); r.OK || r.Error.Code != "files_many" || !strings.Contains(r.Error.Message, "2") || len(d.events) != 0 {
		t.Fatalf("%+v %+v %v", r.Data, r.Error, d.events)
	}
	d.pick = folder(map[string]int{"b.HEIC": 1})
	if r := s.PickFolderFiles(t.Context(), g.ID, "on"); !r.OK || r.Data == nil || r.Data.Files == nil || len(r.Data.Files) != 0 || len(r.Data.Skipped) != 1 {
		t.Fatalf("%+v %+v", r.Data, r.Error)
	}
	d.pick = folder(nil)
	if r := s.PickFolderFiles(t.Context(), g.ID, "on"); !r.OK || r.Data == nil || r.Data.Files == nil || r.Data.Skipped == nil {
		t.Fatalf("%+v %+v", r.Data, r.Error)
	}
	d.pick = ""
	if r := s.PickFolderFiles(t.Context(), g.ID, "on"); !r.OK || r.Data != nil {
		t.Fatalf("%+v %+v", r.Data, r.Error)
	}
	for _, node := range []string{"off", "one", "none"} {
		if r := s.PickFolderFiles(t.Context(), g.ID, node); r.OK || r.Error.Code != "workflow_node_gone" {
			t.Fatalf("%s %+v %+v", node, r.Data, r.Error)
		}
	}
}

// pictures is a service whose workflow shows the pictures of a folder. Its data is in the folder that comes back.
func pictures(t *testing.T, d *desktop) (s *WorkflowService, id, data string) {
	t.Helper()
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("a file cannot be closed to reading here")
	}
	data = filepath.Join(t.TempDir(), "LocalAI")
	c := New(data)
	c.System, c.Models = d, &llmtest.Model{Size: 8192}
	c.Open(t.Context())
	t.Cleanup(c.Close)
	s = NewWorkflowService(c)
	v := s.Create(t.Context(), "Ảnh")
	if !v.OK {
		t.Fatal(v.Error)
	}
	g := *v.Data.Graph
	g.Nodes = []flow.Node{{ID: "on", Type: "in.files@1", Params: map[string]json.RawMessage{"types": json.RawMessage(`["picture"]`), "folder": json.RawMessage(`true`)}}, {ID: "show", Type: "out.show@1"}}
	g.Edges = []flow.Edge{{From: "on", Out: "f", To: "show", In: "v"}}
	if r := s.Save(t.Context(), g); !r.OK {
		t.Fatal(r.Error)
	}
	return s, g.ID, data
}

// put writes a picture into the folder that is picked next.
func (d *desktop) put(t *testing.T, name, content string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(d.pick, name), []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

// copies counts the files with the content.
func copies(t *testing.T, data, content string) (n int) {
	t.Helper()
	err := filepath.WalkDir(data, func(path string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		b, err := os.ReadFile(path)
		if string(b) == content {
			n++
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestAFolderWithAFileThatCannotBeOpened(t *testing.T) {
	d := &desktop{pick: t.TempDir()}
	s, id, data := pictures(t, d)
	const first = "the first picture of the folder"
	d.put(t, "1.jpg", first, 0o600)
	d.put(t, "2.jpg", "x", 0)
	if r := s.PickFolderFiles(t.Context(), id, "on"); r.OK || r.Data != nil {
		t.Fatalf("%+v %+v", r.Data, r.Error)
	}
	if !slices.Contains(d.events, "workflow.copying") {
		t.Fatal("the first file was never copied")
	}
	if n := copies(t, data, first); n != 0 {
		t.Error(n, "copies are left")
	}
}

func TestAPickThatFailsKeepsWhatWasChosenBefore(t *testing.T) {
	d := &desktop{pick: t.TempDir()}
	s, id, data := pictures(t, d)
	const before, added = "chosen before", "added to the folder later"
	d.put(t, "1.jpg", before, 0o600)
	r := s.PickFolderFiles(t.Context(), id, "on")
	if !r.OK || len(r.Data.Files) != 1 {
		t.Fatalf("%+v %+v", r.Data, r.Error)
	}
	d.put(t, "2.jpg", added, 0o600)
	d.put(t, "3.jpg", added, 0o600)
	d.put(t, "4.jpg", "x", 0)
	if r := s.PickFolderFiles(t.Context(), id, "on"); r.OK {
		t.Fatalf("%+v", r.Data)
	}
	if n := copies(t, data, before); n != 1 {
		t.Error(n, "copies of what was chosen before")
	}
	if n := copies(t, data, added); n != 0 {
		t.Error(n, "copies of what the failed pick brought in")
	}
	form, err := json.Marshal(r.Data.Files)
	if err != nil {
		t.Fatal(err)
	}
	run := s.Start(t.Context(), id, flow.StartOptions{Form: map[string]json.RawMessage{"on": form}})
	if !run.OK || run.Data.Run == "" {
		t.Fatalf("%+v %+v", run.Data, run.Error)
	}
	for end := time.Now().Add(10 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		v := s.View(t.Context(), run.Data.Run)
		if v.OK && v.Data.State == "done" {
			break
		}
		if !v.OK || v.Data.State == "failed" || time.Now().After(end) {
			t.Fatalf("%+v %+v", v.Data, v.Error)
		}
	}
}

func TestAWorkflowThatReadsCardsNeedsAReader(t *testing.T) {
	all, err := nodes.Ready()
	if err != nil {
		t.Fatal(err)
	}
	cards := func(w *flow.Workflow) bool {
		return slices.ContainsFunc(w.Nodes, func(n flow.Node) bool { return strings.HasPrefix(n.Type, "id.read@") })
	}
	if !slices.ContainsFunc(all, cards) {
		t.Fatal("no workflow reads cards")
	}
	if got := offered(all, true); !slices.Equal(got, all) {
		t.Error(len(got), "workflows with a reader")
	}
	if got := offered(all, false); !slices.Equal(got, slices.DeleteFunc(slices.Clone(all), cards)) {
		t.Error(len(got), "workflows without a reader")
	}
}

// Where the system does not read words in pictures, nothing of the ID cards is shown: no step and no workflow.
func TestIDCardsAreShownOnlyWhereTheyCanBeRead(t *testing.T) {
	c := New(filepath.Join(t.TempDir(), "LocalAI"))
	c.System, c.Models = &desktop{}, &llmtest.Model{Size: 8192}
	c.Open(t.Context())
	defer c.Close()
	s := NewWorkflowService(c)
	for _, id := range []string{"id.read", "id.table"} {
		if got := slices.ContainsFunc(s.ListNodes().Data, func(m flow.Manifest) bool { return strings.HasPrefix(m.Type, id) }); got != parsers.ReadsScans() {
			t.Error(id, "is shown:", got)
		}
	}
	if got := slices.ContainsFunc(s.List(t.Context()).Data, func(w flow.Info) bool { return w.ID == "id-cards-to-table" }); got != parsers.ReadsScans() {
		t.Error("the workflow is shown:", got)
	}
}
