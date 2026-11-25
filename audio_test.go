package main

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func tinyWAV() []byte {
	var b bytes.Buffer
	w := func(v any) { _ = binary.Write(&b, binary.LittleEndian, v) }
	b.WriteString("RIFF")
	w(uint32(36 + 16000))
	b.WriteString("WAVEfmt ")
	w(uint32(16))
	w(uint16(1))
	w(uint16(1))
	w(uint32(8000))
	w(uint32(16000))
	w(uint16(2))
	w(uint16(16))
	b.WriteString("data")
	w(uint32(16000))
	b.Write(make([]byte, 16000))
	return b.Bytes()
}

func TestRingtoneAddListRemove(t *testing.T) {
	d := t.TempDir()
	a := NewAudioService(nil, d, NewSettingsService(d, nil, nil))
	info, err := a.AddRingtone("../../evil.wav", base64.StdEncoding.EncodeToString(tinyWAV()))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(d, "ringtones", filepath.Base(info.ID[5:]))); err != nil {
		t.Fatalf("stored outside the ringtone folder? %v", err)
	}
	found := false
	for _, r := range a.Ringtones() {
		if r.ID == info.ID && !r.Builtin {
			found = true
		}
	}
	if !found {
		t.Fatal("custom ringtone not listed")
	}
	if err := a.RemoveRingtone("file:../x.wav"); err == nil {
		t.Fatal("path traversal accepted")
	}
	if err := a.RemoveRingtone("classic"); err == nil {
		t.Fatal("builtin removed")
	}
	if err := a.RemoveRingtone(info.ID); err != nil {
		t.Fatal(err)
	}
}

func TestRingtoneRejectsNonWAV(t *testing.T) {
	d := t.TempDir()
	a := NewAudioService(nil, d, NewSettingsService(d, nil, nil))
	if _, err := a.AddRingtone("x.wav", base64.StdEncoding.EncodeToString([]byte("not audio"))); err == nil {
		t.Fatal("garbage accepted")
	}
	if _, err := a.AddRingtone("x.wav", "%%%"); err == nil {
		t.Fatal("bad base64 accepted")
	}
}
