package gosip

import (
	"context"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/example/softphone/internal/engine"
)

// A fake PBX sends an INVITE to our engine and we expect call_incoming to be
// raised and the call to STAY ringing (not be closed right away).
func TestIncomingInviteStaysRinging(t *testing.T) {
	e := New()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := e.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() {
		// the fake account has no PBX behind it: drop it so Stop() does not wait to unregister
		e.mu.Lock()
		delete(e.accounts, "a1")
		e.mu.Unlock()
		_ = e.Stop(ctx)
	}()
	e.mu.Lock()
	e.accounts["a1"] = &account{cfg: engine.AccountConfig{ID: "a1", Username: "300", Domain: "127.0.0.1", Port: 5060}}
	e.localIP = "127.0.0.1"
	e.mu.Unlock()
	if _, err := e.ensureClient("127.0.0.1", "300"); err != nil {
		t.Fatal(err)
	}
	evs, c := e.Subscribe()
	defer c()

	pbx, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer pbx.Close()
	sdp := "v=0\r\no=- 1 1 IN IP4 127.0.0.1\r\ns=x\r\nc=IN IP4 127.0.0.1\r\nt=0 0\r\nm=audio 40000 RTP/AVP 0 101\r\na=rtpmap:0 PCMU/8000\r\na=rtpmap:101 telephone-event/8000\r\n"
	inv := fmt.Sprintf("INVITE sip:300@127.0.0.1:%d SIP/2.0\r\nVia: SIP/2.0/UDP 127.0.0.1:%d;branch=z9hG4bKtest1\r\nMax-Forwards: 70\r\n"+
		"From: <sip:301@127.0.0.1>;tag=abc\r\nTo: <sip:300@127.0.0.1>\r\nCall-ID: incoming-test-1\r\nCSeq: 1 INVITE\r\n"+
		"Contact: <sip:301@127.0.0.1:%d>\r\nContent-Type: application/sdp\r\nContent-Length: %d\r\n\r\n%s",
		e.port, pbx.LocalAddr().(*net.UDPAddr).Port, pbx.LocalAddr().(*net.UDPAddr).Port, len(sdp), sdp)
	if _, err := pbx.WriteToUDP([]byte(inv), &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: e.port}); err != nil {
		t.Fatal(err)
	}

	got := map[engine.EventKind]bool{}
	deadline := time.After(2 * time.Second)
loop:
	for {
		select {
		case ev := <-evs:
			got[ev.Kind] = true
			if ev.Kind == engine.EvCallClosed {
				t.Fatalf("call closed right after the INVITE (code %d): it must keep ringing", ev.Code)
			}
		case <-deadline:
			break loop
		}
	}
	if !got[engine.EvCallIncoming] {
		t.Fatal("no call_incoming event")
	}
	// the fake PBX should have received 180 Ringing
	_ = pbx.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	buf := make([]byte, 2048)
	sawRinging := false
	for i := 0; i < 5; i++ {
		n, _, err := pbx.ReadFromUDP(buf)
		if err != nil {
			break
		}
		if strings.Contains(string(buf[:n]), "180") {
			sawRinging = true
		}
	}
	if !sawRinging {
		t.Fatal("PBX never received 180 Ringing")
	}

	// Decline the call and ACK the final response like a real PBX would, so the
	// server transaction ends now instead of waiting out its 32 s timer.
	rejected := make(chan error, 1)
	go func() { rejected <- e.Reject(ctx, "incoming-test-1", 603) }()
	_ = pbx.SetReadDeadline(time.Now().Add(2 * time.Second))
	for {
		n, _, err := pbx.ReadFromUDP(buf)
		if err != nil {
			t.Fatal("no 603 final response")
		}
		resp := string(buf[:n])
		if !strings.HasPrefix(resp, "SIP/2.0 603") {
			continue
		}
		to := ""
		for _, l := range strings.Split(resp, "\r\n") {
			if strings.HasPrefix(strings.ToLower(l), "to:") {
				to = strings.TrimSpace(l[3:])
			}
		}
		ack := fmt.Sprintf("ACK sip:300@127.0.0.1:%d SIP/2.0\r\nVia: SIP/2.0/UDP 127.0.0.1:%d;branch=z9hG4bKtest1\r\nMax-Forwards: 70\r\n"+
			"From: <sip:301@127.0.0.1>;tag=abc\r\nTo: %s\r\nCall-ID: incoming-test-1\r\nCSeq: 1 ACK\r\nContent-Length: 0\r\n\r\n",
			e.port, pbx.LocalAddr().(*net.UDPAddr).Port, to)
		_, _ = pbx.WriteToUDP([]byte(ack), &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: e.port})
		break
	}
	select {
	case err := <-rejected:
		if err != nil {
			t.Fatalf("Reject: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Reject still blocked 3 s after the PBX ACKed")
	}
}
