//go:build darwin || linux

package ipc

import (
	"net"
	"os"
	"path/filepath"
	"testing"
)

// isolateConfigDir points os.UserConfigDir() at a scratch directory for the
// duration of a test, so these tests never touch the real
// ~/Library/Application Support/smuggle (or ~/.config on Linux). It uses
// /tmp directly rather than t.TempDir() or $TMPDIR (on macOS, a deep
// per-process path under /var/folders/...), since the resulting socket path
// must fit in sockaddr_un.sun_path (~104 bytes on macOS).
func isolateConfigDir(t *testing.T) {
	t.Helper()
	home, err := os.MkdirTemp("/tmp", "ipc")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(home) })
	t.Setenv("HOME", home)                                       // darwin: UserConfigDir = $HOME/Library/Application Support
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config")) // linux
}

func TestListenAndSocketPath(t *testing.T) {
	isolateConfigDir(t)
	path, err := SocketPath()
	if err != nil {
		t.Fatalf("SocketPath: %v", err)
	}
	ln, err := Listen()
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	defer ln.Close()

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("socket file not created: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("expected socket permissions 0600, got %o", perm)
	}
}

func TestListenRefusesWhenAlreadyRunning(t *testing.T) {
	isolateConfigDir(t)
	ln, err := Listen()
	if err != nil {
		t.Fatalf("first Listen: %v", err)
	}
	defer ln.Close()

	if _, err := Listen(); err == nil {
		t.Fatal("expected second Listen to fail while the first is still bound")
	}
}

func TestListenCleansUpStaleSocket(t *testing.T) {
	isolateConfigDir(t)
	ln, err := Listen()
	if err != nil {
		t.Fatalf("first Listen: %v", err)
	}
	path, _ := SocketPath()

	// Simulate a crash: a real crash never runs Close(), so the socket file
	// is left behind with nothing listening on it. A graceful Close() would
	// unlink it itself, so disable that to get an accurate repro.
	if ul, ok := ln.(*net.UnixListener); ok {
		ul.SetUnlinkOnClose(false)
	}
	ln.Close()
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected the stale socket file to still exist: %v", err)
	}

	ln2, err := Listen()
	if err != nil {
		t.Fatalf("Listen should recover from a stale socket file: %v", err)
	}
	defer ln2.Close()
}
