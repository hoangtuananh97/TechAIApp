package api

import (
	"errors"
	"testing"

	"localai/internal/speech"
)

func TestEveryErrorOfTheSpeechEngineHasItsWords(t *testing.T) {
	for code, want := range map[string]string{
		speech.CodeMissing: "speech_missing", speech.CodeSmall: "speech_small_missing", speech.CodeModel: "speech_model", speech.CodeMemory: "no_memory", speech.CodeSound: "sound_unusable", speech.CodeLanguage: "speech_language",
		speech.CodeDevice: "speech_failed", speech.CodeCrashed: "speech_failed", speech.CodeTime: "speech_failed", speech.CodeFailed: "speech_failed",
	} {
		if f := failure(errors.Join(&speech.Error{Code: code})); f.Code != want || f.Message == "" {
			t.Errorf("%s: %+v, want %s", code, f, want)
		}
	}
	if f := failure(speech.ErrClosed); f.Code != "speech_failed" {
		t.Errorf("%+v", f)
	}
}
