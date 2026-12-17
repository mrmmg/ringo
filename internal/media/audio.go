package media

import (
	"encoding/binary"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/gen2brain/malgo"
)

// DeviceInfo is a selectable audio device.
type DeviceInfo struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	IsDefault bool   `json:"isDefault"`
	Input     bool   `json:"input"`
}

// Audio owns the miniaudio context and one capture + one playback device.
// Both run at 8 kHz mono 16-bit; miniaudio resamples to the hardware rate.
type Audio struct {
	mu   sync.Mutex
	ctx  *malgo.AllocatedContext
	cap  *malgo.Device
	play *malgo.Device
	mic  *Ring // captured samples waiting for RTP
	spk  *Ring // received samples waiting for playback
}

func NewAudio() (*Audio, error) {
	ctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
	if err != nil {
		return nil, fmt.Errorf("audio: init: %w", err)
	}
	return &Audio{ctx: ctx, mic: NewRing(FrameSamples * 10), spk: NewRing(FrameSamples * 10)}, nil
}

// Devices lists input and output devices.
func (a *Audio) Devices() ([]DeviceInfo, error) {
	var out []DeviceInfo
	for _, k := range []struct {
		t     malgo.DeviceType
		input bool
	}{{malgo.Capture, true}, {malgo.Playback, false}} {
		devs, err := a.ctx.Devices(k.t)
		if err != nil {
			return nil, err
		}
		for _, d := range devs {
			out = append(out, DeviceInfo{ID: d.ID.String(), Name: d.Name(), IsDefault: d.IsDefault != 0, Input: k.input})
		}
	}
	return out, nil
}

func (a *Audio) findID(t malgo.DeviceType, id string) (*malgo.DeviceID, error) {
	if id == "" {
		return nil, nil // default device
	}
	devs, err := a.ctx.Devices(t)
	if err != nil {
		return nil, err
	}
	for i := range devs {
		if devs[i].ID.String() == id {
			did := devs[i].ID
			return &did, nil
		}
	}
	return nil, errors.New("audio: device not found (unplugged?)")
}

func (a *Audio) cfg(t malgo.DeviceType, id *malgo.DeviceID) malgo.DeviceConfig {
	c := malgo.DefaultDeviceConfig(t)
	c.SampleRate = 8000
	c.PeriodSizeInMilliseconds = 20
	c.Periods = 3
	if t == malgo.Capture {
		c.Capture.Format, c.Capture.Channels = malgo.FormatS16, 1
		if id != nil {
			c.Capture.DeviceID = id.Pointer()
		}
	} else {
		c.Playback.Format, c.Playback.Channels = malgo.FormatS16, 1
		if id != nil {
			c.Playback.DeviceID = id.Pointer()
		}
	}
	return c
}

// Open starts capture and playback on the given devices ("" = default).
// A failure on either side is returned; the other is closed again.
func (a *Audio) Open(inputID, outputID string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.closeLocked()
	in, err := a.findID(malgo.Capture, inputID)
	if err != nil {
		return err
	}
	out, err := a.findID(malgo.Playback, outputID)
	if err != nil {
		return err
	}
	slog.Info("audio: opening devices", "input", inputID, "output", outputID)
	// A denied macOS microphone permission does not fail Start: the device
	// delivers only zeros. Warn once if no signal arrives for ~3 s.
	var silentSamples, seenSignal int
	capDev, err := malgo.InitDevice(a.ctx.Context, a.cfg(malgo.Capture, in), malgo.DeviceCallbacks{
		Data: func(_, in []byte, _ uint32) {
			s := make([]int16, len(in)/2)
			nonZero := false
			for i := range s {
				s[i] = int16(binary.LittleEndian.Uint16(in[i*2:]))
				if s[i] != 0 {
					nonZero = true
				}
			}
			if seenSignal == 0 {
				if nonZero {
					seenSignal = 1
					slog.Debug("audio: microphone delivers signal")
				} else if silentSamples += len(s); silentSamples == 8000*3 || (silentSamples > 8000*3 && silentSamples-len(s) < 8000*3) {
					slog.Warn("audio: microphone delivered only silence for 3 s; on macOS check System Settings > Privacy & Security > Microphone")
				}
			}
			a.mic.Write(s)
		}})
	if err != nil {
		slog.Error("audio: microphone init failed", "err", err)
		return fmt.Errorf("audio: microphone: %w", err)
	}
	playDev, err := malgo.InitDevice(a.ctx.Context, a.cfg(malgo.Playback, out), malgo.DeviceCallbacks{
		Data: func(out, _ []byte, frames uint32) {
			s := make([]int16, frames)
			a.spk.Read(s) // underrun leaves zeros (silence)
			for i, v := range s {
				binary.LittleEndian.PutUint16(out[i*2:], uint16(v))
			}
		}})
	if err != nil {
		slog.Error("audio: speaker init failed", "err", err)
		capDev.Uninit()
		return fmt.Errorf("audio: speaker: %w", err)
	}
	if err := capDev.Start(); err != nil {
		slog.Error("audio: microphone start failed", "err", err)
		capDev.Uninit()
		playDev.Uninit()
		return fmt.Errorf("audio: start microphone: %w", err)
	}
	if err := playDev.Start(); err != nil {
		slog.Error("audio: speaker start failed", "err", err)
		capDev.Uninit()
		playDev.Uninit()
		return fmt.Errorf("audio: start speaker: %w", err)
	}
	a.cap, a.play = capDev, playDev
	return nil
}

func (a *Audio) closeLocked() {
	if a.cap != nil {
		a.cap.Uninit()
		a.cap = nil
	}
	if a.play != nil {
		a.play.Uninit()
		a.play = nil
	}
}

// Release stops the devices (microphone indicator off) but keeps the context.
func (a *Audio) Release() {
	a.mu.Lock()
	a.closeLocked()
	a.mu.Unlock()
}

func (a *Audio) Close() {
	a.mu.Lock()
	a.closeLocked()
	a.mu.Unlock()
	_ = a.ctx.Uninit()
	a.ctx.Free()
}

// Source and Sink connect the devices to an RTP Session.
func (a *Audio) Source() PCMSource { return ringSource{a.mic} }
func (a *Audio) Sink() PCMSink     { return ringSink{a.spk} }

// Play loops or plays PCM (8 kHz mono) on outputID ("" = default) at volume 0..1.
// The returned stop func is safe to call more than once.
func (a *Audio) Play(pcm []int16, loop bool, outputID string, volume float64) (func(), error) {
	if len(pcm) == 0 {
		return func() {}, errors.New("audio: nothing to play")
	}
	a.mu.Lock()
	out, err := a.findID(malgo.Playback, outputID)
	a.mu.Unlock()
	if err != nil {
		return nil, err
	}
	pos := 0
	dev, err := malgo.InitDevice(a.ctx.Context, a.cfg(malgo.Playback, out), malgo.DeviceCallbacks{
		Data: func(o, _ []byte, frames uint32) {
			for i := uint32(0); i < frames; i++ {
				var v int16
				if pos < len(pcm) {
					v = int16(float64(pcm[pos]) * volume)
					pos++
					if loop && pos >= len(pcm) {
						pos = 0
					}
				}
				binary.LittleEndian.PutUint16(o[i*2:], uint16(v))
			}
		}})
	if err != nil {
		return nil, fmt.Errorf("audio: playback: %w", err)
	}
	if err := dev.Start(); err != nil {
		dev.Uninit()
		return nil, err
	}
	var once sync.Once
	return func() { once.Do(dev.Uninit) }, nil
}

// MicLevel records ~600 ms from inputID and returns the peak level 0..100.
func (a *Audio) MicLevel(inputID string) (int, error) {
	a.mu.Lock()
	in, err := a.findID(malgo.Capture, inputID)
	a.mu.Unlock()
	if err != nil {
		return 0, err
	}
	var mu sync.Mutex
	peak := 0
	dev, err := malgo.InitDevice(a.ctx.Context, a.cfg(malgo.Capture, in), malgo.DeviceCallbacks{
		Data: func(_, i []byte, _ uint32) {
			for k := 0; k+1 < len(i); k += 2 {
				v := int(int16(binary.LittleEndian.Uint16(i[k:])))
				if v < 0 {
					v = -v
				}
				mu.Lock()
				if v > peak {
					peak = v
				}
				mu.Unlock()
			}
		}})
	if err != nil {
		return 0, fmt.Errorf("audio: microphone: %w", err)
	}
	defer dev.Uninit()
	if err := dev.Start(); err != nil {
		return 0, err
	}
	time.Sleep(600 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	return peak * 100 / 32767, nil
}
