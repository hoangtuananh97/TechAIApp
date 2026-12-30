package parsers

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"slices"
	"testing"
	"time"

	xfont "golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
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

// Each dot of the small picture has a number of its own, so that a mirrored or wrongly turned result shows.
func TestEveryQuarterPutsTheDotsInTheirPlace(t *testing.T) {
	p := image.NewRGBA(image.Rect(0, 0, 3, 2))
	for i := range 6 {
		p.SetRGBA(i%3, i/3, color.RGBA{uint8(i + 1), 0, 0, 255})
	}
	for turn, rows := range [4][][]uint8{
		{{1, 2, 3}, {4, 5, 6}},
		{{4, 1}, {5, 2}, {6, 3}},
		{{6, 5, 4}, {3, 2, 1}},
		{{3, 6}, {2, 5}, {1, 4}},
	} {
		got := turned(p, turn)
		if got.Rect.Dx() != len(rows[0]) || got.Rect.Dy() != len(rows) {
			t.Fatal(turn, got.Rect)
		}
		for y, row := range rows {
			for x, want := range row {
				if got.RGBAAt(x, y).R != want {
					t.Fatal(turn, x, y, got.RGBAAt(x, y).R)
				}
			}
		}
	}
}

// The way a line runs is a share of the picture with y growing upwards.
func TestMostLettersSayHowToTurn(t *testing.T) {
	right, up, left, down := way{0.5, 0}, way{0, 0.5}, way{-0.5, 0}, way{0, -0.5}
	long, short := word{text: "NGUYỄN THỊ MẪU"}, word{text: "Số"}
	for i, c := range []struct {
		list []word
		ways []way
		want int
	}{
		{nil, nil, 0},
		{[]word{long}, []way{right}, 0},
		{[]word{long}, []way{up}, 1},
		{[]word{long}, []way{left}, 2},
		{[]word{long}, []way{down}, 3},
		{[]word{long, short, short}, []way{left, right, right}, 2},
		{[]word{short, short}, []way{up, left}, 0},
		{[]word{long, long, long}, []way{up, left, down}, 0},
		{[]word{long}, []way{{0.3, 0.2}}, 1}, // the picture is three times as high as wide
	} {
		if got := quarters(c.list, c.ways, 1000, 3000); got != c.want {
			t.Fatal(i, got)
		}
	}
}

func TestATurnedPictureIsReadUpright(t *testing.T) {
	if !ReadsScans() {
		t.Skip("this computer does not read pictures")
	}
	font, err := opentype.Parse(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	face, err := opentype.NewFace(font, &opentype.FaceOptions{Size: 64, DPI: 72})
	if err != nil {
		t.Fatal(err)
	}
	p := image.NewRGBA(image.Rect(0, 0, 1400, 500))
	draw.Draw(p, p.Rect, image.White, image.Point{}, draw.Src)
	lines := []string{"IDENTITY NUMBER 000190000018", "SECOND LINE BELOW THE FIRST"}
	for i, text := range lines {
		(&xfont.Drawer{Dst: p, Src: image.Black, Face: face, Dot: fixed.P(100, 180+180*i)}).DrawString(text)
	}
	w := worker("worker")
	for turn := range 4 {
		var file bytes.Buffer
		if err := png.Encode(&file, turned(p, turn)); err != nil {
			t.Fatal(err)
		}
		got, back, err := w.Words(t.Context(), file.Bytes())
		if err != nil || back != (4-turn)%4 || len(got) != 2 {
			t.Fatal(turn, back, got, err)
		}
		if got[0].Top > got[1].Top {
			got[0], got[1] = got[1], got[0]
		}
		if got[0].Text != lines[0] || got[1].Text != lines[1] || got[0].Bottom > got[1].Top || got[0].Right-got[0].Left < 5*(got[0].Bottom-got[0].Top) {
			t.Fatal(turn, got)
		}
	}
}

func TestSpotsGrowDownwards(t *testing.T) {
	got := spots([]word{{"a", 0.1, 0.5, 0.8, 0.9}}, []way{{0.4, 0}}, 1000, 500)
	if want := []Spot{{"a", 100, 50, 500, 100}}; !slices.Equal(got, want) {
		t.Fatal(got)
	}
}

// A card held at a slant gives boxes that lie over each other. Turned back, each line has its own row and its own height again.
func TestALineOfASlantedCardIsStraightened(t *testing.T) {
	const w, h = 2000.0, 1500.0
	flat := []Spot{{"label", 600, 600, 900, 630}, {"a long value that runs far", 600, 640, 1400, 680}, {"next", 1000, 700, 1300, 730}}
	for _, degrees := range []float64{-40, -12, -3, 0, 3, 12, 40} {
		sin, cos := math.Sincos(degrees * math.Pi / 180)
		var list []word
		var ways []way
		for _, s := range flat {
			x, y := (s.Left+s.Right)/2-w/2, (s.Top+s.Bottom)/2-h/2
			x, y = x*cos-y*sin+w/2, x*sin+y*cos+h/2 // y grows downwards here
			long, high := s.Right-s.Left, s.Bottom-s.Top
			wide, tall := (long*cos+high*math.Abs(sin))/2, (long*math.Abs(sin)+high*cos)/2
			list = append(list, word{s.Text, (x - wide) / w, (x + wide) / w, 1 - (y+tall)/h, 1 - (y-tall)/h})
			ways = append(ways, way{long * cos / w, -long * sin / h})
		}
		for i, got := range spots(list, ways, w, h) {
			for _, d := range []float64{got.Left - flat[i].Left, got.Right - flat[i].Right, got.Top - flat[i].Top, got.Bottom - flat[i].Bottom} {
				if math.Abs(d) > 0.01 {
					t.Fatal(degrees, got, flat[i])
				}
			}
		}
	}
	// A line that runs another way than the others keeps its size, and nothing breaks without a length.
	for _, odd := range []way{{0, 0.3}, {}} {
		got := spots([]word{{"most of the letters", 0.1, 0.5, 0.8, 0.9}, {"x", 0.6, 0.7, 0.2, 0.6}}, []way{{0.4, 0}, odd}, 1000, 1000)
		if want := (Spot{"x", 600, 400, 700, 800}); got[1] != want {
			t.Fatal(got[1])
		}
	}
}

// The first read after a new build takes long, and a reader that is stopped before the end loses that work.
func TestReadingAPhotoGetsTheTimeOfAScan(t *testing.T) {
	var photo bytes.Buffer
	if err := png.Encode(&photo, image.NewGray(image.Rect(0, 0, 300, 300))); err != nil {
		t.Fatal(err)
	}
	w := worker("worker")
	w.Limits.Time = time.Millisecond // far too short to read it
	if _, _, err := w.Words(t.Context(), photo.Bytes()); code(err) == CodeTime {
		t.Fatal(err)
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
	got, turn, err := w.Words(t.Context(), blank.Bytes())
	if ReadsScans() {
		if err != nil || len(got) != 0 || turn != 0 {
			t.Fatal(got, err)
		}
	} else if code(err) != CodeScanned {
		t.Fatal(err)
	}
	if _, _, err := w.Words(t.Context(), []byte("x")); code(err) != CodePicture {
		t.Fatal(err)
	}
}
