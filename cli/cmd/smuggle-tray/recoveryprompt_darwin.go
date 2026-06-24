//go:build darwin

package main

import (
	"fmt"
	"os/exec"
	"strings"
)

// promptRecoveryKey shows a native masked dialog and returns the entered key.
// Returns an error if the user cancels.
func promptRecoveryKey() (string, error) {
	out, err := exec.Command("osascript",
		"-e", `tell application "System Events" to set r to display dialog "Enter your Smuggle recovery key:" default answer "" with title "Smuggle — Unlock" with hidden answer`,
		"-e", `text returned of r`,
	).Output()
	if err != nil {
		return "", fmt.Errorf("unlock cancelled")
	}
	return strings.TrimSpace(string(out)), nil
}
