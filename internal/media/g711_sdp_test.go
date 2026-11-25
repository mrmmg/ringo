package media

import (
	"math"
	"testing"
)

func TestG711RoundTrip(t *testing.T) {
	for _, c := range []Codec{PCMU, PCMA} {
		for v := -32000; v <= 32000; v += 97 {
			got := int(c.Decode(c.Encode([]int16{int16(v)}))[0])
			tol := math.Abs(float64(v))*0.07 + 64 // companding error bound
			if math.Abs(float64(got-v)) > tol {
				t.Fatalf("%s: %d -> %d (tol %.0f)", c.Name, v, got, tol)
			}
		}
	}
}

func TestG711KnownVectors(t *testing.T) {
	if b := EncodePCMU(0); b != 0xff {
		t.Fatalf("pcmu(0)=%#x", b)
	}
	if b := EncodePCMA(0); b != 0xd5 {
		t.Fatalf("pcma(0)=%#x", b)
	}
}

func TestSDPRoundTrip(t *testing.T) {
	body := BuildSDP(Offer{IP: "10.0.0.5", Port: 4000, Payloads: []uint8{0, 8}, DTMFPT: 101}, 42)
	o, err := ParseSDP(body)
	if err != nil {
		t.Fatal(err)
	}
	if o.IP != "10.0.0.5" || o.Port != 4000 || len(o.Payloads) != 2 || o.DTMFPT != 101 || o.Direction != SendRecv {
		t.Fatalf("%+v", o)
	}
}

func TestSDPAsteriskStyle(t *testing.T) {
	body := "v=0\r\no=root 1 1 IN IP4 203.0.113.10\r\ns=Asterisk\r\nc=IN IP4 203.0.113.10\r\nt=0 0\r\n" +
		"m=audio 12000 RTP/AVP 8 0 101\r\na=rtpmap:8 PCMA/8000\r\na=rtpmap:0 PCMU/8000\r\na=rtpmap:101 telephone-event/8000\r\na=sendonly\r\n"
	o, err := ParseSDP([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	if o.Port != 12000 || o.DTMFPT != 101 || o.Direction != SendOnly {
		t.Fatalf("%+v", o)
	}
	if pt, ok := Negotiate(o, []uint8{0, 8}); !ok || pt != 0 {
		t.Fatalf("negotiate: %d %v", pt, ok)
	}
}

func TestSDPNoAudio(t *testing.T) {
	if _, err := ParseSDP([]byte("v=0\r\nm=video 1 RTP/AVP 96\r\n")); err == nil {
		t.Fatal("want error")
	}
	if _, err := ParseSDP([]byte("garbage")); err == nil {
		t.Fatal("want error")
	}
}
