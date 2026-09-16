package service

import (
	"fmt"
	"os"
	"path/filepath"
)

func linuxUnitPath() (string, error) {
	h, err := home()
	if err != nil {
		return "", err
	}
	return filepath.Join(h, ".config", "systemd", "user", linuxUnit), nil
}

const unitTemplate = `[Unit]
Description=smuggle sync agent
After=network-online.target
Wants=network-online.target

[Service]
ExecStart=%s daemon --all
Restart=always
RestartSec=5

[Install]
WantedBy=default.target
`

func linuxInstall(bin string) error {
	unit, err := linuxUnitPath()
	if err != nil {
		return err
	}
	if err := writeFile(unit, fmt.Sprintf(unitTemplate, bin), 0o644); err != nil {
		return err
	}
	if out, err := run("systemctl", "--user", "daemon-reload"); err != nil {
		return fmt.Errorf("systemctl daemon-reload: %s: %w", out, err)
	}
	if out, err := run("systemctl", "--user", "enable", "--now", linuxUnit); err != nil {
		return fmt.Errorf("systemctl enable --now: %s: %w", out, err)
	}
	return nil
}

func linuxUninstall() error {
	unit, err := linuxUnitPath()
	if err != nil {
		return err
	}
	_, _ = run("systemctl", "--user", "disable", "--now", linuxUnit)
	if err := os.Remove(unit); err != nil && !os.IsNotExist(err) {
		return err
	}
	_, _ = run("systemctl", "--user", "daemon-reload")
	return nil
}

func linuxStatus() (string, error) {
	state, _ := run("systemctl", "--user", "is-active", linuxUnit)
	if state == "active" {
		return "installed and active (systemd --user: " + linuxUnit + ")\n  logs: journalctl --user -u " + linuxUnit, nil
	}
	if state == "" {
		return "not installed", nil
	}
	return "installed but " + state + " (systemd --user: " + linuxUnit + ")", nil
}

func linuxStatusJSON() (StatusInfo, error) {
	state, _ := run("systemctl", "--user", "is-active", linuxUnit)
	if state == "" {
		return StatusInfo{Installed: false}, nil
	}
	return StatusInfo{Installed: true, Active: state == "active", Label: linuxUnit}, nil
}
