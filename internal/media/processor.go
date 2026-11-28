package media

import "math"

// ProcessorConfig enables the microphone-side DSP stages.
type ProcessorConfig struct {
	Noise bool // rumble filter + noise gate
	AGC   bool // automatic gain control
}

// Processor cleans the microphone signal before it is encoded. Frames are 20 ms
// of PCM16 at 8 kHz. The order is fixed: high-pass, gate, then AGC — gaining up
// gated silence would only amplify the noise floor, and processing after the
// encoder is impossible.
type Processor struct {
	cfg ProcessorConfig

	hpIn, hpOut float64 // one-pole high-pass state

	gateGain float64
	open     bool
	hold     int

	agcGain float64
}

const (
	sampleRate = 8000.0
	hpCutoff   = 100.0 // Hz: rumble, handling noise and DC

	// Frame RMS as a fraction of full scale. Opening is deliberately well above
	// closing so the gate does not chatter on steady background noise.
	gateOpen  = 0.010 // ≈ -40 dBFS
	gateClose = 0.004 // ≈ -48 dBFS
	gateHold  = 12    // frames to stay open after the level drops (≈240 ms)

	agcTarget  = 0.12 // ≈ -18 dBFS
	agcMaxGain = 8.0  // +18 dB
)

func NewProcessor(cfg ProcessorConfig) *Processor {
	return &Processor{cfg: cfg, gateGain: 1, agcGain: 1}
}

// Process filters one frame in place. Safe on a nil or disabled processor.
func (p *Processor) Process(f []int16) {
	if p == nil || len(f) == 0 {
		return
	}
	speech := true
	if p.cfg.Noise {
		p.highPass(f)
		speech = p.gate(f)
	}
	if p.cfg.AGC {
		p.autoGain(f, speech)
	}
}

func (p *Processor) highPass(f []int16) {
	alpha := 1 / (1 + 2*math.Pi*hpCutoff/sampleRate)
	for i, v := range f {
		x := float64(v)
		p.hpOut = alpha * (p.hpOut + x - p.hpIn)
		p.hpIn = x
		f[i] = int16(p.hpOut)
	}
}

// gate returns true while the frame counts as speech.
func (p *Processor) gate(f []int16) bool {
	switch rms := rmsOf(f); {
	case rms >= gateOpen:
		p.open, p.hold = true, gateHold
	case p.open:
		if rms < gateClose {
			p.hold--
		} else {
			p.hold = gateHold
		}
		if p.hold <= 0 {
			p.open = false
		}
	}
	target := 0.0
	if p.open {
		target = 1.0
	}
	// Fast attack, slow release: a fast close cuts word tails and clicks.
	coef := 0.02
	if target < p.gateGain {
		coef = 0.004
	}
	for i := range f {
		p.gateGain += (target - p.gateGain) * coef
		f[i] = int16(float64(f[i]) * p.gateGain)
	}
	return p.open
}

func (p *Processor) autoGain(f []int16, speech bool) {
	peak := 0.0
	for _, v := range f {
		if a := math.Abs(float64(v)) / 32768; a > peak {
			peak = a
		}
	}
	if peak < 1e-4 {
		return // silence: keep the current gain rather than hunting for the floor
	}
	target := p.agcGain
	if speech {
		target = agcTarget / peak
		target = math.Min(math.Max(target, 0.5), agcMaxGain)
	}
	coef := 0.004 // slow rise, so background does not swell between phrases
	if target < p.agcGain {
		coef = 0.08 // fast fall, so a loud word never clips
	}
	for i, v := range f {
		p.agcGain += (target - p.agcGain) * coef
		out := float64(v) * p.agcGain
		f[i] = int16(math.Min(math.Max(out, -32768), 32767))
	}
}

func rmsOf(f []int16) float64 {
	if len(f) == 0 {
		return 0
	}
	var sum float64
	for _, v := range f {
		x := float64(v) / 32768
		sum += x * x
	}
	return math.Sqrt(sum / float64(len(f)))
}
