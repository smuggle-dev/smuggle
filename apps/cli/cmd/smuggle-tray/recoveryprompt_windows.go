//go:build windows

package main

import (
	"fmt"
	"os/exec"
	"strings"
)

// promptRecoveryKey shows a Windows input dialog and returns the entered key.
// Note: the VB InputBox is not masked; the key is entered once, locally.
func promptRecoveryKey() (string, error) {
	ps := `Add-Type -AssemblyName Microsoft.VisualBasic;` +
		`[Microsoft.VisualBasic.Interaction]::InputBox('Enter your Smuggle recovery key:','Smuggle - Unlock','')`
	out, err := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", ps).Output()
	if err != nil {
		return "", fmt.Errorf("unlock prompt failed: %w", err)
	}
	key := strings.TrimRight(string(out), "\r\n")
	if key == "" {
		return "", fmt.Errorf("unlock cancelled")
	}
	return key, nil
}
