package knowledge_test

import (
	"slices"
	"testing"

	"localai/internal/knowledge"
)

const (
	leave  = "Employees receive 12 days of paid vacation per year. Requests must be submitted in advance.\n\nReceipts over $1,250.50 need the manager's approval. Don't exceed the limits of the policy."
	goods1 = "The supplier shall deliver the goods within thirty days. Late deliveries are penalized. The companies signed the agreement on hiring and planning."
	phep   = "Nhân viên chính thức có 12 ngày phép mỗi năm. Phụ cấp ăn trưa 1.250.000 đồng, trả vào ngày 25/01/2026. Màn hình mới."
	ban    = "Hợp đồng số 123/HĐ-KT giữa Công ty TNHH Hoà Bình và bên mua. Tay nghề của thuỷ thủ, lãi vay ngân hàng, cây xanh."
	khac   = "Vai áo bên trái bị rách. Tai nạn lao động báo ngay cho phòng nhân sự. Mến khách. Cái bàn đặt ở tầng 2, giá 250.000 đồng."
)

func both(t *testing.T) (*knowledge.Library, string) {
	t.Helper()
	l, set, _ := shelf(t)
	for name, text := range map[string]string{"leave": leave, "goods": goods1, "phep": phep, "ban": ban, "khac": khac} {
		must[knowledge.Source](t)(l.Add(t.Context(), set, name+".txt", "/x/"+name+".txt", []byte(text)))
	}
	return l, set
}

// The words of English change their endings.
func TestFindsEnglishWordsInAnyForm(t *testing.T) {
	l, set := both(t)
	for q, want := range map[string]string{
		"employee": "leave", "vacations": "leave", "requested": "leave", "requesting": "leave", "submit": "leave", "submitting": "leave", "receipt": "leave", "limit": "leave", "policies": "leave", "managers": "leave",
		"dont": "leave", "don’t": "leave", "exceeding": "leave", "exceeds": "leave", "1250.50": "leave", "How many days of vacation do I get?": "leave", "receive": "leave", "receiving": "leave",
		"delivery": "goods", "delivers": "goods", "delivered": "goods", "suppliers": "goods", "company": "goods", "sign": "goods", "signing": "goods", "agreements": "goods", "hire": "goods", "hired": "goods", "plan": "goods", "plans": "goods",
	} {
		if hits := must[[]knowledge.Hit](t)(l.Search(t.Context(), set, q, 5)); len(hits) == 0 || hits[0].Name != want+".txt" {
			t.Errorf("%s: %+v", q, hits)
		}
	}
}

// Without accents some words of Vietnamese look like English ones. Their last letters are no endings.
func TestVietnameseWordsKeepTheirLetters(t *testing.T) {
	l, set := both(t)
	for q, want := range map[string][]string{
		"vay": {"ban"}, "mến": {"khac"}, "màn": {"phep"}, "vai": {"khac"}, "tay": {"ban"}, "tai": {"khac"}, "cây": {"ban"}, "nghề": {"ban"}, "thủy thủ": {"ban"}, "thuy thu": {"ban"}, "Hòa Bình": {"ban"}, "123/HD-KT": {"ban"},
		"ngày phép": {"phep"}, "ngay phep": {"phep"},
	} {
		var got []string
		for _, h := range must[[]knowledge.Hit](t)(l.Search(t.Context(), set, q, 5)) {
			got = append(got, h.Name[:len(h.Name)-4])
		}
		if len(got) == 0 || got[0] != want[0] || len(want) == 1 && len(q) < 5 && !slices.Equal(got, want) {
			t.Errorf("%s: %q", q, got)
		}
	}
}

func TestNumbersAreFoundHoweverTheyAreGrouped(t *testing.T) {
	l, set := both(t)
	for _, q := range []string{"1250000", "1.250.000", "1,250,000", "phụ cấp 1250000 đồng"} {
		if hits := must[[]knowledge.Hit](t)(l.Search(t.Context(), set, q, 5)); len(hits) == 0 || hits[0].Name != "phep.txt" {
			t.Errorf("%s: %+v", q, hits)
		}
	}
	must[knowledge.Source](t)(l.Add(t.Context(), set, "so.txt", "/x/so.txt", []byte("Tiền cọc 7300000 đồng")))
	if hits := must[[]knowledge.Hit](t)(l.Search(t.Context(), set, "7.300.000", 5)); len(hits) == 0 || hits[0].Name != "so.txt" {
		t.Errorf("%+v", hits)
	}
}
