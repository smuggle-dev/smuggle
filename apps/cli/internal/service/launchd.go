package service

import (
	"fmt"
	"os"
	"path/filepath"
)

func macPlistPath() (string, error) {
	h, err := home()
	if err != nil {
		return "", err
	}
	return filepath.Join(h, "Library", "LaunchAgents", macLabel+".plist"), nil
}

func macLogPath() (string, error) {
	h, err := home()
	if err != nil {
		return "", err
	}
	return filepath.Join(h, "Library", "Logs", "smuggle", "agent.log"), nil
}

const plistTemplate = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key>
  <string>%s</string>
  <key>ProgramArguments</key>
  <array>
    <string>%s</string>
    <string>daemon</string>
    <string>--all</string>
  </array>
  <key>RunAtLoad</key>
  <true/>
  <key>KeepAlive</key>
  <true/>
  <key>ProcessType</key>
  <string>Background</string>
  <key>StandardOutPath</key>
  <string>%s</string>
  <key>StandardErrorPath</key>
  <string>%s</string>
</dict>
</plist>
`

func macInstall(bin string) error {
	plist, err := macPlistPath()
	if err != nil {
		return err
	}
	log, err := macLogPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(log), 0o755); err != nil {
		return err
	}
	content := fmt.Sprintf(plistTemplate, macLabel, bin, log, log)
	if err := writeFile(plist, content, 0o644); err != nil {
		return err
	}
	_, _ = run("launchctl", "unload", plist) // ignore: may not be loaded yet
	if out, err := run("launchctl", "load", "-w", plist); err != nil {
		return fmt.Errorf("launchctl load: %s: %w", out, err)
	}
	return nil
}

func macUninstall() error {
	plist, err := macPlistPath()
	if err != nil {
		return err
	}
	_, _ = run("launchctl", "unload", plist)
	if err := os.Remove(plist); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func macStatus() (string, error) {
	log, _ := macLogPath()
	if _, err := run("launchctl", "list", macLabel); err != nil {
		return "not installed", nil
	}
	return fmt.Sprintf("installed and loaded (launchd: %s)\n  logs: %s", macLabel, log), nil
}

func macStatusJSON() (StatusInfo, error) {
	if _, err := run("launchctl", "list", macLabel); err != nil {
		return StatusInfo{Installed: false}, nil
	}
	// launchctl doesn't cheaply distinguish "loaded" from "currently
	// running" here, but the agent is installed with KeepAlive, so loaded
	// means launchd will have it running momentarily if it isn't already.
	return StatusInfo{Installed: true, Active: true, Label: macLabel}, nil
}
