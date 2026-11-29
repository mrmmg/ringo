package media

import (
	"errors"
	"math/rand"
	"net"
	"sync"
	"time"

	"github.com/pion/rtp"
)

const (
	FrameSamples = 160 // 20 ms at 8 kHz
	frameDur     = 20 * time.Millisecond
)

// PCMSource supplies 20 ms microphone frames; PCMSink plays received frames.
type PCMSource interface{ ReadFrame() []int16 }
type PCMSink interface{ WriteFrame([]int16) }

// FrameProcessor cleans outgoing microphone frames in place (see Processor).
type FrameProcessor interface{ Process([]int16) }

// Session is one RTP media stream for a call.
type Session struct {
	conn   *net.UDPConn
	remote *net.UDPAddr
	codec  Codec
	dtmfPT uint8
	proc   FrameProcessor

	mu     sync.Mutex
	src    PCMSource
	sink   PCMSink
	muted  bool
	held   bool
	seq    uint16
	ts     uint32
	ssrc   uint32
	jb     [][]int16
	closed chan struct{}
	once   sync.Once
	wg     sync.WaitGroup

	// OnDTMF is called for each received RFC 2833 digit (once per key press).
	OnDTMF   func(digit rune)
	lastDTMF uint32
}

// Listen opens the local RTP socket. Use LocalPort() in the SDP.
func Listen(minPort, maxPort int) (*Session, error) {
	for i := 0; i < 100; i++ {
		p := minPort + rand.Intn(maxPort-minPort+1)
		p &^= 1 // even ports for RTP
		c, err := net.ListenUDP("udp4", &net.UDPAddr{Port: p}) // SDP advertises IPv4 only; a dual-stack socket ignores IP_TOS on macOS
		if err == nil {
			return &Session{conn: c, ssrc: rand.Uint32(), seq: uint16(rand.Uint32()), ts: rand.Uint32(), closed: make(chan struct{})}, nil
		}
	}
	return nil, errors.New("rtp: no free port in range")
}

func (s *Session) LocalPort() int { return s.conn.LocalAddr().(*net.UDPAddr).Port }

// Conn exposes the socket so callers can mark DSCP or ask a STUN server for the
// public mapping of this exact port before media starts.
func (s *Session) Conn() *net.UDPConn { return s.conn }

// SetProcessor installs the microphone DSP chain (nil disables it).
func (s *Session) SetProcessor(p FrameProcessor) { s.mu.Lock(); s.proc = p; s.mu.Unlock() }

// Start begins sending and receiving. Source/sink may be nil (silence/discard).
func (s *Session) Start(remote *net.UDPAddr, c Codec, dtmfPT uint8, src PCMSource, sink PCMSink) {
	s.mu.Lock()
	s.remote, s.codec, s.dtmfPT, s.src, s.sink = remote, c, dtmfPT, src, sink
	s.mu.Unlock()
	s.wg.Add(2)
	go s.sendLoop()
	go s.recvLoop()
}

func (s *Session) SetMuted(m bool) { s.mu.Lock(); s.muted = m; s.mu.Unlock() }
func (s *Session) SetHeld(h bool)  { s.mu.Lock(); s.held = h; s.mu.Unlock() }

func (s *Session) Close() {
	s.once.Do(func() {
		close(s.closed)
		_ = s.conn.Close()
	})
	s.wg.Wait()
}

func (s *Session) send(p *rtp.Packet) {
	b, err := p.Marshal()
	if err != nil {
		return
	}
	_, _ = s.conn.WriteToUDP(b, s.remote)
}

func (s *Session) sendLoop() {
	defer s.wg.Done()
	t := time.NewTicker(frameDur)
	defer t.Stop()
	first := true
	for {
		select {
		case <-s.closed:
			return
		case <-t.C:
		}
		s.mu.Lock()
		held, muted, src, c, proc := s.held, s.muted, s.src, s.codec, s.proc
		s.mu.Unlock()
		if held {
			continue
		}
		pcm := make([]int16, FrameSamples)
		if src != nil && !muted {
			// Copy: the ring buffer must not be filtered in place, it is reused.
			if f := src.ReadFrame(); len(f) == FrameSamples {
				copy(pcm, f)
			}
		}
		if proc != nil {
			proc.Process(pcm)
		}
		s.mu.Lock()
		p := &rtp.Packet{Header: rtp.Header{Version: 2, PayloadType: c.PT, SequenceNumber: s.seq,
			Timestamp: s.ts, SSRC: s.ssrc, Marker: first}, Payload: c.Encode(pcm)}
		s.seq++
		s.ts += FrameSamples
		s.mu.Unlock()
		first = false
		s.send(p)
	}
}

func (s *Session) recvLoop() {
	defer s.wg.Done()
	buf := make([]byte, 1500)
	for {
		n, _, err := s.conn.ReadFromUDP(buf)
		if err != nil {
			return
		}
		var p rtp.Packet
		if p.Unmarshal(buf[:n]) != nil {
			continue
		}
		s.mu.Lock()
		dtmfPT, c, sink, held := s.dtmfPT, s.codec, s.sink, s.held
		s.mu.Unlock()
		switch {
		case dtmfPT != 0 && p.PayloadType == dtmfPT:
			s.handleDTMF(&p)
		case p.PayloadType == c.PT && sink != nil && !held:
			pcm := c.Decode(p.Payload)
			for len(pcm) >= FrameSamples {
				sink.WriteFrame(pcm[:FrameSamples])
				pcm = pcm[FrameSamples:]
			}
		}
	}
}

const dtmfChars = "0123456789*#ABCD"

func (s *Session) handleDTMF(p *rtp.Packet) {
	if len(p.Payload) < 4 {
		return
	}
	ev := int(p.Payload[0])
	if ev >= len(dtmfChars) {
		return
	}
	s.mu.Lock()
	dup := p.Timestamp == s.lastDTMF
	s.lastDTMF = p.Timestamp
	cb := s.OnDTMF
	s.mu.Unlock()
	if !dup && cb != nil { // one event spans several packets sharing a timestamp
		cb(rune(dtmfChars[ev]))
	}
}

// SendDTMF sends one RFC 2833 digit (100 ms) in-band as telephone-event packets.
func (s *Session) SendDTMF(d rune) error {
	s.mu.Lock()
	pt := s.dtmfPT
	s.mu.Unlock()
	if pt == 0 {
		return errors.New("rtp: peer did not offer telephone-event")
	}
	ev := -1
	for i, c := range dtmfChars {
		if c == d {
			ev = i
		}
	}
	if ev < 0 {
		return errors.New("rtp: bad DTMF digit")
	}
	s.mu.Lock()
	ts := s.ts
	s.mu.Unlock()
	for i := 0; i < 5; i++ { // 5 x 20 ms
		dur := uint16((i + 1) * FrameSamples)
		end := byte(0)
		if i == 4 {
			end = 0x80
		}
		pl := []byte{byte(ev), end | 10, byte(dur >> 8), byte(dur)}
		s.mu.Lock()
		p := &rtp.Packet{Header: rtp.Header{Version: 2, PayloadType: pt, SequenceNumber: s.seq,
			Timestamp: ts, SSRC: s.ssrc, Marker: i == 0}, Payload: pl}
		s.seq++
		s.mu.Unlock()
		s.send(p)
		time.Sleep(frameDur)
	}
	return nil
}
