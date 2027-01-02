package main

// Without this text macOS offers no microphone to the page. The packaged app has its own Info.plist, which counts there; this one is for a
// program that runs without a package, as with go run.

// #cgo LDFLAGS: -Wl,-sectcreate,__TEXT,__info_plist,${SRCDIR}/plain.plist
import "C"
