package knowledge

import (
	"slices"
	"strings"
)

// irregular are words of offices whose forms follow no rule. "men" is none of them: it is a word of Vietnamese too.
var irregular = map[string]string{
	"children": "child", "people": "person", "women": "woman", "agreed": "agre", "paid": "pay", "sent": "send", "sold": "sell", "bought": "buy", "made": "make", "held": "hold", "kept": "keep", "written": "writ",
}

// root takes the endings off an English word, so that "company" finds "companies" and "signed" finds "sign". It only has to give the same for all forms,
// not a real word. No syllable of Vietnamese ends like this, not even without accents, so those stay as they are.
func root(w string) string {
	if r, ok := irregular[w]; ok {
		return r
	}
	if len(w) < 4 || strings.ContainsFunc(w, func(r rune) bool { return r < 'a' || r > 'z' }) {
		return w
	}
	ends := func(all ...string) bool {
		return slices.ContainsFunc(all, func(s string) bool { return strings.HasSuffix(w, s) })
	}
	switch {
	case len(w) > 4 && ends("ies", "ied"):
		return w[:len(w)-3] + "y"
	case ends("sses", "xes", "ches", "shes"):
		w = w[:len(w)-2]
	case ends("s") && !ends("ss", "us", "is"):
		w = w[:len(w)-1]
	case ends("ing"):
		w = verb(w, w[:len(w)-3])
	case ends("ed") && !ends("eed"):
		w = verb(w, w[:len(w)-2])
	}
	if len(w) > 4 && ends("e") || len(w) > 5 && ends("ll") { // "receive" and "receiving", "control" and "controlled"
		w = w[:len(w)-1]
	}
	return w
}

// verb is what stands before the ending of a verb, as it is written without one.
func verb(whole, w string) string {
	vowel := func(i int) bool { return i >= 0 && strings.IndexByte("aeiouy", w[i]) >= 0 }
	n := len(w)
	switch {
	case n < 2 || !strings.ContainsAny(w, "aeiouy"): // "thing"
		return whole
	case n > 3 && w[n-1] == w[n-2] && strings.IndexByte("aeiouylsz", w[n-1]) < 0: // "planning"
		return w[:n-1]
	case n <= 3 && !vowel(n-1) && vowel(n-2) && !vowel(n-3) && strings.IndexByte("wx", w[n-1]) < 0: // "hiring"
		return w + "e"
	}
	return w
}
