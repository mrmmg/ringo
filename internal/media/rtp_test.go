package media

import (
	"net"
	"sync"
	"testing"
	"time"
)

type tone struct{}

func (tone) ReadFrame() []int16 {
	f := make([]int16, FrameSamples)
	for i := range f {
		f[i] = int16(8000 * (i%20 - 10) / 10)
	}
	return f
}

type collect struct {
	mu sync.Mutex
	n  int
}

func (c *collect) WriteFrame([]int16) { c.mu.Lock(); c.n++; c.mu.Unlock() }
func (c *collect) count() int         { c.mu.Lock(); defer c.mu.Unlock(); return c.n }

func pair(t *testing.T) (*Session, *Session) {
	a, err := Listen(20000, 30000)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Listen(20000, 30000)
	if err != nil {
		t.Fatal(err)
	}
	return a, b
}

func TestRTPLoopbackAudioAndDTMF(t *testing.T) {
	a, b := pair(t)
	defer a.Close()
	defer b.Close()
	sinkB := &collect{}
	got := make(chan rune, 4)
	b.OnDTMF = func(d rune) { got <- d }
	addrA := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: a.LocalPort()}
	addrB := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: b.LocalPort()}
	a.Start(addrB, PCMU, 101, tone{}, nil)
	b.Start(addrA, PCMU, 101, nil, sinkB)

	time.Sleep(400 * time.Millisecond)
	if n := sinkB.count(); n < 10 {
		t.Fatalf("received only %d frames in 400ms", n)
	}
	if err := a.SendDTMF('5'); err != nil {
		t.Fatal(err)
	}
	select {
	case d := <-got:
		if d != '5' {
			t.Fatalf("digit %c", d)
		}
	case <-time.After(time.Second):
		t.Fatal("no DTMF")
	}
	select {
	case d := <-got:
		t.Fatalf("duplicate digit %c", d)
	case <-time.After(150 * time.Millisecond):
	}
}

func TestRTPHoldStopsAudio(t *testing.T) {
	a, b := pair(t)
	defer a.Close()
	defer b.Close()
	sink := &collect{}
	a.Start(&net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: b.LocalPort()}, PCMA, 0, tone{}, nil)
	b.Start(&net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: a.LocalPort()}, PCMA, 0, nil, sink)
	a.SetHeld(true)
	time.Sleep(100 * time.Millisecond)
	before := sink.count()
	time.Sleep(200 * time.Millisecond)
	if sink.count() != before {
		t.Fatal("audio flowed while held")
	}
}
