//go:build darwin

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func selfPath() string {
	p, _ := os.Executable()
	abs, _ := filepath.Abs(p)
	return abs
}

// loginTarget is the path the login item should reference. When running inside
// a Smuggle.app bundle (…/Smuggle.app/Contents/MacOS/smuggle-tray) it returns
// the .app, which macOS expects; otherwise it falls back to the raw binary.
func loginTarget() string {
	exe := selfPath()
	const marker = ".app/Contents/MacOS/"
	if i := strings.Index(exe, marker); i != -1 {
		return exe[:i+len(".app")]
	}
	return exe
}

// loginName is how the item appears in System Events: an app's name without the
// .app extension, or the bare binary's filename.
func loginName() string {
	return strings.TrimSuffix(filepath.Base(loginTarget()), ".app")
}

func isLoginItem() bool {
	out, err := exec.Command("osascript", "-e",
		`tell application "System Events" to get the name of every login item`).Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(out), loginName())
}

func addLoginItem() error {
	script := fmt.Sprintf(
		`tell application "System Events" to make login item at end with properties {path:"%s", hidden:false}`,
		loginTarget())
	return exec.Command("osascript", "-e", script).Run()
}

func removeLoginItem() error {
	script := fmt.Sprintf(
		`tell application "System Events" to delete login item "%s"`,
		loginName())
	return exec.Command("osascript", "-e", script).Run()
}
