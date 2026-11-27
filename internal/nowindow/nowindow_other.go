//go:build !windows

package nowindow

import "os/exec"

func hide(cmd *exec.Cmd) {}

func OpenConsole() {}
