//go:build linux

package autostart

import (
	"os"
	"strings"
	"testing"
)

func TestLinuxAutostartRoundTrip(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if Enabled() {
		t.Fatal("enabled before Set")
	}
	// The test binary lives in a temp dir, not go-build, so exe() accepts it.
	if p, _ := os.Executable(); strings.Contains(p, "go-build") {
		t.Skip("running via go run")
	}
	if err := Set(true); err != nil {
		t.Fatal(err)
	}
	if !Enabled() {
		t.Fatal("not enabled after Set(true)")
	}
	p, _ := path()
	b, _ := os.ReadFile(p)
	if !strings.Contains(string(b), Arg) || !strings.Contains(string(b), "Exec=") {
		t.Fatalf("bad desktop file:\n%s", b)
	}
	if err := Set(false); err != nil || Enabled() {
		t.Fatalf("not disabled: %v", err)
	}
	if err := Set(false); err != nil {
		t.Fatalf("disabling twice must not fail: %v", err)
	}
}
