package knowledge

import (
	"slices"
	"testing"
)

func TestPiecesThatBothWaysFindComeFirst(t *testing.T) {
	of := func(ids ...int64) (out []Hit) {
		for _, id := range ids {
			out = append(out, Hit{Piece: id})
		}
		return out
	}
	for _, c := range []struct{ words, near, want []int64 }{
		{[]int64{1, 2, 3}, nil, []int64{1, 2, 3}},
		{nil, []int64{7, 8}, []int64{7, 8}},
		{[]int64{1, 2, 3}, []int64{3, 9, 8}, []int64{3, 1, 2, 9, 8}},
		{[]int64{1, 2}, []int64{5, 6}, []int64{1, 5, 2, 6}},
	} {
		var got []int64
		for _, h := range joined(of(c.words...), of(c.near...)) {
			got = append(got, h.Piece)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%v and %v gave %v, want %v", c.words, c.near, got, c.want)
		}
	}
}
