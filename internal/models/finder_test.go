package models

import (
	"errors"
	"slices"
	"testing"

	bundled "localai/catalogue"
	"localai/internal/catalogue"
	"localai/internal/engines"
	"localai/internal/fit"
	"localai/internal/llm"
)

func TestTheFinderSuggestedForAMachine(t *testing.T) {
	list, err := catalogue.Parse(bundled.List, "999999.0.0")
	if err != nil {
		t.Fatal(err)
	}
	h := New(Options{List: func() *catalogue.List { return list }})
	for ram, want := range map[float64]string{0: "", 4: "", 7.4: "multilingual-e5-small-q8", 8: "multilingual-e5-small-q8", 15.8: "embeddinggemma-300m-q8", 16: "embeddinggemma-300m-q8", 31.8: "bge-m3-q8", 64: "bge-m3-q8"} {
		total := int64(ram * gib)
		for _, m := range []fit.Machine{{RAM: fit.Room{Total: total}}, {RAM: fit.Room{Total: total}, Device: fit.Room{Total: 4 * gib}}, {Unified: true, RAM: fit.Room{Total: total}, Device: fit.Room{Total: total * 3 / 4}}} {
			if got := h.best(m, llm.Embed); got != want {
				t.Errorf("%v GB: %q, want %q", ram, got, want)
			}
		}
	}
	for _, md := range list.Models {
		if serves(&md, llm.Embed) && (md.Context.Default == 0 || !md.Downloadable()) {
			t.Error(md.ID, "cannot be opened or fetched")
		}
	}
}

func finders() []catalogue.Model {
	out := []catalogue.Model{entry("small", "embed", 1, 0), entry("middle", "embed", 2, 0), entry("large", "embed", 3, 0)}
	for i := range out {
		out[i].Memory = catalogue.Memory{PeakGiB: 0.5}
		out[i].Context = catalogue.Context{Default: 512, Max: 512}
	}
	return out
}

func TestWhichFinderIsUsed(t *testing.T) {
	w := mac(t, finders()...)
	if _, err := w.Resolve(t.Context(), llm.Embed); !errors.Is(err, llm.ErrNoModel) {
		t.Fatal(err)
	}
	w.install("large")
	if l := w.opens(llm.Embed); l.Model != "large" || !l.Embed || l.Window != 512 || l.Layers != engines.AllLayers {
		t.Fatalf("%+v", l)
	}
	w.install("small", "middle")
	if l := w.opens(llm.Embed); l.Model != "middle" { // what is suggested for 16 GB
		t.Error(l.Model)
	}
	w.settings["models.embed"] = "small"
	if l := w.opens(llm.Embed); l.Model != "small" {
		t.Error(l.Model)
	}
}

func TestTheFinderStaysBesideTheChat(t *testing.T) {
	w := mac(t, append(finders()[:1], entry("chat", "chat", 1, 6))...)
	w.install("small", "chat")
	w.free = 5 * gib // the chat model needs 6.5 and is not there yet
	chat := w.opens(llm.Chat)
	w.Engine(engines.State{Model: "chat", Phase: engines.Ready, Window: chat.Window, Wanted: chat.Window})
	w.free = 0
	w.opens(llm.Embed)
	w.mu.Lock()
	defer w.mu.Unlock()
	if got := w.freeNow(w.o.Probe(t.Context()), true); got.RAM.Free != 0 {
		t.Error("the chat model stays, so its memory is not free for the finder:", got.RAM)
	}
}

func TestABuildWithoutTheLibraryOffersNoFinder(t *testing.T) {
	w := mac(t, append(finders(), entry("chat", "chat", 1, 6))...)
	w.o.NoFinder = true
	w.install("small") // it came with another build, and can still be removed
	v, err := w.View(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, m := range v.Models {
		ids = append(ids, m.ID)
	}
	if !slices.Equal(ids, []string{"small", "chat"}) {
		t.Error(ids)
	}
}
