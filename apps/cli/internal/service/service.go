// Package service installs the smuggle background agent as a per-user OS service
// that starts at login and restarts on crash. It runs `smuggle daemon --all`.
//
//   - macOS:   launchd LaunchAgent  (~/Library/LaunchAgents)
//   - Linux:   systemd user unit    (~/.config/systemd/user)
//   - Windows: Task Scheduler logon task (schtasks, hidden, restart-on-failure)
//
// All three run as the logged-in user (so they can reach the user's files and
// credentials), unlike a system-level daemon/Windows Service.
package service

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	macLabel  = "dev.smuggle.agent"
	linuxUnit = "smuggle-agent.service"
	winTask   = "smuggle-agent"
)

// selfPath is the absolute path of the running smuggle binary, used in the unit.
func selfPath() (string, error) {
	p, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Abs(p)
}

// Install writes and starts the per-user service for the current OS.
func Install() error {
	bin, err := selfPath()
	if err != nil {
		return err
	}
	switch runtime.GOOS {
	case "darwin":
		return macInstall(bin)
	case "linux":
		return linuxInstall(bin)
	case "windows":
		return winInstall(bin)
	default:
		return fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}
}

// Uninstall stops and removes the service.
func Uninstall() error {
	switch runtime.GOOS {
	case "darwin":
		return macUninstall()
	case "linux":
		return linuxUninstall()
	case "windows":
		return winUninstall()
	default:
		return fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}
}

// Status returns a human-readable status line.
func Status() (string, error) {
	switch runtime.GOOS {
	case "darwin":
		return macStatus()
	case "linux":
		return linuxStatus()
	case "windows":
		return winStatus()
	default:
		return "", fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}
}

// StatusInfo is a machine-readable view of the background agent's status,
// for callers that need to act on it (e.g. the desktop app deciding whether
// to run Install) rather than just print it.
type StatusInfo struct {
	Installed bool   `json:"installed"`
	Active    bool   `json:"active"` // registered AND currently running/will-restart
	Label     string `json:"label,omitempty"`
}

// StatusJSON is StatusInfo's data source. It shells out fresh each call —
// same cost as Status(), just structured instead of a formatted string.
func StatusJSON() (StatusInfo, error) {
	switch runtime.GOOS {
	case "darwin":
		return macStatusJSON()
	case "linux":
		return linuxStatusJSON()
	case "windows":
		return winStatusJSON()
	default:
		return StatusInfo{}, fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}
}

func run(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func writeFile(path, content string, perm os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), perm)
}

func home() (string, error) { return os.UserHomeDir() }
