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

func isLoginItem() bool {
	out, err := exec.Command("osascript", "-e",
		`tell application "System Events" to get the name of every login item`).Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(out), filepath.Base(selfPath()))
}

func addLoginItem() error {
	script := fmt.Sprintf(
		`tell application "System Events" to make login item at end with properties {path:"%s", hidden:false}`,
		selfPath())
	return exec.Command("osascript", "-e", script).Run()
}

func removeLoginItem() error {
	script := fmt.Sprintf(
		`tell application "System Events" to delete login item "%s"`,
		filepath.Base(selfPath()))
	return exec.Command("osascript", "-e", script).Run()
}
