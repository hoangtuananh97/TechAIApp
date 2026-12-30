//go:build !windows

package vectors

import "os/exec"

func hideWindow(*exec.Cmd) {}
