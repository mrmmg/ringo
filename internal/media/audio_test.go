package media

import "testing"

func TestRingDropsOldest(t *testing.T) {
	r := NewRing(4)
	r.Write([]int16{1, 2, 3})
	r.Write([]int16{4, 5, 6})
	dst := make([]int16, 4)
	if n := r.Read(dst); n != 4 || dst[0] != 3 || dst[3] != 6 {
		t.Fatalf("n=%d %v", n, dst)
	}
	if r.Len() != 0 {
		t.Fatal("not drained")
	}
}

func TestRingSourceNeedsFullFrame(t *testing.T) {
	r := NewRing(FrameSamples * 4)
	s := ringSource{r}
	r.Write(make([]int16, FrameSamples-1))
	if s.ReadFrame() != nil {
		t.Fatal("partial frame must not be returned")
	}
	r.Write([]int16{7})
	if f := s.ReadFrame(); len(f) != FrameSamples {
		t.Fatal("full frame expected")
	}
}

// Device I/O needs real hardware; skip cleanly on headless machines.
func TestEnumerateDevices(t *testing.T) {
	a, err := NewAudio()
	if err != nil {
		t.Skip("no audio backend:", err)
	}
	defer a.Close()
	devs, err := a.Devices()
	if err != nil {
		t.Skip("cannot enumerate:", err)
	}
	t.Logf("%d devices", len(devs))
}
