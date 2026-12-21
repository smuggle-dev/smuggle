//go:build linux

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// The "start at login" feature uses the XDG autostart spec: a .desktop file
// in ~/.config/autostart that the desktop session launches on login.

func loginTarget() string {
	p, _ := os.Executable()
	abs, _ := filepath.Abs(p)
	return abs
}

func autostartPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "autostart", "smuggle-tray.desktop"), nil
}

func isLoginItem() bool {
	p, err := autostartPath()
	if err != nil {
		return false
	}
	_, err = os.Stat(p)
	return err == nil
}

func addLoginItem() error {
	p, err := autostartPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	content := fmt.Sprintf(
		"[Desktop Entry]\nType=Application\nName=Smuggle\nExec=%s\nX-GNOME-Autostart-enabled=true\n",
		loginTarget(),
	)
	return os.WriteFile(p, []byte(content), 0o644)
}

func removeLoginItem() error {
	p, err := autostartPath()
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
