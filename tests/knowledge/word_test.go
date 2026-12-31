package knowledge_test

import (
	"os"
	"testing"

	"localai/internal/knowledge"
	"localai/internal/parsers"
)

// TestMain is also the process that reads files, as the app starts one of itself.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "worker" {
		if parsers.RunWorker(os.Stdin, os.Stdout) != nil {
			os.Exit(1)
		}
		return
	}
	os.Exit(m.Run())
}

func TestHeadingsOfWordFilesKeepTheirLevel(t *testing.T) {
	_, set, store := shelf(t)
	l := knowledge.New(store.DB, &parsers.Worker{Program: os.Args[0], Args: []string{"worker"}, Limits: parsers.DefaultLimits})
	word := must[[]byte](t)(parsers.NewDOCX(branches))
	must[knowledge.Source](t)(l.Add(t.Context(), set, "a.docx", "/x/a.docx", word))
	if hits := must[[]knowledge.Hit](t)(l.Search(t.Context(), set, "giờ mở cửa Đà Nẵng", 5)); len(hits) == 0 || hits[0].Place != "Chi nhánh Đà Nẵng › Giờ mở cửa" {
		t.Errorf("%+v", hits)
	}
}
