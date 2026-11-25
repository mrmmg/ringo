package baresip

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

// FreeLoopbackPort asks the OS for an unused 127.0.0.1 port (T-035).
func FreeLoopbackPort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

// Supervisor runs the sidecar and restarts it with backoff on crash.
// The config dir holds no accounts: they are pushed at runtime.
type Supervisor struct {
	Binary    string
	ConfigDir string
	Port      int

	mu     sync.Mutex
	cmd    *exec.Cmd
	cancel context.CancelFunc
}

func (s *Supervisor) writeConfig() error {
	if err := os.MkdirAll(s.ConfigDir, 0o700); err != nil {
		return err
	}
	cfg := fmt.Sprintf("ctrl_tcp_listen 127.0.0.1:%d\nmodule_path /usr/lib/baresip/modules\nmodule ctrl_tcp.so\nmodule g711.so\nmodule opus.so\nmodule account.so\n", s.Port)
	if err := os.WriteFile(filepath.Join(s.ConfigDir, "config"), []byte(cfg), 0o600); err != nil {
		return err
	}
	// accounts file intentionally empty
	return os.WriteFile(filepath.Join(s.ConfigDir, "accounts"), nil, 0o600)
}

// Run blocks, keeping the sidecar alive until ctx ends.
func (s *Supervisor) Run(ctx context.Context) error {
	if err := s.writeConfig(); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	s.mu.Lock()
	s.cancel = cancel
	s.mu.Unlock()
	backoff := 500 * time.Millisecond
	for ctx.Err() == nil {
		cmd := exec.CommandContext(ctx, s.Binary, "-f", s.ConfigDir, "-d")
		setPdeathsig(cmd) // child dies with parent (Linux)
		started := time.Now()
		if err := cmd.Start(); err == nil {
			s.mu.Lock()
			s.cmd = cmd
			s.mu.Unlock()
			_ = cmd.Wait()
		}
		if time.Since(started) > 10*time.Second {
			backoff = 500 * time.Millisecond
		}
		select {
		case <-ctx.Done():
		case <-time.After(backoff):
		}
		if backoff < 8*time.Second {
			backoff *= 2
		}
	}
	return nil
}

func (s *Supervisor) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel != nil {
		s.cancel()
	}
}
