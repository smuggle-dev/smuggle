//go:build darwin || linux

package ipc

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"
)

// SocketPath returns the Unix domain socket path the daemon listens on:
// the same per-user config directory registry.Path() uses.
func SocketPath() (string, error) {
	cfg, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(cfg, "smuggle")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return filepath.Join(dir, "agent.sock"), nil
}

// Listen binds the daemon's control socket. If a socket file already exists,
// it first checks whether another daemon is actually listening on it (to
// avoid two daemon processes silently splitting workspace ownership) before
// treating it as stale and removing it.
func Listen() (net.Listener, error) {
	path, err := SocketPath()
	if err != nil {
		return nil, err
	}

	if _, err := os.Stat(path); err == nil {
		if conn, dialErr := net.DialTimeout("unix", path, 500*time.Millisecond); dialErr == nil {
			conn.Close()
			return nil, fmt.Errorf("agent already running (socket in use: %s)", path)
		}
		// Nothing answered: a stale socket left behind by a crashed process.
		if err := os.Remove(path); err != nil {
			return nil, fmt.Errorf("removing stale socket %s: %w", path, err)
		}
	}

	ln, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	// net.Listen creates the socket file with permissions subject to umask;
	// enforce owner-only access explicitly since this is the local trust
	// boundary between the daemon and any client (e.g. the desktop app).
	if err := os.Chmod(path, 0o600); err != nil {
		ln.Close()
		return nil, err
	}
	return ln, nil
}
