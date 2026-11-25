// Package media holds codecs, SDP and the RTP session used by calls.
package media

// G.711 mu-law and A-law, 8 kHz mono, 16-bit linear PCM on the Go side.

const (
	PTPCMU = 0
	PTPCMA = 8
)

func EncodePCMU(s int16) byte {
	const bias, clip = 0x84, 32635
	v := int(s)
	sign := 0
	if v < 0 {
		v, sign = -v, 0x80
	}
	if v > clip {
		v = clip
	}
	v += bias
	exp := 7
	for mask := 0x4000; v&mask == 0 && exp > 0; mask >>= 1 {
		exp--
	}
	return ^byte(sign | exp<<4 | (v>>(exp+3))&0x0f)
}

func DecodePCMU(b byte) int16 {
	b = ^b
	t := (int(b&0x0f)<<3 + 0x84) << (b & 0x70 >> 4)
	if b&0x80 != 0 {
		return int16(0x84 - t)
	}
	return int16(t - 0x84)
}

func EncodePCMA(s int16) byte {
	v := int(s)
	mask := 0xD5
	if v < 0 {
		mask, v = 0x55, -v-1
	}
	if v > 32767 {
		v = 32767
	}
	var seg int
	switch {
	case v < 256:
		seg = 0
	default:
		seg = 1
		for t := v >> 8; t > 1; t >>= 1 {
			seg++
		}
		if seg > 7 {
			seg = 7
		}
	}
	var out int
	if seg == 0 {
		out = v >> 4
	} else {
		out = seg<<4 | (v>>(seg+3))&0x0f
	}
	return byte(out ^ mask)
}

func DecodePCMA(b byte) int16 {
	b ^= 0x55
	t := int(b&0x0f) << 4
	seg := int(b&0x70) >> 4
	switch seg {
	case 0:
		t += 8
	case 1:
		t += 0x108
	default:
		t = (t + 0x108) << (seg - 1)
	}
	if b&0x80 != 0 {
		return int16(t)
	}
	return int16(-t)
}

// Codec encodes/decodes a block of PCM for one payload type.
type Codec struct {
	PT     uint8
	Name   string
	Encode func(pcm []int16) []byte
	Decode func(b []byte) []int16
}

func mk(pt uint8, name string, enc func(int16) byte, dec func(byte) int16) Codec {
	return Codec{PT: pt, Name: name,
		Encode: func(p []int16) []byte {
			o := make([]byte, len(p))
			for i, s := range p {
				o[i] = enc(s)
			}
			return o
		},
		Decode: func(b []byte) []int16 {
			o := make([]int16, len(b))
			for i, x := range b {
				o[i] = dec(x)
			}
			return o
		}}
}

var (
	PCMU = mk(PTPCMU, "PCMU", EncodePCMU, DecodePCMU)
	PCMA = mk(PTPCMA, "PCMA", EncodePCMA, DecodePCMA)
)

// ByPT returns the supported codec for a payload type.
func ByPT(pt uint8) (Codec, bool) {
	switch pt {
	case PTPCMU:
		return PCMU, true
	case PTPCMA:
		return PCMA, true
	}
	return Codec{}, false
}
