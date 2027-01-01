package news

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/text/unicode/norm"
)

// Level says how serious a piece of security news is, in the four steps of CVSS. Empty means that nothing tells, which is not the same as harmless.
type Level string

const (
	Low      Level = "low"
	Medium   Level = "medium"
	High     Level = "high"
	Critical Level = "critical"
)

var steps = []Level{"", Low, Medium, High, Critical}

func (l Level) step() int { return slices.Index(steps, l) }

// Grade is a level with what it rests on: the CVSS score in the article, or words in it. Only a score makes something low.
type Grade struct {
	Level Level   `json:"level"`
	Score float64 `json:"score"` // 0 when the article names none
	Words string  `json:"words"`
	ByAI  bool    `json:"by_ai"` // the model chose the level, and Words
}

var (
	// aboutSecurity has to fit before anything else counts: thieves steal cars, and a cancer has vulnerabilities.
	aboutSecurity = regexp.MustCompile(`(?i)\bhack(?:s|er|ers|ed|ing)?\b|\bcyber|malware|ransomware|spyware|phishing|zero-day|\bCVE-\d|\bCVSS\b|\bCISA\b|data breach|backdoor|botnet|infostealer|remote code execution|actively exploit|security (?:flaw|bug|hole|patch|update|vulnerab|breach|researcher)|authentication bypass|mã độc|tin tặc|tấn công mạng|an ninh mạng|an toàn thông tin|lỗ hổng bảo mật|lỗ hổng đang bị khai thác|lừa đảo trực tuyến|lộ dữ liệu`)
	// roundup is a title over many things at once, or over a whole year.
	roundup = regexp.MustCompile(`(?i)\brecap\b|\bround-?up\b|more stories|\bpodcast\b|\bthe (?:worst|best|biggest|top)\b|year in review|điểm tin|nhìn lại|tổng hợp`)

	signs = []struct {
		level Level
		words *regexp.Regexp
	}{
		{Critical, regexp.MustCompile(`(?i)actively exploit|exploited in (?:the wild|attacks)|under active (?:attack|exploitation)|(?:are|is) exploiting|hackers? exploits?\b|zero-day|critical [^.\n]{0,60}(?:flaw|vulnerab|bug|bypass)|remote code execution|unauthenticated attackers|đang bị khai thác|lỗ hổng nghiêm trọng`)},
		{High, regexp.MustCompile(`(?i)ransomware|\bbreach(?:es|ed)?\b|\bsteals?\b|\bstole\b|\bstolen\b|backdoor|supply[- ]chain attack|\bhijack|urges? immediate|lộ dữ liệu|rò rỉ dữ liệu|mã độc tống tiền|đánh cắp`)},
		{Medium, regexp.MustCompile(`(?i)\bflaws?\b|vulnerab|malware|infostealer|spyware|trojan|phishing|cyberattack|lỗ hổng|mã độc|tấn công mạng|lừa đảo trực tuyến`)},
	}

	cvss    = regexp.MustCompile(`(?i)\bCVSS\b`)
	near    = regexp.MustCompile(`^[^\n]{0,40}`)
	version = regexp.MustCompile(`(?i)^\s*(?:\(|:)?\s*(?:version\s*|v\.?\s*)?(?:2\.0|3\.0|3\.1|4\.0)\b`)
	decimal = regexp.MustCompile(`\b(?:10(?:[.,]0)?|\d[.,]\d)\b`)
)

// isSecurity says whether an article can have a grade at all.
func isSecurity(host, title, about string) bool {
	p, _ := paperOf(host)
	return p.security || aboutSecurity.MatchString(norm.NFC.String(title+"\n"+about))
}

// gradeOf reads the grade of an article out of its words.
func gradeOf(host, title, about string) Grade {
	if !isSecurity(host, title, about) || roundup.MatchString(norm.NFC.String(title)) {
		return Grade{}
	}
	all := norm.NFC.String(title + "\n" + about)
	if s := scoreIn(all); s > 0 {
		return Grade{Level: levelOf(s), Score: s}
	}
	for _, one := range signs {
		if words := one.words.FindString(all); words != "" {
			return Grade{Level: one.level, Words: words}
		}
	}
	return Grade{}
}

// scoreIn finds the highest CVSS score. The number of the version behind the name is none.
func scoreIn(s string) float64 {
	var most float64
	for _, part := range cvss.Split(s, -1)[1:] {
		n, err := strconv.ParseFloat(strings.Replace(decimal.FindString(version.ReplaceAllString(near.FindString(part), "")), ",", ".", 1), 64)
		if err == nil && n <= 10 {
			most = max(most, n)
		}
	}
	return most
}

func levelOf(score float64) Level {
	switch {
	case score >= 9:
		return Critical
	case score >= 7:
		return High
	case score >= 4:
		return Medium
	}
	return Low
}
