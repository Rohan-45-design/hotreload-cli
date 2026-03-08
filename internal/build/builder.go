package build

import (
	"context"
	"log/slog"
	"os"
	"os/exec"
)

type Builder struct {
	Command string
	cancel  context.CancelFunc
}

func New(command string) *Builder {
	return &Builder{
		Command: command,
	}
}

func (b *Builder) Run() error {

	ctx, cancel := context.WithCancel(context.Background())
	b.cancel = cancel

	slog.Info("running build", "command", b.Command)

	cmd := exec.CommandContext(ctx, "cmd", "/C", b.Command)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func (b *Builder) Cancel() {
	if b.cancel != nil {
		slog.Warn("cancelling running build")
		b.cancel()
	}
}