//go:build windows

package ipc

import (
	"fmt"
	"net"
)

// SocketPath is not yet implemented on Windows — the daemon control channel
// there will use a named pipe, not a filesystem path. V1 is macOS-first; this
// stub keeps the CLI cross-compiling for Windows without silently pretending
// the socket exists.
func SocketPath() (string, error) {
	return "", fmt.Errorf("ipc: Windows named-pipe support not implemented yet")
}

// Listen always fails on Windows for now. Callers should treat this as
// non-fatal: the sync daemon runs fine without a control socket, just not
// controllable by a local UI yet.
func Listen() (net.Listener, error) {
	return nil, fmt.Errorf("ipc: Windows named-pipe support not implemented yet")
}
