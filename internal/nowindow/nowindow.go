package nowindow

import (
	"context"
	"os"
	"os/exec"
)

const Env = "FORMLEDGER_ENGINE_WINDOWED"

func Shown() bool { return os.Getenv(Env) == "0" }

func Command(name string, arg ...string) *exec.Cmd {
	cmd := exec.Command(name, arg...)
	if !Shown() {
		hide(cmd)
	}
	return cmd
}

func CommandContext(ctx context.Context, name string, arg ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, arg...)
	if !Shown() {
		hide(cmd)
	}
	return cmd
}
