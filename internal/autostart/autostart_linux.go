//go:build linux

package autostart

import (
	"os"
	"path/filepath"
)

func path() (string, error) {
	d, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "autostart", "softphone.desktop"), nil
}

// Set enables or disables start at login (XDG autostart .desktop file).
func Set(on bool) error {
	p, err := path()
	if err != nil {
		return err
	}
	if !on {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	bin, err := exe()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	body := "[Desktop Entry]\nType=Application\nName=Softphone\nExec=" + quote(bin) + " " + Arg + "\nX-GNOME-Autostart-enabled=true\nTerminal=false\n"
	return os.WriteFile(p, []byte(body), 0o644)
}

func Enabled() bool {
	p, err := path()
	if err != nil {
		return false
	}
	_, err = os.Stat(p)
	return err == nil
}
