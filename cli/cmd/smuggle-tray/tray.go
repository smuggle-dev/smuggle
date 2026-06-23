package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/getlantern/systray"
	"github.com/smuggle-dev/smuggle/internal/registry"
)

const maxWorkspaces = 20

type wsSlot struct {
	item *systray.MenuItem
	dir  string
}

var (
	mAuth    *systray.MenuItem
	mService *systray.MenuItem
	mSyncAll *systray.MenuItem
	mQuit    *systray.MenuItem
	slots    [maxWorkspaces]wsSlot
	slotMu   sync.Mutex
)

func onReady() {
	systray.SetTitle("")
	systray.SetTooltip("smuggle — encrypted sync")
	systray.SetIcon(iconBytes("gray"))

	mAuth = systray.AddMenuItem("Checking...", "")
	mAuth.Disable()

	systray.AddSeparator()

	mService = systray.AddMenuItem("Service: checking...", "")
	mService.Disable()

	systray.AddSeparator()

	for i := range slots {
		slots[i].item = systray.AddMenuItem("", "")
		slots[i].item.Hide()
		go func(i int) {
			for range slots[i].item.ClickedCh {
				slotMu.Lock()
				dir := slots[i].dir
				slotMu.Unlock()
				if dir != "" {
					openFolder(dir)
				}
			}
		}(i)
	}

	systray.AddSeparator()

	mSyncAll = systray.AddMenuItem("Sync All", "Trigger a sync on all workspaces")

	systray.AddSeparator()

	mQuit = systray.AddMenuItem("Quit", "")

	go pollLoop()
	go func() {
		for {
			select {
			case <-mSyncAll.ClickedCh:
				go syncAll()
			case <-mQuit.ClickedCh:
				systray.Quit()
			}
		}
	}()
}

func onExit() {}

func pollLoop() {
	update()
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		update()
	}
}

func update() {
	s := collectStatus()

	switch {
	case !s.Auth.LoggedIn:
		systray.SetIcon(iconBytes("error"))
	case !s.Service.Running:
		systray.SetIcon(iconBytes("warn"))
	default:
		systray.SetIcon(iconBytes("ok"))
	}

	if s.Auth.LoggedIn {
		mAuth.SetTitle("Logged in")
	} else {
		mAuth.SetTitle("Not logged in — run: smuggle login")
	}

	switch {
	case s.Service.Running:
		mService.SetTitle("Service: running")
	case s.Service.Installed:
		mService.SetTitle("Service: stopped")
	default:
		mService.SetTitle("Service: not installed — run: smuggle service install")
	}

	updateSlots(s.Workspaces)
}

func updateSlots(workspaces []WorkspaceStatus) {
	slotMu.Lock()
	defer slotMu.Unlock()
	for i := range slots {
		if i < len(workspaces) {
			ws := workspaces[i]
			slots[i].dir = ws.Path
			slots[i].item.SetTitle(fmt.Sprintf("%s — %s", ws.Name, ws.SyncSummary()))
			slots[i].item.SetTooltip(ws.Path)
			slots[i].item.Show()
		} else {
			slots[i].dir = ""
			slots[i].item.Hide()
		}
	}
}

func openFolder(dir string) {
	switch runtime.GOOS {
	case "darwin":
		exec.Command("open", dir).Start()
	case "linux":
		exec.Command("xdg-open", dir).Start()
	case "windows":
		exec.Command("explorer", dir).Start()
	}
}

func syncAll() {
	bin, err := smuggleBin()
	if err != nil {
		return
	}
	dirs, err := registry.List()
	if err != nil {
		return
	}
	for _, dir := range dirs {
		go exec.Command(bin, "sync", "-C", dir).Run()
	}
}

func smuggleBin() (string, error) {
	self, err := os.Executable()
	if err == nil {
		candidate := filepath.Join(filepath.Dir(self), "smuggle")
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}
	return exec.LookPath("smuggle")
}
