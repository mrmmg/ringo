package media

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"time"
)

const stunMagicCookie uint32 = 0x2112A442

// MappedAddr asks a STUN server for the address the outside world sees for this
// socket. The request is sent from the socket itself, so the answer is the
// mapping of exactly that port — the only value that is useful in SDP.
//
// ponytail: packets that arrive while we wait are read and dropped. Calls only
// ask before media starts (dial, answer), so there is nothing to lose; if that
// ever changes, hand the socket a pre-read queue instead.
func MappedAddr(conn *net.UDPConn, server string, timeout time.Duration) (string, int, error) {
	if conn == nil {
		return "", 0, errors.New("stun: no socket")
	}
	if _, _, err := net.SplitHostPort(server); err != nil {
		server = net.JoinHostPort(server, "3478")
	}
	raddr, err := net.ResolveUDPAddr("udp4", server)
	if err != nil {
		return "", 0, fmt.Errorf("stun: resolve %s: %w", server, err)
	}
	req := make([]byte, 20)
	binary.BigEndian.PutUint16(req[0:], 0x0001) // binding request
	binary.BigEndian.PutUint32(req[4:], stunMagicCookie)
	txid := req[8:20]
	if _, err := rand.Read(txid); err != nil {
		return "", 0, err
	}

	deadline := time.Now().Add(timeout)
	_ = conn.SetReadDeadline(deadline)
	defer func() { _ = conn.SetReadDeadline(time.Time{}) }()
	if _, err := conn.WriteToUDP(req, raddr); err != nil {
		return "", 0, fmt.Errorf("stun: send: %w", err)
	}

	buf := make([]byte, 1500)
	for {
		n, _, err := conn.ReadFromUDP(buf)
		if err != nil {
			return "", 0, fmt.Errorf("stun: %s: %w", server, err)
		}
		p := buf[:n]
		if n < 20 || binary.BigEndian.Uint32(p[4:]) != stunMagicCookie || !bytes.Equal(p[8:20], txid) {
			continue // not the answer to this request
		}
		if binary.BigEndian.Uint16(p[0:]) != 0x0101 {
			return "", 0, fmt.Errorf("stun: unexpected response type 0x%04x", binary.BigEndian.Uint16(p[0:]))
		}
		ip, port, ok := parseMapped(p)
		if !ok {
			return "", 0, errors.New("stun: no mapped address in the response")
		}
		return ip, port, nil
	}
}

// parseMapped walks the attributes looking for XOR-MAPPED-ADDRESS, falling back
// to the legacy MAPPED-ADDRESS. IPv4 only: SIP over IPv6 does not need STUN for
// address discovery here.
func parseMapped(p []byte) (string, int, bool) {
	end := 20 + int(binary.BigEndian.Uint16(p[2:]))
	if end > len(p) {
		end = len(p)
	}
	for off := 20; off+4 <= end; {
		typ := binary.BigEndian.Uint16(p[off:])
		l := int(binary.BigEndian.Uint16(p[off+2:]))
		if off+4+l > end {
			return "", 0, false
		}
		v := p[off+4 : off+4+l]
		if len(v) >= 8 && v[1] == 0x01 { // family IPv4
			switch typ {
			case 0x0020: // XOR-MAPPED-ADDRESS
				ip := net.IP(append([]byte{}, v[4:8]...))
				for i := range ip {
					ip[i] ^= byte(stunMagicCookie >> (24 - 8*uint(i)))
				}
				return ip.String(), int(binary.BigEndian.Uint16(v[2:]) ^ 0x2112), true
			case 0x0001: // MAPPED-ADDRESS (RFC 3489 servers)
				return net.IP(v[4:8]).String(), int(binary.BigEndian.Uint16(v[2:])), true
			}
		}
		off += 4 + l
		off += (4 - off%4) % 4 // attributes are padded to 4 bytes
	}
	return "", 0, false
}
