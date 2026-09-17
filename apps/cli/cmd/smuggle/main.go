// Command smuggle is the CLI and sync daemon for smuggle — a "Dropbox for devs":
// continuous, automatic, end-to-end-encrypted folder sync. Unlike git there are
// no repos or commits, and secret files like .env are synced (encrypted).
//
// Your account password is turned into keys ON THIS DEVICE and never sent to the
// server, so logging in on a new machine (just your password) also unlocks
// decryption — no recovery key to paste. The recovery key is a one-time backup.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// version is set at release time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	if err := rootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func rootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "smuggle",
		Short:         "Dropbox for devs — continuous, end-to-end-encrypted folder sync",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(
		loginCmd(), logoutCmd(), unlockCmd(), recoverCmd(), deviceCmd(),
		initCmd(), cloneCmd(), syncCmd(), daemonCmd(), statusCmd(),
		serviceCmd(),
		inviteCmd(), revokeCmd(), membersCmd(),
		setUsernameCmd(),
	)
	return root
}

func defaultRemote() string {
	if r := os.Getenv("SMUGGLE_REMOTE"); r != "" {
		return r
	}
	// The canonical host, not the apex — the apex 308-redirects here, and an
	// Authorization header doesn't survive a cross-host redirect (stripped by
	// both Go's net/http and Node's fetch), so anything skipping this default
	// to hit the apex directly would silently lose its bearer token.
	return "https://www.smuggle.dev"
}

// readLine reads a visible line from stdin, falling back to an env var.
func readLine(prompt, envVar string) (string, error) {
	if envVar != "" {
		if v := os.Getenv(envVar); v != "" {
			return strings.TrimSpace(v), nil
		}
	}
	fmt.Print(prompt)
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

// readPassword reads a password without echo, falling back to an env var for
// non-interactive use (tests/CI). With confirm, it prompts twice and compares.
func readPassword(prompt, envVar string, confirm bool) (string, error) {
	if envVar != "" {
		if v := os.Getenv(envVar); v != "" {
			return v, nil
		}
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return "", fmt.Errorf("no password: set %s or run in a terminal", envVar)
	}
	fmt.Print(prompt)
	p1, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return "", err
	}
	if len(p1) == 0 {
		return "", errors.New("password must not be empty")
	}
	if confirm {
		fmt.Print("Confirm password: ")
		p2, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
		if err != nil {
			return "", err
		}
		if string(p1) != string(p2) {
			return "", errors.New("passwords do not match")
		}
	}
	return string(p1), nil
}
