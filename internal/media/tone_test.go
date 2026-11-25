package media

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func wav(rate, ch, secs int) []byte {
	n := rate * ch * secs
	var b bytes.Buffer
	w := func(v any) { _ = binary.Write(&b, binary.LittleEndian, v) }
	b.WriteString("RIFF")
	w(uint32(36 + n*2))
	b.WriteString("WAVEfmt ")
	w(uint32(16))
	w(uint16(1))
	w(uint16(ch))
	w(uint32(rate))
	w(uint32(rate * ch * 2))
	w(uint16(ch * 2))
	w(uint16(16))
	b.WriteString("data")
	w(uint32(n * 2))
	for i := 0; i < n; i++ {
		w(int16(1000))
	}
	return b.Bytes()
}

func TestBuiltinRingtonesBounded(t *testing.T) {
	r := BuiltinRingtones()
	if len(r) < 5 {
		t.Fatalf("want >=5 ringtones, got %d", len(r))
	}
	for _, x := range r {
		if len(x.PCM) == 0 || len(x.PCM) > toneRate*MaxRingtoneSeconds {
			t.Errorf("%s: bad length %d", x.ID, len(x.PCM))
		}
	}
}

func TestDecodeWAVResamples(t *testing.T) {
	pcm, err := DecodeWAV(wav(44100, 2, 1))
	if err != nil || len(pcm) != toneRate {
		t.Fatalf("len=%d err=%v", len(pcm), err)
	}
}

func TestDecodeWAVRejects(t *testing.T) {
	if _, err := DecodeWAV([]byte("not a wav")); err == nil {
		t.Fatal("garbage accepted")
	}
	if _, err := DecodeWAV(wav(8000, 1, MaxRingtoneSeconds+2)); err == nil {
		t.Fatal("over-long accepted")
	}
}

func TestDTMFTone(t *testing.T) {
	if len(DTMFTone('5')) != toneRate*120/1000 {
		t.Fatal("wrong length")
	}
	if DTMFTone('x') != nil {
		t.Fatal("unknown key must give nil")
	}
}
