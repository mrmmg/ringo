//go:build !linux

package baresip

import "os/exec"

// shortcut: no parent-death signal on this OS; Stop() on quit is the only cleanup (T-032).
func setPdeathsig(*exec.Cmd) {}
