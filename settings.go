package main

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"runtime/debug"
	"sync"
	"time"
)

const redactedMark = "********"

type Forwarding struct {
	Mode    string `json:"mode"` // off | always | busy | no_answer
	Target  string `json:"target"`
	Seconds int    `json:"seconds"`
}

type Network struct {
	SipPort   int    `json:"sipPort"` // 0 = automatic
	RtpMin    int    `json:"rtpMin"`
	RtpMax    int    `json:"rtpMax"`
	Stun      string `json:"stun"`
	Keepalive int    `json:"keepalive"`
	Dscp      int    `json:"dscp"`
}

type SyncSource struct {
	ID          string `json:"id"`
	URL         string `json:"url"`
	IntervalMin int    `json:"intervalMin"` // 0 = manual
	Auth        string `json:"auth"`        // none | bearer | basic
	Secret      string `json:"secret"`      // token or user:password
	LastSynced  string `json:"lastSynced"`
	LastStatus  string `json:"lastStatus"`
}

type Settings struct {
	InputDevice string `json:"inputDevice"`
	// TimeZone is an IANA zone (e.g. Asia/Tehran) used to render every date and
	// time; empty follows the OS.
	TimeZone         string       `json:"timeZone"`
	NoiseSuppression bool         `json:"noiseSuppression"`
	Agc              bool         `json:"agc"`
	OutputDevice     string       `json:"outputDevice"`
	RingDevice       string       `json:"ringDevice"`
	RingtoneID       string       `json:"ringtoneId"`
	RingVolume       int          `json:"ringVolume"`
	Dnd              bool         `json:"dnd"`
	DndCode          int          `json:"dndCode"`
	CloseToTray      bool         `json:"closeToTray"`
	MissedNotify     bool         `json:"missedNotify"`
	Autostart        bool         `json:"autostart"`
	StartMinimized   bool         `json:"startMinimized"`
	CallWaiting      bool         `json:"callWaiting"`
	AutoAnswer       int          `json:"autoAnswer"` // seconds, 0 = off
	ConfirmHangup    bool         `json:"confirmHangup"`
	LocalDtmf        bool         `json:"localDtmf"`
	Popup            bool         `json:"popup"`
	Forwarding       Forwarding   `json:"forwarding"`
	Network          Network      `json:"network"`
	CheckUpdates     bool         `json:"checkUpdates"`
	LogLevel         string       `json:"logLevel"`
	SyncSources      []SyncSource `json:"syncSources"`
}

func defaultSettings() Settings {
	return Settings{
		// Noise suppression is on by default: the gate is conservative and a
		// noisy uplink is the most common complaint. AGC stays off (it pumps).
		NoiseSuppression: true,
		RingtoneID:       "classic", RingVolume: 80, DndCode: 486,
		CloseToTray: true, MissedNotify: true, CallWaiting: true, LocalDtmf: true, Popup: true,
		Forwarding:   Forwarding{Mode: "off", Seconds: 20},
		Network:      Network{RtpMin: 10000, RtpMax: 20000, Keepalive: 25},
		CheckUpdates: true,
		LogLevel:     "info", SyncSources: []SyncSource{},
	}
}

// SettingsService persists settings and applies them to the engine.
type SettingsService struct {
	dir   string
	apply func(Settings) error
	level *slog.LevelVar
	mu    sync.Mutex
	cur   Settings
}

func NewSettingsService(dir string, level *slog.LevelVar, apply func(Settings) error) *SettingsService {
	s := &SettingsService{dir: dir, level: level, apply: apply, cur: defaultSettings()}
	if b, err := os.ReadFile(filepath.Join(dir, "settings.json")); err == nil {
		if json.Unmarshal(b, &s.cur) != nil {
			s.cur = defaultSettings() // corrupt file: fall back rather than crash
		}
	}
	s.normalize()
	s.applyLevel()
	return s
}

func (s *SettingsService) normalize() {
	c := &s.cur
	c.RingVolume = clamp(c.RingVolume, 0, 100)
	if c.DndCode != 603 {
		c.DndCode = 486
	}
	c.Forwarding.Seconds = clamp(c.Forwarding.Seconds, 5, 60)
	switch c.Forwarding.Mode {
	case "always", "busy", "no_answer":
	default:
		c.Forwarding.Mode = "off"
	}
	if c.Network.RtpMin < 1024 || c.Network.RtpMax <= c.Network.RtpMin || c.Network.RtpMax > 65535 {
		c.Network.RtpMin, c.Network.RtpMax = 10000, 20000
	}
	c.AutoAnswer = clamp(c.AutoAnswer, 0, 30)
	c.Network.SipPort = clamp(c.Network.SipPort, 0, 65535)
	c.Network.Keepalive = clamp(c.Network.Keepalive, 0, 300)
	c.Network.Dscp = clamp(c.Network.Dscp, 0, 63)
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		c.LogLevel = "info"
	}
	if c.SyncSources == nil {
		c.SyncSources = []SyncSource{}
	}
	if c.TimeZone != "" {
		if _, err := time.LoadLocation(c.TimeZone); err != nil {
			c.TimeZone = "" // unknown zone: fall back to the OS rather than break every date
		}
	}
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func (s *SettingsService) applyLevel() {
	if s.level == nil {
		return
	}
	m := map[string]slog.Level{"debug": slog.LevelDebug, "info": slog.LevelInfo, "warn": slog.LevelWarn, "error": slog.LevelError}
	s.level.Set(m[s.cur.LogLevel])
}

// current returns a copy for in-process readers (ringer etc.).
func (s *SettingsService) current() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cur
}

// Get never returns sync secrets to the UI.
func (s *SettingsService) Get() Settings { return redacted(s.current()) }

func (s *SettingsService) Save(in Settings) (Settings, error) {
	s.mu.Lock()
	// Sync secrets are not echoed to the UI; keep the stored one when the UI sends blank.
	old := map[string]string{}
	for _, x := range s.cur.SyncSources {
		old[x.ID] = x.Secret
	}
	for i := range in.SyncSources {
		if in.SyncSources[i].Secret == "" || in.SyncSources[i].Secret == redactedMark {
			in.SyncSources[i].Secret = old[in.SyncSources[i].ID]
		}
	}
	in.SyncSources = append([]SyncSource{}, in.SyncSources...) // do not alias the caller's slice
	s.cur = in
	s.normalize()
	s.applyLevel()
	err := s.writeLocked()
	cur := s.cur
	s.mu.Unlock()
	if err != nil {
		return cur, err
	}
	if s.apply != nil {
		if err := s.apply(cur); err != nil {
			return redacted(cur), err // saved, but the OS-level change failed: tell the user
		}
	}
	return redacted(cur), nil
}

func redacted(c Settings) Settings {
	out := c
	out.SyncSources = append([]SyncSource{}, c.SyncSources...)
	for i := range out.SyncSources {
		if out.SyncSources[i].Secret != "" {
			out.SyncSources[i].Secret = redactedMark
		}
	}
	return out
}

func (s *SettingsService) writeLocked() error {
	b, err := json.MarshalIndent(s.cur, "", "  ")
	if err != nil {
		return err
	}
	p := filepath.Join(s.dir, "settings.json")
	if err := os.WriteFile(p+".tmp", b, 0o600); err != nil {
		return err
	}
	return os.Rename(p+".tmp", p)
}

// Reset restores defaults (accounts and contacts are untouched).
func (s *SettingsService) Reset() (Settings, error) {
	return s.Save(defaultSettings())
}

type AboutInfo struct {
	Version   string   `json:"version"`
	Go        string   `json:"go"`
	OS        string   `json:"os"`
	Libraries []string `json:"libraries"`
	// Attribution is shown in the UI (and exported with diagnostics): the Flaticon
	// licence requires the credit to be visible wherever the icon ships.
	Attribution string `json:"attribution"`
}

func (s *SettingsService) About() AboutInfo {
	a := AboutInfo{
		Version:     Version,
		Go:          runtime.Version(),
		OS:          runtime.GOOS + "/" + runtime.GOARCH,
		Attribution: "Telephone icons created by lakonicon - Flaticon (https://www.flaticon.com/free-icons/telephone)",
	}
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, d := range bi.Deps {
			switch d.Path {
			case "github.com/emiago/sipgo", "github.com/pion/rtp", "github.com/gen2brain/malgo",
				"github.com/wailsapp/wails/v3", "github.com/zalando/go-keyring":
				a.Libraries = append(a.Libraries, d.Path+" "+d.Version)
			}
		}
	}
	a.Libraries = append(a.Libraries, "Vazirmatn font (SIL OFL 1.1)", "Vue, Pinia, Tailwind CSS (MIT)")
	return a
}

func (s *SettingsService) logsDir() string { return filepath.Join(s.dir, "logs") }

func (s *SettingsService) OpenLogs() error {
	_ = os.MkdirAll(s.logsDir(), 0o700)
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", s.logsDir())
	case "darwin":
		cmd = exec.Command("open", s.logsDir())
	default:
		cmd = exec.Command("xdg-open", s.logsDir())
	}
	return cmd.Start()
}

var secretRe = regexp.MustCompile(`(?i)(password|passwd|auth_pass|secret|token|authorization|response)(["']?\s*[:=]\s*)("[^"]*"|[^\s,;&]+)`)

// Redact removes credentials from log text (T-095).
func Redact(s string) string { return secretRe.ReplaceAllString(s, `${1}${2}[REDACTED]`) }

// ExportDiagnostics writes a zip with redacted logs, versions and settings; returns its path.
func (s *SettingsService) ExportDiagnostics() (string, error) {
	_ = os.MkdirAll(s.logsDir(), 0o700)
	out := filepath.Join(s.dir, fmt.Sprintf("diagnostics-%s.zip", time.Now().Format("20060102-150405")))
	f, err := os.OpenFile(out, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	add := func(name, content string) error {
		w, err := zw.Create(name)
		if err != nil {
			return err
		}
		_, err = io.WriteString(w, Redact(content))
		return err
	}
	about, _ := json.MarshalIndent(s.About(), "", "  ")
	if err := add("versions.json", string(about)); err != nil {
		return "", err
	}
	set, _ := json.MarshalIndent(redacted(s.current()), "", "  ")
	if err := add("settings.json", string(set)); err != nil {
		return "", err
	}
	if b, err := os.ReadFile(filepath.Join(s.logsDir(), "app.log")); err == nil {
		if len(b) > 5<<20 {
			b = b[len(b)-5<<20:]
		}
		if err := add("app.log", string(b)); err != nil {
			return "", err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	if err := zw.Close(); err != nil {
		return "", err
	}
	return out, nil
}

func (s *SettingsService) recordSync(id, status string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.cur.SyncSources {
		if s.cur.SyncSources[i].ID == id {
			s.cur.SyncSources[i].LastStatus = status
			s.cur.SyncSources[i].LastSynced = time.Now().Format(time.RFC3339)
		}
	}
	_ = s.writeLocked()
}
