//go:build windows

package autostart

import "golang.org/x/sys/windows/registry"

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

// Set enables or disables start at login (HKCU Run key).
func Set(on bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if !on {
		if err := k.DeleteValue("Softphone"); err != nil && err != registry.ErrNotExist {
			return err
		}
		return nil
	}
	bin, err := exe()
	if err != nil {
		return err
	}
	return k.SetStringValue("Softphone", quote(bin)+" "+Arg)
}

func Enabled() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue("Softphone")
	return err == nil
}
