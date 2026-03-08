package process

import (
	"log/slog"
	"os"
	"os/exec"
	"time"
)

type Manager struct {
	cmd       *exec.Cmd
	lastStart time.Time
}

func NewManager() *Manager {
	return &Manager{}
}

func (m *Manager) Start(command string) error {

	if time.Since(m.lastStart) < 2*time.Second {
		slog.Warn("restart loop detected, skipping restart")
		return nil
	}

	slog.Info("starting server", "command", command)

	cmd := exec.Command("cmd", "/C", command)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Start()
	if err != nil {
		return err
	}

	m.cmd = cmd
	m.lastStart = time.Now()

	return nil
}

func (m *Manager) Stop() {

	if m.cmd == nil || m.cmd.Process == nil {
		return
	}

	slog.Info("stopping server")

	pid := m.cmd.Process.Pid

	exec.Command("taskkill", "/PID", string(rune(pid)), "/T", "/F").Run()
}