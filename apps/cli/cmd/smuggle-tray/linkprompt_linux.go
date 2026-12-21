//go:build linux

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// showCode prints the verification code to the terminal — the Linux stand-in
// for the native dialogs macOS/Windows use (there is no tray dialog API).
func showCode(title, message, code string) error {
	fmt.Printf("\n%s\n\n%s\n\nCode: %s\n\nPress Enter to dismiss…\n", title, message, code)
	_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
	return nil
}

// confirmCode asks the user to approve or reject a device-link request on the
// terminal. Returns true only on an explicit yes.
func confirmCode(title, message, code string) (bool, error) {
	fmt.Printf("\n%s\n\n%s\n\nCode: %s\nApprove this device? [y/N] ", title, message, code)
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		return false, nil // no input / cancelled
	}
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "y", "yes":
		return true, nil
	default:
		return false, nil
	}
}
