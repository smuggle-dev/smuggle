//go:build linux

package main

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"
)

// promptRecoveryKey reads the recovery key from the terminal with hidden
// input. macOS and Windows have native dialogs for this; Linux has no tray
// dialog API, so the user is prompted on the controlling terminal (the tray
// is normally started from a shell or session startup there).
func promptRecoveryKey() (string, error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return "", fmt.Errorf("no terminal available to prompt on")
	}
	fmt.Print("Enter your Smuggle recovery key: ")
	key, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return "", fmt.Errorf("read recovery key: %w", err)
	}
	return strings.TrimSpace(string(key)), nil
}
