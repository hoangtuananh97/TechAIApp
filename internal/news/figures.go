package news

import (
	"regexp"
	"strconv"
	"strings"

	"localai/internal/grounding"
)

// smallest and the numbers up to it are left alone by grounding: elsewhere they mostly count the writer's own points. In the news they are how many
// people were hurt, so here they have to stand in the article too.
const smallest = 20

var (
	// A part of 45,5 is no number of its own, and a share says nothing about a count.
	number = regexp.MustCompile(`(?i)(\d+(?:[.,]\d+)*)(\s?(?:%|phần trăm|percent|per cent))?`)

	vietnamese = []string{"không", "một", "hai", "ba", "bốn", "năm", "sáu", "bảy", "tám", "chín", "mười", "mười một", "mười hai", "mười ba", "mười bốn", "mười lăm", "mười sáu", "mười bảy", "mười tám", "mười chín", "hai mươi"}
	english    = []string{"zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen", "twenty"}
	// năm is five only in front of what is counted. Otherwise it is a year, which stands in nearly every article.
	five = regexp.MustCompile(` năm (?:người|bên|bản|phần|lần|cái|chiếc|đợt|điều|điểm|ngày|tuần|tháng|năm|giờ|phút|nước|tỉnh|xã|vụ|con|căn|xe|công ty|đội|trận|bàn|cầu thủ|nạn nhân|học sinh|ca) `)
)

// checker tells which sentences of a summary rest on the article.
type checker struct {
	source  *grounding.Source
	numbers map[string]bool // without shares
	shares  map[string]bool
	article string // its words with one space around each
}

func newChecker(article string) *checker {
	c := &checker{grounding.New(article), map[string]bool{}, map[string]bool{}, " " + strings.Join(grounding.Words(article), " ") + " "}
	for _, m := range number.FindAllStringSubmatch(article, -1) {
		if m[2] == "" {
			c.numbers[noZeros(m[1])] = true
		} else {
			c.shares[share(m[1])] = true
		}
	}
	return c
}

// share writes 5.20 and 5,2 the same way.
func share(digits string) string {
	digits = strings.ReplaceAll(digits, ".", ",")
	if strings.Contains(digits, ",") {
		digits = strings.TrimRight(strings.TrimRight(digits, "0"), ",")
	}
	return noZeros(digits)
}

func noZeros(digits string) string {
	if s := strings.TrimLeft(digits, "0"); s != "" {
		return s
	}
	return "0"
}

// keep leaves out the sentences with a number that does not stand in the article.
func (c *checker) keep(point string) string {
	var out []string
	for _, s := range sentences(point) {
		if kept, _ := c.source.Keep(s, 0); kept != "" && c.counts(kept) {
			out = append(out, kept)
		}
	}
	return strings.Join(out, " ")
}

func (c *checker) counts(sentence string) bool {
	for _, m := range number.FindAllStringSubmatch(sentence, -1) {
		if m[2] != "" {
			if !c.shares[share(m[1])] {
				return false
			}
			continue
		}
		n, err := strconv.Atoi(m[1])
		if err != nil || n > smallest || c.numbers[noZeros(m[1])] {
			continue // grounding has checked larger ones and those with a comma
		}
		said := strings.Contains(c.article, " "+vietnamese[n]+" ")
		if n == 5 {
			said = five.MatchString(c.article)
		}
		if !said && !strings.Contains(c.article, " "+english[n]+" ") {
			return false
		}
	}
	return true
}

var ends = regexp.MustCompile(`[.!?]["”)]? `)

// sentences cuts behind a full stop. Cutting too often only means that a smaller part goes with a wrong number.
func sentences(s string) []string {
	var out []string
	from := 0
	for _, at := range ends.FindAllStringIndex(s, -1) {
		out = append(out, strings.TrimSpace(s[from:at[1]]))
		from = at[1]
	}
	return append(out, strings.TrimSpace(s[from:]))
}
