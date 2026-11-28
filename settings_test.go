package main

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRedact(t *testing.T) {
	in := `auth_pass=hunter2 Authorization: Digest username="301", response="abc123" password: "p@ss word"`
	out := Redact(in)
	for _, leak := range []string{"hunter2", "abc123", "p@ss"} {
		if strings.Contains(out, leak) {
			t.Fatalf("leaked %q in %q", leak, out)
		}
	}
}

func TestNormalizeClamps(t *testing.T) {
	d := t.TempDir()
	s := NewSettingsService(d, nil, nil)
	got, err := s.Save(Settings{RingVolume: 500, DndCode: 7, LogLevel: "x",
		Forwarding: Forwarding{Mode: "weird", Seconds: 1000}, Network: Network{RtpMin: 5, RtpMax: 3}})
	if err != nil {
		t.Fatal(err)
	}
	if got.RingVolume != 100 || got.DndCode != 486 || got.LogLevel != "info" ||
		got.Forwarding.Mode != "off" || got.Forwarding.Seconds != 60 || got.Network.RtpMin != 10000 {
		t.Fatalf("%+v", got)
	}
}

// An unknown zone must not break every date in the UI: fall back to the OS.
func TestTimeZoneValidation(t *testing.T) {
	d := t.TempDir()
	s := NewSettingsService(d, nil, nil)
	got, err := s.Save(Settings{TimeZone: "Asia/Tehran", Network: Network{RtpMin: 10000, RtpMax: 20000}})
	if err != nil {
		t.Fatal(err)
	}
	if got.TimeZone != "Asia/Tehran" {
		t.Fatalf("valid zone dropped: %q", got.TimeZone)
	}
	got, err = s.Save(Settings{TimeZone: "Mars/Olympus", Network: Network{RtpMin: 10000, RtpMax: 20000}})
	if err != nil {
		t.Fatal(err)
	}
	if got.TimeZone != "" {
		t.Fatalf("invalid zone kept: %q", got.TimeZone)
	}
}

func TestDSCPClamped(t *testing.T) {
	d := t.TempDir()
	s := NewSettingsService(d, nil, nil)
	got, err := s.Save(Settings{Network: Network{RtpMin: 10000, RtpMax: 20000, Dscp: 200}})
	if err != nil {
		t.Fatal(err)
	}
	if got.Network.Dscp != 63 {
		t.Fatalf("dscp = %d", got.Network.Dscp)
	}
}

func TestSyncSecretKeptAndHidden(t *testing.T) {
	d := t.TempDir()
	s := NewSettingsService(d, nil, nil)
	in := defaultSettings()
	in.SyncSources = []SyncSource{{ID: "a", URL: "https://x/c.csv", Auth: "bearer", Secret: "tok"}}
	ret, _ := s.Save(in)
	if ret.SyncSources[0].Secret == "tok" {
		t.Fatal("secret returned to UI")
	}
	in.SyncSources[0].Secret = "" // UI resubmits without the secret
	_, _ = s.Save(in)
	if s.current().SyncSources[0].Secret != "tok" {
		t.Fatal("stored secret lost")
	}
}

func TestCorruptSettingsFallBack(t *testing.T) {
	d := t.TempDir()
	_ = os.WriteFile(filepath.Join(d, "settings.json"), []byte("{not json"), 0o600)
	if NewSettingsService(d, nil, nil).current().RingVolume != 80 {
		t.Fatal("defaults expected")
	}
}

func TestExportDiagnosticsRedacts(t *testing.T) {
	d := t.TempDir()
	_ = os.MkdirAll(filepath.Join(d, "logs"), 0o700)
	_ = os.WriteFile(filepath.Join(d, "logs", "app.log"), []byte("auth_pass=topsecret\n"), 0o600)
	s := NewSettingsService(d, nil, nil)
	p, err := s.ExportDiagnostics()
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.OpenReader(p)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	found := false
	for _, f := range zr.File {
		rc, _ := f.Open()
		b, _ := io.ReadAll(rc)
		rc.Close()
		if strings.Contains(string(b), "topsecret") {
			t.Fatalf("%s leaks the secret", f.Name)
		}
		if f.Name == "app.log" && strings.Contains(string(b), "[REDACTED]") {
			found = true
		}
	}
	if !found {
		t.Fatal("app.log missing or not redacted")
	}
}

func TestGetHidesSyncSecrets(t *testing.T) {
	s := NewSettingsService(t.TempDir(), nil, nil)
	in := defaultSettings()
	in.SyncSources = []SyncSource{{ID: "a", URL: "https://x/c.csv", Auth: "basic", Secret: "u:p"}}
	_, _ = s.Save(in)
	if s.Get().SyncSources[0].Secret == "u:p" {
		t.Fatal("Get leaks the secret")
	}
	// UI echoes the mask back unchanged: stored secret must survive
	echo := s.Get()
	_, _ = s.Save(echo)
	if s.current().SyncSources[0].Secret != "u:p" {
		t.Fatal("mask overwrote the real secret")
	}
}
