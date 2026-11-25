//go:build darwin

package autostart

import (
	"html"
	"os"
	"path/filepath"
)

func path() (string, error) {
	h, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(h, "Library", "LaunchAgents", "com.example.softphone.plist"), nil
}

// Set enables or disables start at login (LaunchAgent).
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
	body := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key><string>com.example.softphone</string>
<key>ProgramArguments</key><array><string>` + html.EscapeString(bin) + `</string><string>` + Arg + `</string></array>
<key>RunAtLoad</key><true/>
</dict></plist>
`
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
