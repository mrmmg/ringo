package media

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Direction is the SDP media direction attribute.
type Direction string

const (
	SendRecv Direction = "sendrecv"
	SendOnly Direction = "sendonly"
	RecvOnly Direction = "recvonly"
	Inactive Direction = "inactive"
)

// Offer describes the audio media section we send or receive.
type Offer struct {
	IP        string
	Port      int
	Payloads  []uint8   // in preference order
	DTMFPT    uint8     // telephone-event payload type, 0 if none
	Direction Direction // default sendrecv
}

// BuildSDP renders a minimal audio-only SDP body.
func BuildSDP(o Offer, sessionID int64) []byte {
	var pts []string
	for _, p := range o.Payloads {
		pts = append(pts, strconv.Itoa(int(p)))
	}
	if o.DTMFPT != 0 {
		pts = append(pts, strconv.Itoa(int(o.DTMFPT)))
	}
	dir := o.Direction
	if dir == "" {
		dir = SendRecv
	}
	var b strings.Builder
	w := func(f string, a ...any) { fmt.Fprintf(&b, f+"\r\n", a...) }
	w("v=0")
	w("o=- %d %d IN IP4 %s", sessionID, sessionID, o.IP)
	w("s=softphone")
	w("c=IN IP4 %s", o.IP)
	w("t=0 0")
	w("m=audio %d RTP/AVP %s", o.Port, strings.Join(pts, " "))
	for _, p := range o.Payloads {
		if c, ok := ByPT(p); ok {
			w("a=rtpmap:%d %s/8000", p, c.Name)
		}
	}
	if o.DTMFPT != 0 {
		w("a=rtpmap:%d telephone-event/8000", o.DTMFPT)
		w("a=fmtp:%d 0-16", o.DTMFPT)
	}
	w("a=ptime:20")
	w("a=%s", dir)
	return []byte(b.String())
}

var ErrNoAudio = errors.New("sdp: no audio media")

// ParseSDP extracts the first audio media section.
func ParseSDP(body []byte) (Offer, error) {
	var o Offer
	o.Direction = SendRecv
	var inAudio, found bool
	var sessionIP string
	names := map[uint8]string{}
	var listed []uint8
	for _, line := range strings.Split(strings.ReplaceAll(string(body), "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if len(line) < 2 || line[1] != '=' {
			continue
		}
		val := line[2:]
		switch line[0] {
		case 'c':
			if f := strings.Fields(val); len(f) == 3 && f[1] == "IP4" {
				if inAudio {
					o.IP = f[2]
				} else {
					sessionIP = f[2]
				}
			}
		case 'm':
			inAudio = false
			if found {
				continue
			}
			f := strings.Fields(val)
			if len(f) < 4 || f[0] != "audio" {
				continue
			}
			port, err := strconv.Atoi(f[1])
			if err != nil {
				return o, fmt.Errorf("sdp: bad port: %w", err)
			}
			o.Port, inAudio, found = port, true, true
			for _, p := range f[3:] {
				if n, err := strconv.Atoi(p); err == nil && n >= 0 && n < 128 {
					listed = append(listed, uint8(n))
				}
			}
		case 'a':
			if !inAudio {
				continue
			}
			switch {
			case strings.HasPrefix(val, "rtpmap:"):
				f := strings.Fields(val[7:])
				if len(f) == 2 {
					if n, err := strconv.Atoi(f[0]); err == nil {
						names[uint8(n)] = strings.ToLower(strings.Split(f[1], "/")[0])
					}
				}
			case val == "sendrecv" || val == "sendonly" || val == "recvonly" || val == "inactive":
				o.Direction = Direction(val)
			}
		}
	}
	if !found {
		return o, ErrNoAudio
	}
	if o.IP == "" {
		o.IP = sessionIP
	}
	for _, p := range listed {
		if names[p] == "telephone-event" {
			o.DTMFPT = p
			continue
		}
		o.Payloads = append(o.Payloads, p)
	}
	return o, nil
}

// Negotiate picks the first of our supported codecs that the peer also offers.
func Negotiate(remote Offer, ours []uint8) (uint8, bool) {
	for _, mine := range ours {
		for _, theirs := range remote.Payloads {
			if mine == theirs {
				return mine, true
			}
		}
	}
	return 0, false
}
