//go:build windows

package main

import (
	"fmt"
	"os/exec"
	"strings"
)

// showCode displays an informational dialog with a verification code
// (the new-device side of a link request) and returns once dismissed.
func showCode(title, message, code string) error {
	ps := fmt.Sprintf(
		`Add-Type -AssemblyName System.Windows.Forms;`+
			`[System.Windows.Forms.MessageBox]::Show('%s', '%s') | Out-Null`,
		psEscape(message+"\n\n"+code), psEscape(title),
	)
	if err := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", ps).Run(); err != nil {
		return fmt.Errorf("dialog failed: %w", err)
	}
	return nil
}

// confirmCode shows a verification code with Yes/No and returns true only if
// the user explicitly clicked Yes.
func confirmCode(title, message, code string) (bool, error) {
	ps := fmt.Sprintf(
		`Add-Type -AssemblyName System.Windows.Forms;`+
			`$r = [System.Windows.Forms.MessageBox]::Show('%s', '%s', [System.Windows.Forms.MessageBoxButtons]::YesNo);`+
			`Write-Output $r`,
		psEscape(message+"\n\n"+code), psEscape(title),
	)
	out, err := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", ps).Output()
	if err != nil {
		return false, fmt.Errorf("dialog failed: %w", err)
	}
	return strings.Contains(string(out), "Yes"), nil
}

// psEscape escapes a string for embedding in a single-quoted PowerShell literal.
func psEscape(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}
