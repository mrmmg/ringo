package main

import (
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/example/softphone/internal/media"
)

type RingtoneInfo struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Builtin bool   `json:"builtin"`
}

// AudioService exposes devices, ringtones and the ringer to the UI.
type AudioService struct {
	audio *media.Audio // nil when no audio backend exists
	dir   string       // custom ringtones live here
	set   *SettingsService

	mu       sync.Mutex
	stopper  func()
	ringback func()
}

func NewAudioService(a *media.Audio, dir string, set *SettingsService) *AudioService {
	_ = os.MkdirAll(filepath.Join(dir, "ringtones"), 0o700)
	return &AudioService{audio: a, dir: filepath.Join(dir, "ringtones"), set: set}
}

var errNoAudio = errors.New("no audio backend available")

func (s *AudioService) Devices() ([]media.DeviceInfo, error) {
	if s.audio == nil {
		return []media.DeviceInfo{}, errNoAudio
	}
	d, err := s.audio.Devices()
	if d == nil {
		d = []media.DeviceInfo{}
	}
	return d, err
}

func (s *AudioService) MicLevel(inputID string) (int, error) {
	if s.audio == nil {
		return 0, errNoAudio
	}
	return s.audio.MicLevel(inputID)
}

func (s *AudioService) Ringtones() []RingtoneInfo {
	out := []RingtoneInfo{}
	for _, r := range media.BuiltinRingtones() {
		out = append(out, RingtoneInfo{ID: r.ID, Name: r.Name, Builtin: true})
	}
	if es, err := os.ReadDir(s.dir); err == nil {
		for _, e := range es {
			if n := e.Name(); strings.HasSuffix(n, ".wav") {
				out = append(out, RingtoneInfo{ID: "file:" + n, Name: strings.TrimSuffix(n, ".wav")})
			}
		}
	}
	return out
}

func (s *AudioService) load(id string) ([]int16, error) {
	if name, ok := strings.CutPrefix(id, "file:"); ok {
		if name != filepath.Base(name) { // block path traversal
			return nil, errors.New("invalid ringtone")
		}
		b, err := os.ReadFile(filepath.Join(s.dir, name))
		if err != nil {
			return nil, err
		}
		return media.DecodeWAV(b)
	}
	for _, r := range media.BuiltinRingtones() {
		if r.ID == id {
			return r.PCM, nil
		}
	}
	return media.BuiltinRingtones()[0].PCM, nil // unknown id: fall back to the default
}

// AddRingtone stores a user WAV (base64 file contents) after validating it.
func (s *AudioService) AddRingtone(fileName, dataBase64 string) (RingtoneInfo, error) {
	if len(dataBase64) > 14<<20 {
		return RingtoneInfo{}, errors.New("file is too large")
	}
	b, err := base64.StdEncoding.DecodeString(dataBase64)
	if err != nil {
		return RingtoneInfo{}, errors.New("unreadable file")
	}
	if _, err := media.DecodeWAV(b); err != nil {
		return RingtoneInfo{}, err
	}
	name := strings.TrimSuffix(filepath.Base(fileName), filepath.Ext(fileName))
	name = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`/\:*?"<>|.`, r) || r < 32 {
			return '_'
		}
		return r
	}, name)
	if strings.Trim(name, "_ ") == "" {
		name = "ringtone"
	}
	name += ".wav"
	if err := os.WriteFile(filepath.Join(s.dir, name), b, 0o600); err != nil {
		return RingtoneInfo{}, err
	}
	return RingtoneInfo{ID: "file:" + name, Name: strings.TrimSuffix(name, ".wav")}, nil
}

func (s *AudioService) RemoveRingtone(id string) error {
	name, ok := strings.CutPrefix(id, "file:")
	if !ok || name != filepath.Base(name) {
		return errors.New("only your own ringtones can be removed")
	}
	return os.Remove(filepath.Join(s.dir, name))
}

func (s *AudioService) stop() {
	s.mu.Lock()
	st := s.stopper
	s.stopper = nil
	s.mu.Unlock()
	if st != nil {
		st()
	}
}

// Preview plays a ringtone once (or a short test tone for "" id).
func (s *AudioService) Preview(id string) error { return s.play(id, false) }
func (s *AudioService) StopPreview()            { s.stop() }

func (s *AudioService) play(id string, loop bool) error {
	if s.audio == nil {
		return errNoAudio
	}
	pcm, err := s.load(id)
	if err != nil {
		return err
	}
	cur := s.set.current()
	out := cur.RingDevice
	if out == "" {
		out = cur.OutputDevice
	}
	s.stop()
	stop, err := s.audio.Play(pcm, loop, out, float64(cur.RingVolume)/100)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.stopper = stop
	s.mu.Unlock()
	return nil
}

// StartRinging loops the default ringtone; honours DND (silent) and volume 0.
func (s *AudioService) StartRinging() {
	cur := s.set.current()
	if cur.Dnd || cur.RingVolume == 0 {
		return
	}
	_ = s.play(cur.RingtoneID, true)
}

func (s *AudioService) StopRinging() { s.stop() }

// StartRingback loops the "remote is ringing" tone on the call output device.
func (s *AudioService) StartRingback() {
	if s.audio == nil {
		return
	}
	s.mu.Lock()
	running := s.ringback != nil
	s.mu.Unlock()
	if running {
		return
	}
	stop, err := s.audio.Play(media.RingbackTone(), true, s.set.current().OutputDevice, 0.5)
	if err != nil {
		return
	}
	s.mu.Lock()
	s.ringback = stop
	s.mu.Unlock()
}

func (s *AudioService) StopRingback() {
	s.mu.Lock()
	st := s.ringback
	s.ringback = nil
	s.mu.Unlock()
	if st != nil {
		st()
	}
}

// KeyTone plays a short local DTMF tone (setting "play keypad tones").
func (s *AudioService) KeyTone(digit string) error {
	r := []rune(digit)
	if s.audio == nil || len(r) != 1 {
		return nil
	}
	pcm := media.DTMFTone(r[0])
	if pcm == nil {
		return nil
	}
	cur := s.set.current()
	out := cur.OutputDevice
	stop, err := s.audio.Play(pcm, false, out, 0.5)
	if err != nil {
		return err
	}
	time.AfterFunc(300*time.Millisecond, stop)
	return nil
}
