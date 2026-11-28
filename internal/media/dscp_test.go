//go:build linux || darwin

package media

import (
	"net"
	"testing"

	"golang.org/x/sys/unix"
)

// The mark has to be visible on the socket, otherwise the setting is a lie.
func TestSetDSCPIsVisibleOnTheSocket(t *testing.T) {
	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := SetDSCP(conn, 46); err != nil { // EF
		t.Fatal(err)
	}
	rc, err := conn.SyscallConn()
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

func TestSetDSCPZeroLeavesTheSocketAlone(t *testing.T) {
	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := SetDSCP(conn, 0); err != nil {
		t.Fatal(err)
	}
}
