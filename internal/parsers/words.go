package parsers

import (
	"bytes"
	"context"
	"image"
	"image/jpeg"
	"math"
	"slices"
	"unicode/utf8"
)

// Spot is a line of text in a picture. The places are dots of the picture held so that its lines are level, with y growing downwards.
type Spot struct {
	Text                     string
	Left, Top, Right, Bottom float64
}

// Words returns the lines of text the system finds in a picture, with their places. A picture without words gives none.
// A picture that lies on its side or upside down is turned upright first: turned is by how many quarters clockwise,
// and the places are those in the upright picture. It gets the time of a scan: the first read after a new build of the
// app takes long, and a reader that is stopped before the end loses that work.
func (w *Worker) Words(ctx context.Context, file []byte) (lines []Spot, turned int, err error) {
	q := request{Format: Picture, Limits: w.Limits, Words: true}
	q.Limits.Time = w.Limits.ScanTime
	a, _, err := w.ask(ctx, q, file)
	return a.Spots, a.Turned, err
}

// readSpots reads a picture, and once more when its text does not run from left to right. The system reads such text
// too, so only the way it runs tells that the picture has to be turned.
func readSpots(file []byte) ([]Spot, int, error) {
	p, err := openScan(file)
	if err != nil {
		return nil, 0, err
	}
	read := func() ([]word, []way, error) {
		var out bytes.Buffer
		if err := jpeg.Encode(&out, p, &jpeg.Options{Quality: pictureQuality}); err != nil {
			return nil, nil, &Error{Code: CodePicture}
		}
		return wordsIn(out.Bytes())
	}
	list, ways, err := read()
	if err != nil {
		return nil, 0, err
	}
	turn := quarters(list, ways, float64(p.Rect.Dx()), float64(p.Rect.Dy()))
	if turn != 0 {
		p = turned(p, turn)
		if list, ways, err = read(); err != nil {
			return nil, 0, err
		}
	}
	return spots(list, ways, float64(p.Rect.Dx()), float64(p.Rect.Dy())), turn, nil
}

// way is how a line runs, from its start to its end: shares of the picture, with y growing upwards.
type way struct{ x, y float64 }

// quarters says by how many quarters clockwise a picture of this size has to be turned for its text to run from left to
// right. More than half of the letters have to agree, else the picture stays as it is.
func quarters(list []word, ways []way, width, height float64) int {
	var letters [4]int
	all := 0
	for i, w := range ways {
		x, y := w.x*width, w.y*height
		q := 0
		switch {
		case math.Abs(y) > math.Abs(x) && y > 0: // upwards
			q = 1
		case math.Abs(y) > math.Abs(x): // downwards
			q = 3
		case x < 0:
			q = 2
		}
		n := utf8.RuneCountInString(list[i].text)
		letters[q] += n
		all += n
	}
	for q, n := range letters {
		if 2*n > all {
			return q
		}
	}
	return 0
}

// turned turns a picture by quarters clockwise. A turn is the same as a camera held that way, which upright already undoes.
func turned(p *image.RGBA, turn int) *image.RGBA {
	return upright(p, [4]int{1, 6, 3, 8}[(turn%4+4)%4])
}

// spots turns shares of the picture with y growing upwards into dots with y growing downwards, and makes the lines of a
// picture taken at a slant level: the system gives boxes along the edges of the picture, and slanted ones lie over each other.
func spots(list []word, ways []way, w, h float64) []Spot {
	tilt := slant(list, ways, w, h)
	sin, cos := math.Sincos(tilt)
	out := make([]Spot, 0, len(list))
	for i, a := range list {
		// The conversions round each product on its own; without them some processors give places that are a hair off.
		s := Spot{a.text, a.left * w, h - float64(a.top*h), a.right * w, h - float64(a.bottom*h)}
		if tilt != 0 {
			x, y := (s.Left+s.Right-w)/2, (s.Top+s.Bottom-h)/2
			x, y = x*cos+y*sin+w/2, y*cos-x*sin+h/2
			long, high := s.Right-s.Left, s.Bottom-s.Top
			if own := ways[i].angle(w, h); ways[i] != (way{}) && math.Abs(own) < math.Pi/4 {
				long = math.Hypot(ways[i].x*w, ways[i].y*h)
				high = max(1, (high-long*math.Abs(math.Sin(own)))/math.Cos(own))
			}
			s.Left, s.Right, s.Top, s.Bottom = x-long/2, x+long/2, y-high/2, y+high/2
		}
		out = append(out, s)
	}
	return out
}

// angle is how far a line falls to the right, for y growing downwards.
func (a way) angle(w, h float64) float64 { return math.Atan2(-a.y*h, a.x*w) }

// slant is the angle of the middle letter.
func slant(list []word, ways []way, w, h float64) float64 {
	var angles []float64
	for i, a := range ways {
		for range utf8.RuneCountInString(list[i].text) {
			angles = append(angles, a.angle(w, h))
		}
	}
	if len(angles) == 0 {
		return 0
	}
	slices.Sort(angles)
	return angles[len(angles)/2]
}
