// Changed for TechAIApp. Original: Emree - Local AI, see NOTICE.

package api

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"time"

	"localai/internal/files"
	"localai/internal/knowledge"
	"localai/internal/lang"
	"localai/internal/parsers"
)

// KnowledgeService keeps sets of documents and answers questions about them.
// Events: knowledge.adding before each document that is read, knowledge.changed when a set or its documents are other ones.
type KnowledgeService struct{ core *Core }

func NewKnowledgeService(c *Core) *KnowledgeService { return &KnowledgeService{c} }

// KnowledgeAdding says which document is being read. File counts from 1 to Files.
type KnowledgeAdding struct {
	Set   string `json:"set"`
	Name  string `json:"name"`
	File  int    `json:"file"`
	Files int    `json:"files"`
}

const piecesOfAPage = 3 // about 2500 letters

// Added is what became of the chosen documents.
type Added struct {
	Sources []knowledge.Source `json:"sources"` // also those that could not be read, with the reason. One without an ID could not even be opened and is not in the set
	Known   []string           `json:"known"`   // names of those that were in the set already
}

func (c *Core) openKnowledge() error {
	worker, err := c.newWorker()
	if err != nil {
		return err
	}
	worker.Limits.HTML, worker.Limits.AllRows = worker.Limits.Text, true // others get a long web page or table cut for a model; here it is looked through piece by piece
	c.library = knowledge.New(c.store.DB, worker)
	c.library.Limits = func() knowledge.Limits {
		return knowledge.Limits{
			File: int64(c.settings.Int("knowledge.file_mb")) << 20, Sources: c.settings.Int("knowledge.documents"), Pieces: c.settings.Int("knowledge.document_pieces"),
			SetPieces: c.settings.Int("knowledge.set_pieces"), Vectors: c.settings.Int("knowledge.vectors"),
		}
	}
	if err := c.openMeaning(); err != nil {
		return err
	}
	c.renewKnowledge()
	return nil
}

// renewKnowledge brings documents up to date that an earlier version of the app read. It goes on in the background until renewing is called.
func (c *Core) renewKnowledge() {
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan struct{})
	c.renewing = func() { stop(); <-done }
	go func() {
		defer close(done)
		err := c.library.Renew(ctx, picked, func(set string) {
			c.preparer.Load().Wake()
			c.emit("knowledge.changed", map[string]string{"set": set})
		})
		if err != nil && ctx.Err() == nil {
			c.log.Fail("knowledge.not_renewed")
		}
	}()
}

func moved[T any](c *Core, set string, r Result[T]) Result[T] {
	if r.OK {
		c.preparer.Load().Wake() // a document that left makes room for others
		c.emit("knowledge.changed", map[string]string{"set": set})
	}
	return r
}

// List returns the sets, the one changed last first.
func (s *KnowledgeService) List(ctx context.Context) Result[[]knowledge.Set] {
	return with(s.core, "List", func() ([]knowledge.Set, error) { return s.core.library.List(ctx) })
}

// Create makes an empty set.
func (s *KnowledgeService) Create(ctx context.Context, name, about string) Result[knowledge.Set] {
	return moved(s.core, "", with(s.core, "Create", func() (knowledge.Set, error) { return s.core.library.Create(ctx, name, about) }))
}

// Rename changes the name and what a set is for.
func (s *KnowledgeService) Rename(ctx context.Context, set, name, about string) Result[bool] {
	return moved(s.core, set, with(s.core, "Rename", func() (bool, error) { return true, s.core.library.Rename(ctx, set, name, about) }))
}

// Delete forgets a set. The documents stay where they are.
func (s *KnowledgeService) Delete(ctx context.Context, set string) Result[bool] {
	// Assistants that used it have one set less now.
	return changed(s.core, moved(s.core, set, with(s.core, "Delete", func() (bool, error) { return true, s.core.library.Delete(ctx, set) })))
}

// Sources returns the documents of a set.
func (s *KnowledgeService) Sources(ctx context.Context, set string) Result[[]knowledge.Source] {
	return with(s.core, "Sources", func() ([]knowledge.Source, error) {
		list, err := s.core.library.Sources(ctx, set)
		for i := range list {
			s.core.explain(&list[i])
		}
		return list, err
	})
}

// explain says in words why a document could not be read.
func (c *Core) explain(s *knowledge.Source) {
	switch s.Error {
	case "":
	case parsers.CodeFormat:
		s.Reason = lang.T("App chưa đọc được loại tệp này.")
	case parsers.CodeTooBig:
		s.Reason = lang.T("Tệp này lớn hơn %d MB. Bạn tách nhỏ hoặc nén lại rồi thêm nhé.", c.settings.Int("knowledge.file_mb"))
	case parsers.CodeBlocks:
		s.Reason = lang.T("Tài liệu này dài quá, app chỉ nhận khoảng %d trang chữ. Bạn tách nhỏ rồi thêm nhé.", c.settings.Int("knowledge.document_pieces")/piecesOfAPage)
	case knowledge.CodeSetFull:
		s.Reason = lang.T("Bộ này không còn đủ chỗ cho tài liệu này. Bạn tạo thêm một bộ khác nhé.")
	default:
		s.Reason = failure(&parsers.Error{Code: s.Error}).Message
	}
}

// AddFiles opens the system's dialog and reads the chosen documents, one after the other. Data is nil when the person cancelled.
func (s *KnowledgeService) AddFiles(ctx context.Context, set string) Result[*Added] {
	c := s.core
	var paths []string
	var err error
	if c.problem() == nil {
		endings := "*.docx;*.pdf;*.xlsx;*.xlsm;*.csv;*.tsv;*.html;*.htm;*.txt;*.md"
		if c.models.Reads(ctx) {
			endings += ";*.png;*.jpg;*.jpeg;*.webp"
		}
		paths, err = c.System.PickFiles(lang.T("Chọn tài liệu"), lang.T("Tài liệu"), endings)
	}
	return with(c, "AddFiles", func() (*Added, error) {
		if err != nil || len(paths) == 0 {
			return nil, err
		}
		ctx, stop := c.whileListening(ctx) // reading scans takes long, and closing the app must not wait for it
		defer stop()
		out := &Added{Sources: []knowledge.Source{}, Known: []string{}}
		defer c.emit("knowledge.changed", map[string]string{"set": set})
		for i, p := range paths {
			name := filepath.Base(p)
			c.emit("knowledge.adding", KnowledgeAdding{set, name, i + 1, len(paths)})
			body, err := picked(p, c.library.Limits().File)
			if err != nil { // the others are read all the same
				why := failure(err)
				out.Sources = append(out.Sources, knowledge.Source{Name: name, Error: why.Code, Reason: why.Message})
				continue
			}
			one, err := c.library.Add(ctx, set, name, p, body)
			switch {
			case errors.Is(err, knowledge.ErrTwice):
				out.Known = append(out.Known, name)
			case err != nil:
				return out, err
			default:
				c.explain(&one)
				out.Sources = append(out.Sources, one)
				c.preparer.Load().Wake()
			}
		}
		return out, nil
	})
}

// picked reads a file that comes from the system's dialog. A byte more than allowed is kept, so that the reader can say that it is too big.
func picked(path string, most int64) ([]byte, error) {
	f, err := files.OpenPicked(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	body, err := io.ReadAll(io.LimitReader(f, most+1))
	if err != nil {
		return nil, files.ErrUnavailable
	}
	return body, nil
}

// Drop takes a document out of its set.
func (s *KnowledgeService) Drop(ctx context.Context, set, source string) Result[bool] {
	return moved(s.core, set, with(s.core, "Drop", func() (bool, error) { return true, s.core.library.Drop(ctx, source) }))
}

// Open shows a document in the program the person uses for it.
func (s *KnowledgeService) Open(ctx context.Context, source string) Result[bool] {
	return with(s.core, "Open", func() (bool, error) {
		p, err := s.core.library.Path(ctx, source)
		if err != nil {
			return false, err
		}
		f, err := files.OpenPicked(p) // it may have been moved, and must still be a plain file
		if err != nil {
			return false, err
		}
		_ = f.Close()
		return true, s.core.System.OpenFile(p)
	})
}

// Search finds places in the documents by their words, with or without accents.
func (s *KnowledgeService) Search(ctx context.Context, set, text string) Result[[]knowledge.Hit] {
	return with(s.core, "Search", func() ([]knowledge.Hit, error) { return s.core.library.Search(ctx, set, text, 20) })
}

// Ask answers a question from the documents only, and keeps the answer. It ends early when the page cancels the call.
func (s *KnowledgeService) Ask(ctx context.Context, set, question string) Result[knowledge.Answer] {
	return with(s.core, "Ask", func() (knowledge.Answer, error) {
		ctx, stop := s.core.whileListening(ctx)
		defer stop()
		question = strings.TrimSpace(question)
		a := knowledge.Answer{Question: question, CreatedAt: time.Now()}
		var err error
		if a.Reply, err = s.core.library.Ask(ctx, s.core.first(), set, question); err != nil || ctx.Err() != nil {
			return a, errors.Join(err, ctx.Err())
		}
		if a.ID, err = s.core.library.Keep(ctx, set, question, a.Reply); err != nil {
			s.core.log.Fail("knowledge.not_kept") // the person has the answer all the same
		}
		return a, nil
	})
}

// Answers returns what was asked in a set before, the newest first.
func (s *KnowledgeService) Answers(ctx context.Context, set string) Result[[]knowledge.Answer] {
	return with(s.core, "Answers", func() ([]knowledge.Answer, error) { return s.core.library.Answers(ctx, set) })
}

// Forget deletes one answer.
func (s *KnowledgeService) Forget(ctx context.Context, answer int64) Result[bool] {
	return with(s.core, "Forget", func() (bool, error) {
		err := s.core.library.Forget(ctx, answer)
		return err == nil, err
	})
}

// ForgetAll deletes every answer of a set. The set and its documents stay.
func (s *KnowledgeService) ForgetAll(ctx context.Context, set string) Result[bool] {
	return with(s.core, "ForgetAll", func() (bool, error) {
		err := s.core.library.ForgetAll(ctx, set)
		return err == nil, err
	})
}
