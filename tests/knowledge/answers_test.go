package knowledge_test

import (
	"context"
	"fmt"
	"testing"

	"localai/internal/knowledge"
	"localai/internal/parsers"
	"localai/internal/storage"
)

type plain struct{}

func (plain) Plain(_ context.Context, _ parsers.Format, file []byte) (string, error) {
	return string(file), nil
}

func must[T any](t *testing.T) func(T, error) T {
	return func(v T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

func TestAnswersStayWhenTheirDocumentGoes(t *testing.T) {
	ctx := t.Context()
	store := must[*storage.Store](t)(storage.Open(ctx, t.TempDir()))
	defer store.Close()
	l := knowledge.New(store.DB, plain{})
	set, other := must[knowledge.Set](t)(l.Create(ctx, "Kho", "")), must[knowledge.Set](t)(l.Create(ctx, "Khác", ""))
	doc := must[knowledge.Source](t)(l.Add(ctx, set.ID, "a.txt", "/x/a.txt", []byte("Giao trước 17 giờ.")))
	hit := knowledge.Hit{Piece: 1, Source: doc.ID, Name: "a.txt", Text: "Giao trước 17 giờ."}
	must[int64](t)(l.Keep(ctx, set.ID, "Mấy giờ?", knowledge.Reply{Found: true, Text: "Trước 17 giờ. [1]", Sources: []knowledge.Hit{hit}}))
	last := must[int64](t)(l.Keep(ctx, set.ID, "Giá bao nhiêu?", knowledge.Reply{Sources: []knowledge.Hit{}}))
	must[int64](t)(l.Keep(ctx, other.ID, "Khác", knowledge.Reply{Sources: []knowledge.Hit{}}))
	if err := l.Drop(ctx, doc.ID); err != nil {
		t.Fatal(err)
	}
	got := must[[]knowledge.Answer](t)(l.Answers(ctx, set.ID))
	if len(got) != 2 || got[0].ID != last || got[0].Reply.Found || got[1].Question != "Mấy giờ?" || len(got[1].Reply.Sources) != 1 || got[1].Reply.Sources[0] != hit || got[1].CreatedAt.IsZero() {
		t.Fatalf("%+v", got)
	}
	for _, s := range must[[]knowledge.Set](t)(l.List(ctx)) {
		if s.ID == set.ID && (s.Asked != 2 || s.Question != "Giá bao nhiêu?" || s.AskedAt.IsZero()) {
			t.Errorf("%+v", s)
		}
	}
	if err := l.Forget(ctx, last); err != nil {
		t.Fatal(err)
	}
	if err := l.Delete(ctx, set.ID); err != nil {
		t.Fatal(err)
	}
	left := 0
	if err := store.DB.QueryRow(`SELECT count(*) FROM knowledge_answer`).Scan(&left); err != nil || left != 1 {
		t.Fatal("answers of a deleted set stayed, or others went:", left, err)
	}
	if err := l.ForgetAll(ctx, other.ID); err != nil || len(must[[]knowledge.Answer](t)(l.Answers(ctx, other.ID))) != 0 {
		t.Fatal(err)
	}
}

func TestTheOldestAnswersGoFirst(t *testing.T) {
	ctx := t.Context()
	store := must[*storage.Store](t)(storage.Open(ctx, t.TempDir()))
	defer store.Close()
	l := knowledge.New(store.DB, plain{})
	set := must[knowledge.Set](t)(l.Create(ctx, "Kho", ""))
	for i := range knowledge.MostAnswers + 3 {
		must[int64](t)(l.Keep(ctx, set.ID, fmt.Sprint(i), knowledge.Reply{Sources: []knowledge.Hit{}}))
	}
	got := must[[]knowledge.Answer](t)(l.Answers(ctx, set.ID))
	if len(got) != knowledge.MostAnswers || got[len(got)-1].Question != "3" {
		t.Fatal(len(got), got[len(got)-1].Question)
	}
}
