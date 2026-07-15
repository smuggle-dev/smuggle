//go:build darwin

package main

import (
	"fmt"
	"os/exec"
	"strings"
)

// showCode displays an informational dialog with a verification code
// (the new-device side of a link request) and returns once dismissed.
func showCode(title, message, code string) error {
	script := fmt.Sprintf(
		`tell application "System Events" to display dialog %s with title %s buttons {"OK"} default button "OK"`,
		quoteAS(message+"\n\n"+code), quoteAS(title),
	)
	if err := exec.Command("osascript", "-e", script).Run(); err != nil {
		return fmt.Errorf("dialog closed")
	}
	return nil
}

// confirmCode shows a verification code with Approve/Cancel and returns true
// only if the user explicitly clicked Approve.
func confirmCode(title, message, code string) (bool, error) {
	script := fmt.Sprintf(
		`tell application "System Events" to display dialog %s with title %s buttons {"Cancel", "Approve"} default button "Cancel" cancel button "Cancel"`,
		quoteAS(message+"\n\n"+code), quoteAS(title),
	)
	out, err := exec.Command("osascript", "-e", script).Output()
	if err != nil {
		return false, nil // user cancelled
	}
	return strings.Contains(string(out), "Approve"), nil
}

// quoteAS quotes a string for embedding in an AppleScript string literal.
func quoteAS(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
}
