package media

import (
	"encoding/binary"
	"net"
	"testing"
	"time"
)

// fakeSTUN answers one request with the given attribute type (0x0020 XOR or
// 0x0001 legacy) and address.
func fakeSTUN(t *testing.T, attr uint16, ip net.IP, port int) *net.UDPAddr {
	t.Helper()
	srv, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { srv.Close() })
	go func() {
		buf := make([]byte, 1500)
		n, from, err := srv.ReadFromUDP(buf)
		if err != nil || n < 20 {
			return
		}
		req := buf[:n]
		val := make([]byte, 8)
		val[1] = 0x01 // IPv4
		binary.BigEndian.PutUint16(val[2:], uint16(port))
		copy(val[4:], ip.To4())
		if attr == 0x0020 {
			binary.BigEndian.PutUint16(val[2:], uint16(port)^0x2112)
			ip4 := ip.To4()
			for i := 0; i < 4; i++ {
				val[4+i] = ip4[i] ^ byte(stunMagicCookie>>(24-8*uint(i)))
			}
		}
		res := make([]byte, 20, 20+12)
		binary.BigEndian.PutUint16(res[0:], 0x0101) // binding success
		binary.BigEndian.PutUint32(res[4:], stunMagicCookie)
		copy(res[8:20], req[8:20]) // echo the transaction id
		res = append(res, byte(attr>>8), byte(attr), 0, 8)
		res = append(res, val...)
		binary.BigEndian.PutUint16(res[2:], uint16(len(res)-20))
		_, _ = srv.WriteToUDP(res, from)
	}()
	return srv.LocalAddr().(*net.UDPAddr)
}

func TestMappedAddrXOR(t *testing.T) {
	srv := fakeSTUN(t, 0x0020, net.IPv4(203, 0, 113, 7), 54321)
	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ip, port, err := MappedAddr(conn, srv.String(), 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if ip != "203.0.113.7" || port != 54321 {
		t.Fatalf("got %s:%d", ip, port)
	}
}

func TestMappedAddrLegacy(t *testing.T) {
	srv := fakeSTUN(t, 0x0001, net.IPv4(198, 51, 100, 9), 40000)
	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ip, port, err := MappedAddr(conn, srv.String(), 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if ip != "198.51.100.9" || port != 40000 {
		t.Fatalf("got %s:%d", ip, port)
	}
}

func TestMappedAddrTimesOut(t *testing.T) {
	srv, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, _, err := MappedAddr(conn, srv.LocalAddr().String(), 200*time.Millisecond); err == nil {
		t.Fatal("expected a timeout error")
	}
}
