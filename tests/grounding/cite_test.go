package grounding_test

import (
	"slices"
	"testing"

	"localai/internal/grounding"
)

func TestClaimsKnowWhereTheyStand(t *testing.T) {
	const answer = "## Nghỉ phép\n\n  - **Nhân viên** nghỉ 12 ngày [1][9]. Phép cũ được chuyển [2, 1].\n| Thử việc. | 0 ngày [2] |\nHỏi thêm trưởng nhóm. [9]"
	known := func(n int) bool { return n == 1 || n == 2 }
	type claim struct {
		text  string
		named []int
		lent  bool
	}
	want := []claim{
		{"## Nghỉ phép", []int{1}, true},
		{"- **Nhân viên** nghỉ 12 ngày [1][9].", []int{1}, false},
		{"Phép cũ được chuyển [2, 1].", []int{2, 1}, false},
		{"| Thử việc. | 0 ngày [2] |", []int{2}, false},
		{"Hỏi thêm trưởng nhóm. [9]", []int{}, false},
	}
	got := grounding.Claims(answer, known)
	if len(got) != len(want) {
		t.Fatalf("%+v", got)
	}
	for i, c := range got {
		if w := want[i]; answer[c.From:c.To] != w.text || !slices.Equal(c.Named, w.named) || c.Named == nil || c.Lent != w.lent {
			t.Errorf("%q: %+v", answer[c.From:c.To], c)
		}
	}
}

func TestAClaimRestsOnItsPiece(t *testing.T) {
	pieces := grounding.Pieces{1: {"noi-quy.pdf", "trang 4", "Nhân viên chính thức được nghỉ 12 ngày phép từ 01/03/2026."}, 2: {"luong.pdf", "", "Thưởng 5.000.000 đồng."}}
	for text, want := range map[string]bool{
		"Được nghỉ 12 ngày [1].":                                true,
		"Được nghỉ 15 ngày [1].":                                false,
		"Tôi vào làm 8 tháng [1].":                              true, // the person said so
		"Được nghỉ 12 ngày từ 1/3/2026 [1].":                    true,
		"Được nghỉ 12 ngày từ 1/4/2026 [1].":                    false,
		"Thưởng 5 triệu [1].":                                   false, // it stands in the other one
		"Thưởng 5 triệu [2].":                                   true,
		"Nghỉ 12 ngày và thưởng 5 triệu [1][2].":                true,
		"Được nghỉ phép [7].":                                   false,
		"Được nghỉ phép.":                                       false,
		"Nhân viên chính thức được nghỉ. Nghỉ 12 ngày [1].":     true,
		"Công ty rất quan tâm tới sức khỏe. Nghỉ 12 ngày [1].":  false,
		"Cách tính theo điều 4 trang 4 của nội quy công ty [1]": true,
	} {
		c := grounding.Claims(text, func(n int) bool { return pieces[n] != nil })
		if got := c[0].Rests("Tôi vào làm 8 tháng thì sao?", pieces); got != want {
			t.Errorf("%s: %v", text, got)
		}
	}
}
