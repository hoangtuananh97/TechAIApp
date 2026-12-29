package idcard

import "localai/internal/parsers"

// ReadPhoto reads a card on a photo that may lie on its side: words gives the lines of the picture turned
// clockwise by so many quarters. The first turn that shows a card counts, else the picture as it is.
func ReadPhoto(words func(turn int) ([]parsers.Spot, error)) (Side, error) {
	var upright Side
	for turn := range 4 {
		lines, err := words(turn)
		if err != nil {
			return Side{}, err
		}
		s := Read(lines)
		if s.Known() {
			return s, nil
		}
		if turn == 0 {
			upright = s
		}
	}
	return upright, nil
}
