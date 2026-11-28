package gosip

import (
	"encoding/binary"
	"net"
	"testing"

	"github.com/example/softphone/internal/media"
)

// fakeSTUN answers binding requests with 203.0.113.7:54321.
func fakeSTUN(t *testing.T) string {
	t.Helper()
	srv, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { srv.Close() })
	go func() {
		buf := make([]byte, 1500)
		for {
			n, from, err := srv.ReadFromUDP(buf)
			if err != nil || n < 20 {
				return
			}
			req := buf[:n]
			val := []byte{0, 0x01, byte(54321>>8) ^ 0x21, byte(54321&0xff) ^ 0x12, 203 ^ 0x21, 0 ^ 0x12, 113 ^ 0xA4, 7 ^ 0x42}
			res := make([]byte, 20, 32)
			binary.BigEndian.PutUint16(res[0:], 0x0101)
			binary.BigEndian.PutUint32(res[4:], 0x2112A442)
			copy(res[8:20], req[8:20])
			res = append(res, 0x00, 0x20, 0, 8)
			res = append(res, val...)
			binary.BigEndian.PutUint16(res[2:], uint16(len(res)-20))
			_, _ = srv.WriteToUDP(res, from)
		}
	}()
	return srv.LocalAddr().String()
}

// The STUN server must actually change what goes into SDP: that is the whole
// point of the setting, and it used to be stored and ignored.
func TestPublicAddrUsesStun(t *testing.T) {
	e := New()
	rs, err := media.Listen(30000, 30100)
	if err != nil {
		t.Fatal(err)
	}
	defer rs.Close()

	e.SetNAT(fakeSTUN(t), 0)
	ip, port := e.publicAddr(rs, "10.1.2.3")
	if ip != "203.0.113.7" || port != 54321 {
		t.Fatalf("got %s:%d, want the STUN mapping 203.0.113.7:54321", ip, port)
	}

	// No server configured (or unreachable) keeps the local address.
	e.SetNAT("", 0)
	ip, port = e.publicAddr(rs, "10.1.2.3")
	if ip != "10.1.2.3" || port != rs.LocalPort() {
		t.Fatalf("got %s:%d, want the local 10.1.2.3:%d", ip, port, rs.LocalPort())
	}

	e.SetNAT("127.0.0.1:1", 0) // nothing listens there
	ip, _ = e.publicAddr(rs, "10.1.2.3")
	if ip != "10.1.2.3" {
		t.Fatalf("an unreachable server must fall back, got %s", ip)
	}
}
