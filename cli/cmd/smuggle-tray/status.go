package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/smuggle-dev/smuggle/internal/index"
	"github.com/smuggle-dev/smuggle/internal/keystore"
	"github.com/smuggle-dev/smuggle/internal/registry"
	"github.com/smuggle-dev/smuggle/internal/service"
)

const defaultRemote = "https://smuggle.dev"

type AuthStatus struct {
	LoggedIn bool
}

type ServiceStatus struct {
	Installed bool
	Running   bool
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
	Auth       AuthStatus
	Service    ServiceStatus
	Workspaces []WorkspaceStatus
}

func collectStatus() AppStatus {
	return AppStatus{
		Auth:       collectAuthStatus(),
		Service:    collectServiceStatus(),
		Workspaces: collectWorkspaces(),
	}
}

func collectAuthStatus() AuthStatus {
	ks, err := keystore.Open()
	if err != nil {
		return AuthStatus{}
	}
	_, ok, _ := ks.Get(keystore.TokenKey(getRemote()))
	return AuthStatus{LoggedIn: ok}
}

func collectServiceStatus() ServiceStatus {
	summary, err := service.Status()
	if err != nil {
		return ServiceStatus{}
	}
	installed := summary != "not installed"
	return ServiceStatus{Installed: installed, Running: installed}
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
