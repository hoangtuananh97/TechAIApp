package logging

import (
	"errors"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"syscall"
)

var (
	quoted = regexp.MustCompile("\"[^\"]*(?:\"|$)|(?:^|[\\s(])'[^']*(?:'|$)|[“‘«`][^”’»`]*(?:[”’»`]|$)")
	plain  = regexp.MustCompile(`^[(\[]?([A-Za-z][A-Za-z_-]*|\d{1,6})[)\],:;.]*$`)
)

// longest is what valueShape lets through.
const longest = 64

// Words logs a message of a program. What is quoted, a path, a file name or not plain English is left out, because it may be the person's.
func Words(key, text string) Field { return ID(key, cleaned(text, longest)) }

func cleaned(text string, most int) string {
	var out []string
	for _, w := range strings.Fields(quoted.ReplaceAllString(text, " ")) {
		if m := plain.FindStringSubmatch(w); m != nil {
			out = append(out, m[1])
		}
	}
	s := strings.Join(out, "_")
	return s[:min(len(s), most)]
}

// Why logs the cause at the bottom of an error. What was added on the way up often names a file, so only the kind of step is kept.
func Why(err error) Field {
	var steps []string
	for {
		switch e := err.(type) {
		case *fs.PathError:
			steps = append(steps, e.Op)
		case *os.LinkError:
			steps = append(steps, e.Op)
		case *os.SyscallError:
			steps = append(steps, e.Syscall)
		case *url.Error:
			steps = append(steps, e.Op)
		case *exec.Error:
			steps = append(steps, "exec")
		case syscall.Errno: // its words differ from system to system and follow the language of Windows
			n := "errno_" + strconv.FormatUint(uint64(e), 10) // past the filter, which takes long numbers for the person's
			if s := cleaned(strings.Join(steps, " "), longest-len(n)-1); s != "" {
				n = s + "_" + n
			}
			return ID("why", n)
		}
		next := errors.Unwrap(err)
		if many, ok := err.(interface{ Unwrap() []error }); ok && len(many.Unwrap()) > 0 {
			next = many.Unwrap()[0]
		}
		if next == nil {
			return Words("why", strings.Join(append(steps, err.Error()), " "))
		}
		err = next
	}
}
