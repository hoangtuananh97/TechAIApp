package parsers

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"slices"
	"testing"
)

func TestAPictureIsTurnedBeforeReading(t *testing.T) {
	p := image.NewRGBA(image.Rect(0, 0, 80, 40))
	for y := range 40 {
		for x := range 40 {
			p.SetRGBA(x, y, color.RGBA{255, 255, 255, 255})
		}
	}
	got := turned(p, 1)
	if got.Rect.Dx() != 40 || got.Rect.Dy() != 80 || got.RGBAAt(20, 20).R != 255 || got.RGBAAt(20, 60).R != 0 {
		t.Fatal("the left half belongs on top", got.Rect)
	}
	if turned(p, 0) != p {
		t.Fatal("no turn keeps the picture")
	}
	for turn, same := range map[int]int{4: 0, 5: 1, -1: 3} {
		if !bytes.Equal(turned(p, turn).Pix, turned(p, same).Pix) {
			t.Fatal(turn)
		}
	}
}

func TestSpotsGrowDownwards(t *testing.T) {
	got := spots([]word{{"a", 0.1, 0.5, 0.8, 0.9}}, 1000, 500)
	if want := []Spot{{"a", 100, 50, 500, 100}}; !slices.Equal(got, want) {
		t.Fatal(got)
	}
}

func TestWordsNeedAReader(t *testing.T) {
	p := image.NewGray(image.Rect(0, 0, 300, 300))
	for i := range p.Pix {
		p.Pix[i] = 0xff
	}
	var blank bytes.Buffer
	if err := png.Encode(&blank, p); err != nil {
		t.Fatal(err)
	}
	w := worker("worker")
	got, err := w.Words(t.Context(), blank.Bytes(), 1)
	if ReadsScans() {
		if err != nil || len(got) != 0 {
			t.Fatal(got, err)
		}
	} else if code(err) != CodeScanned {
		t.Fatal(err)
	}
	if _, err := w.Words(t.Context(), []byte("x"), 0); code(err) != CodePicture {
		t.Fatal(err)
	}
}
