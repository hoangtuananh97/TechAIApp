package main

import (
	"bytes"
	"debug/macho"
	"os"
	"testing"
)

// macOS hides the microphone from a program that does not say what it is for. In the packaged app Info.plist says it.
func TestAPlainProgramSaysWhatTheMicrophoneIsFor(t *testing.T) {
	path, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	f, err := macho.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	s := f.Section("__info_plist")
	if s == nil {
		t.Fatal("the program carries no Info.plist")
	}
	if b, err := s.Data(); err != nil || !bytes.Contains(b, []byte("NSMicrophoneUsageDescription")) {
		t.Errorf("%s, %v", b, err)
	}
}
