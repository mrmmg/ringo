// Package autostart registers the app to launch at user login (per OS).
package autostart

import (
	"errors"
	"os"
	"strings"
)

// Args passed on autostart so the app can start minimized to the tray.
const Arg = "--minimized"

// exe resolves the running binary; autostart pointing at a `go run` temp file would be useless.
func exe() (string, error) {
	p, err := os.Executable()
	if err != nil {
		return "", err
	}
	if strings.Contains(p, "go-build") {
		return "", errors.New("autostart needs an installed build, not `go run`")
	}
	return p, nil
}

// quote wraps a path for a Exec/registry command line.
func quote(p string) string { return `"` + strings.ReplaceAll(p, `"`, `\"`) + `"` }
