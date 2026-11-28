//go:build windows

package media

import (
	"net"

	"golang.org/x/sys/windows"
)

// SetDSCP marks outgoing packets on conn with a DSCP value (0-63), which the IP
// header carries as TOS >> 2.
func SetDSCP(conn *net.UDPConn, dscp int) error {
	if dscp <= 0 {
		return nil
	}
	if dscp > 63 {
		dscp = 63
	}
	rc, err := conn.SyscallConn()
	if err != nil {
		return err
	}
	var serr error
	if err := rc.Control(func(fd uintptr) {
		serr = windows.SetsockoptInt(windows.Handle(fd), windows.IPPROTO_IP, windows.IP_TOS, dscp<<2)
	}); err != nil {
		return err
	}
	return serr
}
