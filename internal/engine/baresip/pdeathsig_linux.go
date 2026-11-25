package baresip

import (
	"os/exec"
	"syscall"
)

func setPdeathsig(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL} }
