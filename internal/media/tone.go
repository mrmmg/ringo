package media

import (
	"encoding/binary"
	"errors"
	"math"
)

const toneRate = 8000

// Ringtone is a synthesized, loopable ringtone (original, no licensing issues).
type Ringtone struct {
	ID   string
	Name string
	PCM  []int16
}

type burst struct {
	freqs []float64
	ms    int
}

func synth(pattern []burst, silenceMs int) []int16 {
	var out []int16
	for _, b := range pattern {
		n := toneRate * b.ms / 1000
		for i := 0; i < n; i++ {
			var v float64
			for _, f := range b.freqs {
				v += math.Sin(2 * math.Pi * f * float64(i) / toneRate)
			}
			v /= float64(len(b.freqs))
			// 10 ms fade in/out avoids clicks
			fade := math.Min(1, math.Min(float64(i), float64(n-i))/(toneRate/100))
			out = append(out, int16(v*fade*0.6*32767))
		}
	}
	return append(out, make([]int16, toneRate*silenceMs/1000)...)
}

// RingbackTone is what the caller hears while the far end rings (425 Hz, 1 s on / 3 s off).
func RingbackTone() []int16 { return synth([]burst{{[]float64{425}, 1000}}, 3000) }

// BuiltinRingtones returns the bundled set (all under 30 s, loopable).
func BuiltinRingtones() []Ringtone {
	return []Ringtone{
		{"classic", "Classic", synth([]burst{{[]float64{440, 480}, 1000}}, 3000)},
		{"digital", "Digital", synth([]burst{{[]float64{880}, 120}, {[]float64{880}, 120}, {[]float64{880}, 120}}, 1500)},
		{"soft", "Soft", synth([]burst{{[]float64{523}, 200}, {[]float64{659}, 200}, {[]float64{784}, 300}}, 1800)},
		{"pulse", "Pulse", synth([]burst{{[]float64{600, 750}, 150}, {[]float64{600, 750}, 150}}, 1700)},
		{"chime", "Chime", synth([]burst{{[]float64{988}, 250}, {[]float64{784}, 250}, {[]float64{659}, 500}}, 1500)},
	}
}

var ErrBadWAV = errors.New("unsupported WAV (need 16-bit PCM)")

// MaxRingtoneSeconds bounds custom ringtone length.
const MaxRingtoneSeconds = 30

// DecodeWAV reads 16-bit PCM WAV (mono or stereo, any rate) and returns 8 kHz mono.
func DecodeWAV(b []byte) ([]int16, error) {
	if len(b) < 44 || string(b[0:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return nil, ErrBadWAV
	}
	var ch, rate, bits int
	var data []byte
	for p := 12; p+8 <= len(b); {
		id, sz := string(b[p:p+4]), int(binary.LittleEndian.Uint32(b[p+4:]))
		body := p + 8
		if sz < 0 || body+sz > len(b) {
			sz = len(b) - body
		}
		switch id {
		case "fmt ":
			if sz < 16 || binary.LittleEndian.Uint16(b[body:]) != 1 {
				return nil, ErrBadWAV
			}
			ch = int(binary.LittleEndian.Uint16(b[body+2:]))
			rate = int(binary.LittleEndian.Uint32(b[body+4:]))
			bits = int(binary.LittleEndian.Uint16(b[body+14:]))
		case "data":
			data = b[body : body+sz]
		}
		p = body + sz + sz%2
	}
	if bits != 16 || ch < 1 || ch > 2 || rate < 4000 || rate > 192000 || data == nil {
		return nil, ErrBadWAV
	}
	frames := len(data) / (2 * ch)
	if frames/rate > MaxRingtoneSeconds {
		return nil, errors.New("ringtone longer than 30 seconds")
	}
	outN := frames * toneRate / rate
	out := make([]int16, outN)
	for i := range out {
		src := i * rate / toneRate
		var sum int
		for c := 0; c < ch; c++ {
			sum += int(int16(binary.LittleEndian.Uint16(data[(src*ch+c)*2:])))
		}
		out[i] = int16(sum / ch)
	}
	return out, nil
}

var dtmfRows = [4]float64{697, 770, 852, 941}
var dtmfCols = [4]float64{1209, 1336, 1477, 1633}

// DTMFTone returns a 120 ms local key tone for 0-9 * # A-D (nil for anything else).
func DTMFTone(d rune) []int16 {
	const keys = "123A456B789C*0#D"
	for i, k := range keys {
		if k == d {
			return synth([]burst{{[]float64{dtmfRows[i/4], dtmfCols[i%4]}, 120}}, 0)
		}
	}
	return nil
}
