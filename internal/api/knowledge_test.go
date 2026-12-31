// Changed for TechAIApp. Original: Emree - Local AI, see NOTICE.

package api

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"localai/internal/bots"
	"localai/internal/llm"
	"localai/internal/llm/llmtest"
	"localai/internal/workflows/chat"
)

func TestAsksADocumentThroughTheContract(t *testing.T) {
	base := t.TempDir()
	d := &desktop{}
	c := New(filepath.Join(base, "data"))
	c.System = d
	c.Models = &llmtest.Model{Size: 8192, Reply: func(llm.Request) (string, error) { return "Giao trước 17 giờ [1].", nil }}
	c.Open(t.Context())
	defer c.Close()
	s := NewKnowledgeService(c)
	if r := s.Create(t.Context(), " ", ""); r.OK || r.Error.Code != "knowledge_name" {
		t.Fatalf("%+v", r.Error)
	}
	set := s.Create(t.Context(), "Kho", "").Data
	if r := s.AddFiles(t.Context(), set.ID); !r.OK || r.Data != nil {
		t.Fatalf("cancelling gave %+v", r)
	}
	d.pick = filepath.Join(base, "quy trình.txt")
	if err := os.WriteFile(d.pick, []byte("Đơn trong nội thành giao trước 17 giờ."), 0o600); err != nil {
		t.Fatal(err)
	}
	if r := s.AddFiles(t.Context(), set.ID); !r.OK || len(r.Data.Sources) != 1 || r.Data.Sources[0].Pieces != 1 {
		t.Fatalf("%+v %+v", r.Data, r.Error)
	}
	if r := s.AddFiles(t.Context(), set.ID); !r.OK || !slices.Equal(r.Data.Known, []string{"quy trình.txt"}) {
		t.Fatalf("%+v %+v", r.Data, r.Error)
	}
	r := s.Ask(t.Context(), set.ID, "Giao noi thanh truoc may gio?")
	if !r.OK || !r.Data.Reply.Found || r.Data.Reply.Text != "Giao trước 17 giờ. [1]" && !strings.HasPrefix(r.Data.Reply.Text, "Giao trước 17 giờ") {
		t.Fatalf("%+v %+v", r.Data, r.Error)
	}
	if o := s.Open(t.Context(), r.Data.Reply.Sources[0].Source); !o.OK || d.opened != d.pick {
		t.Fatalf("%+v %q", o.Error, d.opened)
	}
	if kept := s.Answers(t.Context(), set.ID); !kept.OK || len(kept.Data) != 1 || kept.Data[0].ID != r.Data.ID || kept.Data[0].Question != "Giao noi thanh truoc may gio?" {
		t.Fatalf("%+v %+v", kept.Data, kept.Error)
	}
	if gone := s.Forget(t.Context(), r.Data.ID); !gone.OK || len(s.Answers(t.Context(), set.ID).Data) != 0 {
		t.Fatalf("%+v", gone.Error)
	}
	broken := filepath.Join(base, "hỏng.docx")
	if err := os.WriteFile(broken, []byte("not a zip"), 0o600); err != nil {
		t.Fatal(err)
	}
	d.pick = broken
	if r := s.AddFiles(t.Context(), set.ID); !r.OK || r.Data.Sources[0].Reason == "" {
		t.Fatalf("%+v %+v", r.Data, r.Error)
	}
	if !slices.Contains(d.events, "knowledge.adding") || !slices.Contains(d.events, "knowledge.changed") {
		t.Error(d.events)
	}
}

func TestAnAssistantAnswersFromItsSets(t *testing.T) {
	base := t.TempDir()
	d := &desktop{pick: filepath.Join(base, "nội quy.txt")}
	if err := os.WriteFile(d.pick, []byte("Nhân viên chính thức được nghỉ 12 ngày phép mỗi năm."), 0o600); err != nil {
		t.Fatal(err)
	}
	model := &llmtest.Model{Size: 8192, Reply: func(llm.Request) (string, error) { return "Bạn được nghỉ 12 ngày mỗi năm [1].", nil }}
	c := New(filepath.Join(base, "data"))
	c.System, c.Models = d, model
	c.Open(t.Context())
	defer c.Close()
	s, b := NewKnowledgeService(c), NewBotsService(c)
	set := s.Create(t.Context(), "Nhân sự", "").Data
	other := s.Create(t.Context(), "Việc khác", "").Data
	if r := s.AddFiles(t.Context(), set.ID); !r.OK {
		t.Fatal(r.Error)
	}
	saved := b.SaveBot(t.Context(), bots.Bot{Character: bots.Character{Name: "Lan", Avatar: "assistant"}, Access: bots.None, Sets: []string{set.ID}})
	if !saved.OK || !slices.Equal(saved.Data.Sets, []string{set.ID}) {
		t.Fatalf("%+v %+v", saved.Data, saved.Error)
	}
	ask := func(bot bots.Bot) chat.Message {
		t.Helper()
		r := b.TryBot(t.Context(), "try", bot, []chat.Turn{{Role: "user", Text: "Nhân viên được nghỉ mấy ngày phép?"}})
		if !r.OK {
			t.Fatal(r.Error)
		}
		return r.Data
	}
	got := ask(saved.Data)
	if len(got.Sources) != 1 || got.Sources[0].Piece == nil || got.Sources[0].Piece.Name != "nội quy.txt" || got.Code != "" {
		t.Errorf("%+v", got)
	}
	if o := s.Open(t.Context(), got.Sources[0].Piece.Document); !o.OK || d.opened != d.pick {
		t.Errorf("%+v %q", o.Error, d.opened)
	}
	if system := model.Asked[0].Messages[0].Content; !strings.Contains(system, "“Nhân sự”") || strings.Contains(system, "Việc khác") {
		t.Error(system)
	}
	bot := saved.Data
	bot.Sets = []string{other.ID}
	if got := ask(bot); len(got.Sources) != 0 || got.Code != chat.NotCited || strings.Contains(got.Text, "[1]") {
		t.Errorf("it saw a set it was not given: %+v", got)
	}
	d.events = nil
	if r := s.Delete(t.Context(), set.ID); !r.OK || !slices.Contains(d.events, "bots.changed") {
		t.Error(r.Error, d.events)
	}
	if got := ask(saved.Data); len(got.Steps) != 0 || got.Code != "" {
		t.Errorf("the set is gone: %+v", got)
	}
}

func TestDocumentsOfAnEarlierVersionAreRenewedWhenTheAppOpens(t *testing.T) {
	base := t.TempDir()
	d := &desktop{pick: filepath.Join(base, "nội quy.md")}
	if err := os.WriteFile(d.pick, []byte("# Chi nhánh Đà Nẵng\n## Giờ mở cửa\nMở từ 9 giờ."), 0o600); err != nil {
		t.Fatal(err)
	}
	open := func() (*Core, *KnowledgeService) {
		c := New(filepath.Join(base, "data"))
		c.System = d
		c.Open(t.Context())
		return c, NewKnowledgeService(c)
	}
	c, s := open()
	set := s.Create(t.Context(), "Nhân sự", "").Data
	if r := s.AddFiles(t.Context(), set.ID); !r.OK {
		t.Fatal(r.Error)
	}
	if _, err := c.store.DB.Exec(`UPDATE knowledge_source SET stale = 1; UPDATE knowledge_piece SET place = 'Giờ mở cửa'`); err != nil {
		t.Fatal(err)
	}
	c.Close()
	c, s = open()
	defer c.Close()
	for i := 0; ; i++ {
		if hits := s.Search(t.Context(), set.ID, "mở cửa"); hits.OK && len(hits.Data) == 1 && hits.Data[0].Place == "Chi nhánh Đà Nẵng › Giờ mở cửa" {
			break
		} else if i > 500 {
			t.Fatalf("%+v %+v", hits.Data, hits.Error)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// Of many files one may be on a disk that is gone, and the others are read all the same.
func TestAFileThatCannotBeOpenedDoesNotStopTheOthers(t *testing.T) {
	base := t.TempDir()
	d := &desktop{}
	c := New(filepath.Join(base, "data"))
	c.System = d
	c.Open(t.Context())
	defer c.Close()
	s := NewKnowledgeService(c)
	set := s.Create(t.Context(), "Kho", "").Data
	for _, name := range []string{"a.txt", "c.txt"} {
		if err := os.WriteFile(filepath.Join(base, name), []byte("Nội dung "+name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	d.picks = []string{filepath.Join(base, "a.txt"), filepath.Join(base, "b.txt"), filepath.Join(base, "c.txt")}
	r := s.AddFiles(t.Context(), set.ID)
	if !r.OK || len(r.Data.Sources) != 3 || r.Data.Sources[1].Error == "" || r.Data.Sources[1].ID != "" || r.Data.Sources[2].Pieces != 1 {
		t.Fatalf("%+v %+v", r.Data, r.Error)
	}
	if list := s.Sources(t.Context(), set.ID).Data; len(list) != 2 {
		t.Errorf("%+v", list)
	}
}

func TestALongWebPageIsReadToItsEnd(t *testing.T) {
	base := t.TempDir()
	d := &desktop{pick: filepath.Join(base, "a.html")}
	c := New(filepath.Join(base, "data"))
	c.System = d
	c.Open(t.Context())
	defer c.Close()
	page := "<h1>Hợp đồng</h1>" + strings.Repeat("<p>Bên thuê thanh toán trước ngày 5 hằng tháng, trừ khi hai bên có thoả thuận khác.</p>", 4000) + "<p>Phụ lục cuối cùng</p>"
	if err := os.WriteFile(d.pick, []byte(page), 0o600); err != nil {
		t.Fatal(err)
	}
	s := NewKnowledgeService(c)
	set := s.Create(t.Context(), "Kho", "").Data
	if r := s.AddFiles(t.Context(), set.ID); !r.OK || r.Data.Sources[0].Error != "" {
		t.Fatalf("%+v %+v", r.Data, r.Error)
	}
	if hits := s.Search(t.Context(), set.ID, "phụ lục").Data; len(hits) != 1 {
		t.Errorf("%+v", hits)
	}
}
