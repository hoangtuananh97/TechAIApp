package parsers

import (
	"bytes"
	"context"
	"image"
	"image/jpeg"
)

// Spot is a line of text in a picture. The places are dots of the upright picture, with y growing downwards.
type Spot struct {
	Text                     string
	Left, Top, Right, Bottom float64
}

// Words returns the lines of text the system finds in a picture, with their places. A picture without words gives none.
// turn is how many quarters the picture is turned clockwise first, 0 to 3.
func (w *Worker) Words(ctx context.Context, file []byte, turn int) ([]Spot, error) {
	a, _, err := w.ask(ctx, request{Format: Picture, Limits: w.Limits, Words: true, Turn: turn}, file)
	return a.Spots, err
}

func readSpots(file []byte, turn int) ([]Spot, error) {
	opened, err := openScan(file)
	if err != nil {
		return nil, err
	}
	p := turned(opened, turn)
	var out bytes.Buffer
	if err := jpeg.Encode(&out, p, &jpeg.Options{Quality: pictureQuality}); err != nil {
		return nil, &Error{Code: CodePicture}
	}
	list, err := wordsIn(out.Bytes())
	if err != nil {
		return nil, err
	}
	return spots(list, float64(p.Rect.Dx()), float64(p.Rect.Dy())), nil
}

// turned turns a picture by quarters clockwise. A turn is the same as a camera held that way, which upright already undoes.
func turned(p *image.RGBA, turn int) *image.RGBA {
	return upright(p, [4]int{1, 6, 3, 8}[(turn%4+4)%4])
}

// spots turns shares of the picture with y growing upwards into dots with y growing downwards.
func spots(list []word, w, h float64) []Spot {
	out := make([]Spot, 0, len(list))
	for _, x := range list {
		// The conversions round each product on its own; without them some processors give places that are a hair off.
		out = append(out, Spot{x.text, x.left * w, h - float64(x.top*h), x.right * w, h - float64(x.bottom*h)})
	}
	return out
}
