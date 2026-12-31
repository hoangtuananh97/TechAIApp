package bots_test

import (
	"slices"
	"strings"
	"testing"

	"localai/internal/bots"
	"localai/internal/knowledge"
	"localai/internal/storage"
)

func TestTheSetsOfAnAssistant(t *testing.T) {
	ctx := t.Context()
	store, err := storage.Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	b, err := bots.New(ctx, store.DB)
	if err != nil {
		t.Fatal(err)
	}
	library := knowledge.New(store.DB, nil)
	var ids []string
	for _, name := range []string{"Nội quy", "Kho", "Lương", "Thuế", "Khách", "Hợp đồng"} {
		set, err := library.Create(ctx, name, "")
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, set.ID)
	}
	save := func(one bots.Bot) bots.Bot {
		t.Helper()
		got, err := b.Save(ctx, one)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	same := func(what string, got bots.Bot, want ...string) {
		t.Helper()
		if got.Sets == nil || !slices.Equal(slices.Sorted(slices.Values(got.Sets)), slices.Sorted(slices.Values(want))) {
			t.Errorf("%s has %v, want %v", what, got.Sets, want)
		}
	}
	first, err := b.Get(ctx, bots.BuiltIn)
	if err != nil {
		t.Fatal(err)
	}
	same("a new one", first)
	first.Sets = []string{ids[0], ids[1], ids[0], "gone"}
	same("the one of the app", save(first), ids[0], ids[1])
	lan := save(bots.Bot{Character: bots.Character{Name: "Lan"}, Access: bots.None, Sets: ids[:3]})
	same("one without files", lan, ids[:3]...)
	twin, err := b.Copy(ctx, lan.ID)
	if err != nil {
		t.Fatal(err)
	}
	same("the copy", twin, ids[:3]...)
	lan.Sets = ids
	if _, err := b.Save(ctx, lan); err != bots.ErrTooLong {
		t.Error("too many sets gave", err)
	}
	if file, err := twin.Export(); err != nil || strings.Contains(string(file), ids[0]) {
		t.Error("a file must not tell which sets there are", err)
	}
	if err := library.Delete(ctx, ids[0]); err != nil {
		t.Fatal(err)
	}
	list, err := b.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	same("the one of the app, after a set went", list[0], ids[1])
	same("another one", list[1], ids[1], ids[2])
	if first, err = b.Reset(ctx); err != nil {
		t.Fatal(err)
	}
	same("the one of the app, reset", first)
	if err := b.Delete(ctx, lan.ID, true); err != nil {
		t.Fatal(err)
	}
	left := 0
	if err := store.DB.QueryRow(`SELECT count(*) FROM bot_set`).Scan(&left); err != nil || left != 2 {
		t.Error(left, err)
	}
}
