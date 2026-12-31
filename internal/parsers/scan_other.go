// Changed for TechAIApp. Original: Emree - Local AI, see NOTICE.

//go:build !darwin

package parsers

// ReadsScans is false: this system brings no text recognition that knows Vietnamese.
func ReadsScans() bool { return false }

func wordsIn([]byte) ([]word, []way, error) { return nil, nil, &Error{Code: CodeScanned} }
