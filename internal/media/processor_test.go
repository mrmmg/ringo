package media

import (
	"math"
	"math/rand"
	"testing"
)

// tone fills a frame with a sine of the given peak amplitude (fraction of full scale).
func sineFrame(amp, hz float64, phase *float64) []int16 {
	f := make([]int16, FrameSamples)
	for i := range f {
		*phase += 2 * math.Pi * hz / sampleRate
		f[i] = int16(amp * 32767 * math.Sin(*phase))
	}
	return f
}

func TestProcessorGateSilencesSteadyNoise(t *testing.T) {
	p := NewProcessor(ProcessorConfig{Noise: true})
	r := rand.New(rand.NewSource(1))
	var last []int16
	for i := 0; i < 60; i++ { // 1.2 s of hiss, well below the open threshold
		f := make([]int16, FrameSamples)
		for j := range f {
			f[j] = int16((r.Float64()*2 - 1) * 0.002 * 32767)
		}
		p.Process(f)
		last = f
	}
	if rms := rmsOf(last); rms > 1e-4 {
		t.Fatalf("gate left noise audible: rms %.5f", rms)
	}
}

func TestProcessorGateKeepsSpeech(t *testing.T) {
	p := NewProcessor(ProcessorConfig{Noise: true})
	var phase float64
	f := sineFrame(0.3, 300, &phase)
	p.Process(f)
	if rms := rmsOf(f); rms < 0.1 {
		t.Fatalf("gate attenuated speech: rms %.3f", rms)
	}
}

func TestProcessorAGCLiftsQuietSpeechToTarget(t *testing.T) {
	p := NewProcessor(ProcessorConfig{AGC: true})
	var phase float64
	var f []int16
	for i := 0; i < 60; i++ { // let the gain settle (release is slow)
		f = sineFrame(0.02, 300, &phase)
		p.Process(f)
	}
	got := rmsOf(f)
	want := agcTarget / math.Sqrt2 // a sine's RMS is peak/√2
	if math.Abs(got-want) > want*0.35 {
		t.Fatalf("AGC rms %.4f, want ≈ %.4f", got, want)
	}
}

func TestProcessorAGCDoesNotClip(t *testing.T) {
	p := NewProcessor(ProcessorConfig{AGC: true})
	var phase float64
	f := sineFrame(0.9, 200, &phase)
	p.Process(f)
	for i, v := range f {
		if v == math.MaxInt16 || v == math.MinInt16 {
			t.Fatalf("sample %d clipped to %d", i, v)
		}
	}
}

func TestProcessorHighPassRemovesDC(t *testing.T) {
	p := NewProcessor(ProcessorConfig{Noise: true})
	f := make([]int16, FrameSamples)
	for i := range f {
		f[i] = 20000 // pure DC
	}
	p.Process(f)
	if rms := rmsOf(f[FrameSamples/2:]); rms > 0.01 {
		t.Fatalf("DC survived the high-pass: rms %.4f", rms)
	}
}

func TestProcessorDisabledIsIdentity(t *testing.T) {
	p := NewProcessor(ProcessorConfig{})
	var phase float64
	f := sineFrame(0.2, 300, &phase)
	want := append([]int16{}, f...)
	p.Process(f)
	for i := range f {
		if f[i] != want[i] {
			t.Fatalf("disabled processor changed sample %d", i)
		}
	}
	var nilProc *Processor
	nilProc.Process(f) // must not panic
}
