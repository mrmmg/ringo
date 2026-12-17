// Package logging sends slog and the standard log package to <dir>/app.log
// (and stderr), so users and developers always have a file to look at.
package logging

import (
	"io"
	"log"
	"log/slog"
	"os"
	"path/filepath"
)

const maxSize = 5 << 20 // rotate once at 5 MiB, keeping one previous file

// Setup installs the default slog logger. The returned func closes the file.
func Setup(dir string, level *slog.LevelVar) func() {
	var w io.Writer = os.Stderr
	closeFn := func() {}
	path := filepath.Join(dir, "app.log")
	if st, err := os.Stat(path); err == nil && st.Size() > maxSize {
		_ = os.Rename(path, path+".1")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err == nil {
		w = io.MultiWriter(os.Stderr, f)
		closeFn = func() { _ = f.Close() }
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: level})))
	// Legacy log.Printf calls land in the same file at info level.
	log.SetOutput(w)
	if err != nil {
		slog.Error("log file unavailable, logging to stderr only", "path", path, "err", err)
	}
	return closeFn
}
