package parsers

import (
	"bytes"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
	xunicode "golang.org/x/text/encoding/unicode"
	"golang.org/x/text/unicode/norm"
)

var bom = []byte{0xEF, 0xBB, 0xBF}

// Decode returns the text of a plain text file and its encoding. It needs no worker, since nothing is unpacked.
func Decode(b []byte) (text, encoding string, err error) { return decode(b) }

// decode finds the encoding of a text file. golang.org/x/text knows Windows-1258 but not TCVN3 or VNI,
// so those two are recognised and refused: read as Windows-1258 they would give nonsense without any error. The same goes for Chinese and Korean.
func decode(b []byte) (text, encoding string, err error) {
	switch {
	case bytes.HasPrefix(b, bom):
		b = b[3:]
		if !utf8.Valid(b) {
			return "", "", &Error{Code: CodeEncoding}
		}
		return string(b), "utf-8-bom", nil
	case bytes.HasPrefix(b, []byte{0xFF, 0xFE}), bytes.HasPrefix(b, []byte{0xFE, 0xFF}):
		return utf16(b, xunicode.LittleEndian, xunicode.ExpectBOM)
	}
	if n := bytes.Count(b, []byte{0}); n > 0 {
		// Text has no zero bytes. In UTF-16 without a mark they are the high halves of plain letters.
		even := 0
		for i := 0; i < len(b); i += 2 {
			if b[i] == 0 {
				even++
			}
		}
		if n < len(b)/10 {
			return "", "", &Error{Code: CodeEncoding}
		}
		order := xunicode.LittleEndian
		if even > n/2 {
			order = xunicode.BigEndian
		}
		return utf16(b, order, xunicode.IgnoreBOM)
	}
	if utf8.Valid(b) {
		return string(b), "utf-8", nil
	}
	if text, encoding = oldJapanese(b); encoding != "" {
		return text, encoding, nil
	}
	out, err := charmap.Windows1258.NewDecoder().Bytes(b)
	if err != nil {
		return "", "", &Error{Code: CodeEncoding}
	}
	text = norm.NFC.String(string(out))
	if eastAsian(b) {
		return "", "", &Error{Code: CodeEncoding}
	}
	if code := doubt(text); code != "" {
		return "", "", &Error{Code: code}
	}
	return text, "windows-1258", nil
}

func utf16(b []byte, order xunicode.Endianness, mark xunicode.BOMPolicy) (string, string, error) {
	out, err := xunicode.UTF16(order, mark).NewDecoder().Bytes(b)
	if err != nil || bytes.ContainsRune(out, 0) {
		return "", "", &Error{Code: CodeEncoding}
	}
	return string(out), "utf-16", nil
}

// oldJapanese reads EUC-JP and Shift-JIS. Many bytes that mean something else can be read as them too, so the signs must also stand as they do in Japanese.
func oldJapanese(b []byte) (text, encoding string) {
	if !inPairs(b) {
		if standsLikeJapanese(b) {
			if s, ok := strictly(japanese.ShiftJIS, b); ok {
				return s, "shift_jis"
			}
		}
		return "", ""
	}
	// Chinese and Korean use the same bytes. Only Japanese has kana, about every second sign of it.
	if s, ok := strictly(japanese.EUCJP, b); ok {
		kana, all := 0, 0
		for _, r := range s {
			if r >= 0x80 {
				all++
			}
			if r >= 0x3041 && r <= 0x30FF {
				kana++
			}
		}
		if kana*10 > all {
			return s, "euc-jp"
		}
	}
	return "", ""
}

// inPairs says whether every row of high bytes can be cut in twos, as in EUC-JP and in most Chinese and Korean files.
func inPairs(b []byte) bool {
	for i := 0; i < len(b); i++ {
		if b[i] < 0x80 {
			continue
		}
		if b[i] == 0x8F { // three bytes for a seldom sign
			i++
		}
		if i+1 >= len(b) || b[i] < 0xA1 && b[i] != 0x8E || b[i+1] < 0xA1 {
			return false
		}
		i++
	}
	return true
}

func strictly(e encoding.Encoding, b []byte) (string, bool) {
	out, err := e.NewDecoder().Bytes(b)
	return string(out), err == nil && !bytes.ContainsRune(out, utf8.RuneError)
}

// standsLikeJapanese looks at bytes that can be read as Shift-JIS. In Vietnamese or French ones the signs stand alone, or are all seldom ones, beside
// plain letters. In Chinese or Korean ones half-width kana stand right beside other signs. Japanese has very little of this.
func standsLikeJapanese(b []byte) bool {
	const plain, letter, half, kana, quote, wide, seldom = 0, 1, 2, 3, 4, 5, 6
	kinds := make([]byte, 0, len(b))
	for i := 0; i < len(b); i++ {
		c := b[i]
		switch {
		case c == 0x80:
			return false
		case c < 0x80 && unicode.IsLetter(rune(c)):
			kinds = append(kinds, letter)
			continue
		case c < 0x80:
			kinds = append(kinds, plain)
			continue
		case c >= 0xA1 && c <= 0xDF:
			kinds = append(kinds, half)
			continue
		case c == 0x83 || c == 0x82 && i+1 < len(b) && b[i+1] >= 0x9F:
			kinds = append(kinds, kana)
		case c >= 0xE0:
			kinds = append(kinds, seldom)
		case c >= 0x91 && c <= 0x94 && i+1 < len(b) && b[i+1] < 0x80 && unicode.IsLetter(rune(b[i+1])): // in Windows a curly quote and a letter: "’s"
			kinds = append(kinds, quote)
		default:
			kinds = append(kinds, wide)
		}
		i++ // the second byte
	}
	signs, odd := 0, 0
	for i := 0; i < len(kinds); i++ {
		if kinds[i] < half {
			continue
		}
		from := i
		for i < len(kinds) && kinds[i] >= half {
			i++
		}
		run := kinds[from:i]
		signs += len(run)
		beside := from > 0 && kinds[from-1] == letter || i < len(kinds) && kinds[i] == letter
		only := func(kind byte) bool { return !slices.ContainsFunc(run, func(k byte) bool { return k != kind }) }
		if only(seldom) || only(quote) || only(half) && (beside || len(run) == 1) || len(run) == 1 && beside && run[0] != kana {
			odd += len(run)
			continue
		}
		for k := 1; k < len(run); k++ {
			if (run[k-1] == half) != (run[k] == half) && run[k-1] != kana && run[k] != kana {
				odd += 2
			}
		}
	}
	return odd*5 < signs
}

// eastAsian is true for bytes that look like an old Chinese, Japanese or Korean encoding. Those write each sign with two bytes, most of them
// high, so high bytes come in long rows. In Vietnamese and other Latin text they stand alone or in twos between plain letters.
func eastAsian(b []byte) bool {
	high, inRows, row, first := 0, 0, 0, byte(0)
	for _, c := range append(b[:len(b):len(b)], 0) {
		if c >= 0x80 {
			if high++; row == 0 {
				first = c
			}
			row++
			continue
		}
		if row >= 4 && !(row == 4 && (first == 0xF0 || first == 0xD0)) { // "đườ" has four in Vietnamese
			inRows += row
		}
		row = 0
	}
	return inRows*3 > high
}

// doubt looks at text read as Windows-1258. TCVN3 puts signs such as "µ" and "¸" where letters belong. VNI writes a second letter after each vowel, such as "aø" and "eä".
func doubt(s string) string {
	letters, signs, pairs, words := 0, 0, 0, 0
	prev := ' '
	for i, r := range s {
		if unicode.IsLetter(r) && !unicode.IsLetter(prev) {
			words++
		}
		if r >= 0x80 {
			next, _ := utf8.DecodeRuneInString(s[i+utf8.RuneLen(r):])
			switch {
			case unicode.IsLetter(r) && r != 'µ' && r != 'ª' && r != 'º':
				letters++
				if strings.ContainsRune("äöïøûåëÄÖÏØÛÅË", r) && strings.ContainsRune("aeiouyAEIOUY", prev) {
					pairs++
				}
			case strings.ContainsRune("“”‘’„‚‹›–—…•«»°€£©®™§·\u00a0×²³±¿", r):
			case unicode.IsLetter(prev) || unicode.IsLetter(next): // in TCVN3 it is part of a word
				signs++
			}
		}
		prev = r
	}
	if signs*10 > letters+signs || pairs*100 > 15*letters && (pairs*5 > words || pairs > 1 && pairs*10 > words) { // a name such as "Zoë" is no VNI
		return CodeOldViet
	}
	return ""
}
