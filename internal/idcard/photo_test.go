package idcard

import (
	"errors"
	"slices"
	"testing"

	"localai/internal/parsers"
)

func TestAPhotoIsTurnedUntilItIsKnown(t *testing.T) {
	var turns []int
	s, err := ReadPhoto(func(turn int) ([]parsers.Spot, error) {
		turns = append(turns, turn)
		if turn == 3 {
			return oldFront, nil
		}
		return nil, nil
	})
	if err != nil || !slices.Equal(turns, []int{0, 1, 2, 3}) || s.Values[Number] != "000190000018" {
		t.Fatal(s, err, turns)
	}
	turns = nil
	if _, err := ReadPhoto(func(turn int) ([]parsers.Spot, error) { turns = append(turns, turn); return oldFront, nil }); err != nil || len(turns) != 1 {
		t.Fatal(err, turns)
	}
}

func TestAPhotoThatIsNeverKnown(t *testing.T) {
	calls := 0
	s, err := ReadPhoto(func(int) ([]parsers.Spot, error) { calls++; return nil, nil })
	if err != nil || calls != 4 || s.Trouble != NotACard {
		t.Fatal(s, err, calls)
	}
	bad := errors.New("bad")
	calls = 0
	_, err = ReadPhoto(func(turn int) ([]parsers.Spot, error) {
		if calls++; turn == 1 {
			return nil, bad
		}
		return nil, nil
	})
	if err != bad || calls != 2 {
		t.Fatal(err, calls)
	}
}
