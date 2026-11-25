package media

import "sync"

// Ring is a bounded FIFO of PCM samples shared between an audio callback
// thread and the RTP goroutines. When full, the oldest samples are dropped
// so latency can never grow without bound.
type Ring struct {
	mu  sync.Mutex
	buf []int16
	max int
}

func NewRing(maxSamples int) *Ring { return &Ring{max: maxSamples} }

func (r *Ring) Write(p []int16) {
	r.mu.Lock()
	r.buf = append(r.buf, p...)
	if over := len(r.buf) - r.max; over > 0 {
		r.buf = append(r.buf[:0], r.buf[over:]...)
	}
	r.mu.Unlock()
}

// Read fills dst; returns how many samples were available (rest untouched).
func (r *Ring) Read(dst []int16) int {
	r.mu.Lock()
	n := copy(dst, r.buf)
	r.buf = append(r.buf[:0], r.buf[n:]...)
	r.mu.Unlock()
	return n
}

func (r *Ring) Len() int { r.mu.Lock(); defer r.mu.Unlock(); return len(r.buf) }

// Source/Sink adapters used by the RTP session.
type ringSource struct{ r *Ring }

func (s ringSource) ReadFrame() []int16 {
	f := make([]int16, FrameSamples)
	if s.r.Len() < FrameSamples {
		return nil
	}
	s.r.Read(f)
	return f
}

type ringSink struct{ r *Ring }

func (s ringSink) WriteFrame(f []int16) { s.r.Write(f) }
