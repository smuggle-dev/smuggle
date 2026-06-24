//go:build windows

package main

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/windows/registry"
)

// Start-at-login on Windows is a per-user value under the Run key; no admin
// rights needed and it launches at desktop logon.
const (
	runKeyPath   = `Software\Microsoft\Windows\CurrentVersion\Run`
	runValueName = "Smuggle"
)

func selfPath() string {
	p, _ := os.Executable()
	abs, _ := filepath.Abs(p)
	return abs
}

func isLoginItem() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue(runValueName)
	return err == nil
}

func addLoginItem() error {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	// Quote the path so spaces (e.g. under %USERPROFILE%) survive.
	return k.SetStringValue(runValueName, `"`+selfPath()+`"`)
}

func removeLoginItem() error {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	return k.DeleteValue(runValueName)
}
