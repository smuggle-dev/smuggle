package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/smuggle-dev/smuggle/internal/api"
	"github.com/smuggle-dev/smuggle/internal/devicelink"
	"github.com/smuggle-dev/smuggle/internal/index"
	"github.com/smuggle-dev/smuggle/internal/keystore"
	"github.com/smuggle-dev/smuggle/internal/registry"
)

// The canonical host, not the apex — see cmd/smuggle/main.go's defaultRemote.
const defaultRemote = "https://www.smuggle.dev"

type AuthStatus struct {
	LoggedIn bool
}

type WorkspaceStatus struct {
	Path       string
	Name       string
	FileCount  int
	LastSyncAt time.Time
}

func (ws WorkspaceStatus) SyncSummary() string {
	if ws.FileCount == 0 && ws.LastSyncAt.IsZero() {
		return "not synced"
	}
	return fmt.Sprintf("%d files, %s", ws.FileCount, formatLastSync(ws.LastSyncAt))
}

type AppStatus struct {
	Auth        AuthStatus
	Workspaces  []WorkspaceStatus
	Usage       *api.AccountStatus       // nil until the first successful poll
	PendingLink *devicelink.PendingLink // a device-link request awaiting our approval, if any
}

func collectStatus() AppStatus {
	return AppStatus{
		Auth:        collectAuthStatus(),
		Workspaces:  collectWorkspaces(),
		Usage:       currentUsage(),
		PendingLink: currentPendingLink(),
	}
}

// Usage is polled on its own slow ticker (usagePollLoop), separate from the
// 5s local-only pollLoop in tray.go: it's the only network call in this
// package's status collection, so it shouldn't run at that cadence or block
// the rest of the (offline-safe) status UI on the network.
// quotaWarnRatio must stay in sync with QUOTA_WARNING_RATIO in
// server/lib/plans.ts — there's no shared config between the Go CLI and the
// TS server, so it's duplicated here.
const quotaWarnRatio = 0.9

var (
	usageMu    sync.Mutex
	lastUsage  *api.AccountStatus
	usageEvery = 60 * time.Second
)

func currentUsage() *api.AccountStatus {
	usageMu.Lock()
	defer usageMu.Unlock()
	return lastUsage
}

func usagePollLoop(ctx context.Context) {
	refreshUsage(ctx)
	ticker := time.NewTicker(usageEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			refreshUsage(ctx)
		}
	}
}

// refreshUsage fetches the latest plan/usage and caches it. On any failure
// (offline, logged out, server error) it leaves the last known value in
// place rather than clearing it — a transient network blip shouldn't make
// the warning flicker on and off.
func refreshUsage(ctx context.Context) {
	ks, err := keystore.Open()
	if err != nil {
		return
	}
	token, ok, _ := ks.Get(keystore.TokenKey(getRemote()))
	if !ok {
		return
	}
	status, err := api.GetAccountStatus(ctx, getRemote(), token)
	if err != nil {
		return
	}
	usageMu.Lock()
	lastUsage = &status
	usageMu.Unlock()
}

// Pending device-link requests are polled on the same slow cadence as usage,
// and only when this device is itself unlocked — a locked device has no
// account key to approve with, so there's nothing useful to check for.
var (
	pendingLinkMu sync.Mutex
	lastPending   *devicelink.PendingLink
)

func currentPendingLink() *devicelink.PendingLink {
	pendingLinkMu.Lock()
	defer pendingLinkMu.Unlock()
	return lastPending
}

func pendingLinkPollLoop(ctx context.Context) {
	refreshPendingLink(ctx)
	ticker := time.NewTicker(usageEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			refreshPendingLink(ctx)
		}
	}
}

func refreshPendingLink(ctx context.Context) {
	ks, err := keystore.Open()
	if err != nil {
		return
	}
	token, ok, _ := ks.Get(keystore.TokenKey(getRemote()))
	if !ok {
		return
	}
	if _, unlocked, _ := ks.Get(keystore.AccountKeyKey(getRemote())); !unlocked {
		pendingLinkMu.Lock()
		lastPending = nil
		pendingLinkMu.Unlock()
		return
	}
	links, err := devicelink.ListPending(ctx, getRemote(), token)
	if err != nil {
		return // leave last known value in place — transient network blip
	}
	pendingLinkMu.Lock()
	if len(links) > 0 {
		lastPending = &links[0]
	} else {
		lastPending = nil
	}
	pendingLinkMu.Unlock()
}

func collectAuthStatus() AuthStatus {
	ks, err := keystore.Open()
	if err != nil {
		return AuthStatus{}
	}
	_, ok, _ := ks.Get(keystore.TokenKey(getRemote()))
	return AuthStatus{LoggedIn: ok}
}

func collectWorkspaces() []WorkspaceStatus {
	dirs, err := registry.List()
	if err != nil {
		return nil
	}
	result := make([]WorkspaceStatus, 0, len(dirs))
	for _, dir := range dirs {
		ws := WorkspaceStatus{
			Path: dir,
			Name: filepath.Base(dir),
		}
		if idx, err := index.Open(dir); err == nil {
			if base, err := idx.LoadBase(); err == nil && len(base.Entries) > 0 {
				ws.FileCount = len(base.Entries)
				var latest int64
				for _, e := range base.Entries {
					if e.ModTimeNs > latest {
						latest = e.ModTimeNs
					}
				}
				if latest > 0 {
					ws.LastSyncAt = time.Unix(0, latest)
				}
			}
		}
		result = append(result, ws)
	}
	return result
}

func getRemote() string {
	if r := os.Getenv("SMUGGLE_REMOTE"); r != "" {
		return r
	}
	return defaultRemote
}

func formatLastSync(t time.Time) string {
	if t.IsZero() {
		return "never"
	}
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	default:
		return t.Format("Jan 2")
	}
}
