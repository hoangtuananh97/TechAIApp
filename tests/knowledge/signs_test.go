package knowledge_test

import (
	"testing"

	"localai/internal/knowledge"
	"localai/internal/storage"
)

// shelf is an empty set in a new library that only looks for words.
func shelf(t *testing.T) (*knowledge.Library, string, *storage.Store) {
	t.Helper()
	store := must[*storage.Store](t)(storage.Open(t.Context(), t.TempDir()))
	t.Cleanup(func() { _ = store.Close() })
	l := knowledge.New(store.DB, plain{})
	return l, must[knowledge.Set](t)(l.Create(t.Context(), "Nội quy", "")).ID, store
}

func TestFindsWordsInTextWithoutSpaces(t *testing.T) {
	l, set, _ := shelf(t)
	for name, text := range map[string]string{
		"phep.txt": "社員は年に12日の有給休暇を取得できます。", "may.txt": "サーバーの保守契約は毎年更新します。", "viet.txt": "Công ty họp mỗi thứ hai.",
	} {
		must[knowledge.Source](t)(l.Add(t.Context(), set, name, "/x/"+name, []byte(text)))
	}
	for q, want := range map[string]string{
		"有給休暇": "phep.txt", "有給休暇は何日ですか": "phep.txt", "サーバー": "may.txt", "契約": "may.txt", "更新します": "may.txt", "できます": "phep.txt", "hop thu hai": "viet.txt",
	} {
		hits := must[[]knowledge.Hit](t)(l.Search(t.Context(), set, q, 5))
		if len(hits) == 0 || hits[0].Name != want {
			t.Errorf("%s: %+v", q, hits)
		}
	}
	// The endings of verbs stand in every sentence and say nothing about what is looked for.
	if hits := must[[]knowledge.Hit](t)(l.Search(t.Context(), set, "出張はできますか", 5)); len(hits) != 0 {
		t.Errorf("found by an ending: %+v", hits)
	}
}

func TestFindsWhateverWayItIsTyped(t *testing.T) {
	for _, c := range []struct{ text, q string }{
		{"Cửa hàng mở lúc 8 giờ.", "cửa"}, {"Cửa hàng mở lúc 8 giờ.", "cua"}, {"Bàn làm việc giá 2 triệu.", "bàn gì"}, {"Bán hàng trực tuyến.", "bán"},
		{"休暇は１２０日です。", "120日"}, {"休暇は120日です。", "１２０日"}, {"ｻｰﾊﾞｰの保守。", "サーバー"}, {"車の鍵を返却する。", "鍵"}, {"会社の車", "車"},
		{"Kho rộng 500 m² tại Bình Dương.", "m²"}, {"Kho rộng 500 m² tại Bình Dương.", "m2"},
	} {
		l, set, _ := shelf(t)
		must[knowledge.Source](t)(l.Add(t.Context(), set, "x.txt", "/x/x.txt", []byte(c.text)))
		if hits := must[[]knowledge.Hit](t)(l.Search(t.Context(), set, c.q, 5)); len(hits) != 1 {
			t.Errorf("%q in %q: %+v", c.q, c.text, hits)
		}
	}
}
