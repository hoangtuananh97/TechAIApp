package engines

import (
	"errors"
	"math"
	"slices"
	"strings"
	"testing"

	"localai/internal/llm"
)

func TestTextsBecomeVectors(t *testing.T) {
	b := newBench(t, "good", "good")
	l := b.launch[llm.Chat]
	l.Embed, l.Window = true, 512
	b.launch[llm.Embed] = l
	m, release := b.use(t, llm.Embed)
	defer release()
	e := m.(llm.Embedder)
	got, err := e.Embed(t.Context(), []string{"abc", ""})
	if err != nil || len(got) != 2 {
		t.Fatal(got, err)
	}
	if v := got[0]; math.Abs(float64(v[0])-0.6) > 1e-6 || math.Abs(float64(v[1])-0.8) > 1e-6 || got[1][0] != 0 || got[1][1] != 1 {
		t.Error("not in the order of the texts, or not of length 1:", got)
	}
	if _, err := e.Embed(t.Context(), []string{strings.Repeat("a", 600)}); !errors.Is(err, llm.ErrTooLong) {
		t.Error("a text that is too long gave", err)
	}
	if _, err := e.Embed(t.Context(), []string{"short", "b"}); !errors.Is(err, llm.ErrEngine) {
		t.Error("an answer that is not complete gave", err)
	}
	args := b.started(t, "good")[0].Args
	for _, want := range [][2]string{{"--batch-size", "512"}, {"--ubatch-size", "512"}, {"--ctx-size", "512"}} {
		if i := slices.Index(args, want[0]); i < 0 || args[i+1] != want[1] {
			t.Error("missing", want, args)
		}
	}
	if !slices.Contains(args, "--embeddings") {
		t.Error(args)
	}
}

func TestAModelOfTheChatMakesNoVectors(t *testing.T) {
	b := newBench(t, "good", "good")
	m, release := b.use(t, llm.Chat)
	defer release()
	if _, err := m.(llm.Embedder).Embed(t.Context(), []string{"a"}); err == nil {
		t.Error("it did")
	}
}
