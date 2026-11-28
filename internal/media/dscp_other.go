//go:build !linux && !darwin && !freebsd && !netbsd && !openbsd && !dragonfly && !solaris && !windows

package media

import "net"

// SetDSCP is a no-op where the build has no known TOS socket option.
func SetDSCP(*net.UDPConn, int) error { return nil }
