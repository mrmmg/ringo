//go:build linux || darwin

package gosip

import (
	"testing"

	"golang.org/x/sys/unix"

	"github.com/example/softphone/internal/media"
)

// The DSCP setting has to reach the media socket, not just the JSON file.
func TestMarkAppliesDSCPToTheMediaSocket(t *testing.T) {
	e := New()
	rs, err := media.Listen(31000, 31100)
	if err != nil {
		t.Fatal(err)
	}
	defer rs.Close()

	e.SetNAT("", 46) // EF
	e.mark(rs)

	rc, err := rs.Conn().SyscallConn()
	if err != nil {
		t.Fatal(err)
	}
	var tos int
	if err := rc.Control(func(fd uintptr) {
		tos, err = unix.GetsockoptInt(int(fd), unix.IPPROTO_IP, unix.IP_TOS)
	}); err != nil {
		t.Fatal(err)
	}
	if tos != 46<<2 {
		t.Fatalf("TOS = %d, want %d", tos, 46<<2)
	}
}
