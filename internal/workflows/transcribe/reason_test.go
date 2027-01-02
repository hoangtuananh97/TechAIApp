package transcribe

import (
	"testing"

	"localai/internal/speech"
)

func TestAMissingEngineIsNoMistakeOfTheModel(t *testing.T) {
	for code, want := range map[string]string{speech.CodeMissing: "no_engine", speech.CodeSmall: "no_engine", speech.CodeMemory: "no_memory", speech.CodeLanguage: "language", speech.CodeCrashed: "engine"} {
		if got := reason(&speech.Error{Code: code}); got != want {
			t.Errorf("%s: %s, want %s", code, got, want)
		}
	}
}
