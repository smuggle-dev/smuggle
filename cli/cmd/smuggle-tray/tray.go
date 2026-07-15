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
	"github.com/smuggle-dev/smuggle/internal/agent"
	"github.com/smuggle-dev/smuggle/internal/api"
	"github.com/smuggle-dev/smuggle/internal/deviceauth"
	"github.com/smuggle-dev/smuggle/internal/devicelink"
	"github.com/smuggle-dev/smuggle/internal/registry"
	"github.com/smuggle-dev/smuggle/internal/session"
)

const maxWorkspaces = 20

type wsSlot struct {
	item *systray.MenuItem
	dir  string
}

var (
	mAuth        *systray.MenuItem
	mLogin       *systray.MenuItem
	mUnlock      *systray.MenuItem
	mLinkDevice  *systray.MenuItem
	mLogout      *systray.MenuItem
	mUsage       *systray.MenuItem
	mApproveLink *systray.MenuItem
	mSyncAll     *systray.MenuItem
	mLoginItem *systray.MenuItem
	mQuit      *systray.MenuItem
	slots      [maxWorkspaces]wsSlot
	slotMu     sync.Mutex
)

func onReady() {
	systray.SetTitle("")
	systray.SetTooltip("smuggle — encrypted sync")
	systray.SetIcon(iconBytes("gray"))

	go agent.RunAll(agentCtx, agent.Options{
		Log: func(string, ...any) {},
	})

	// Non-clickable title header at the top of the menu.
	mTitle := systray.AddMenuItem("Smuggle", "")
	mTitle.Disable()
	systray.AddSeparator()

	mAuth = systray.AddMenuItem("Checking...", "")
	mAuth.Disable()

	// Auth actions — shown/hidden by update() based on login/unlock state.
	mLogin = systray.AddMenuItem("Log in…", "Authenticate this device in your browser")
	mUnlock = systray.AddMenuItem("Unlock…", "Unlock decryption with your recovery key")
	mLinkDevice = systray.AddMenuItem("Link another device…", "Get the account key from an already-unlocked device instead")
	mLogout = systray.AddMenuItem("Log out", "Remove this device's token")
	mLogin.Hide()
	mUnlock.Hide()
	mLinkDevice.Hide()
	mLogout.Hide()

	mUsage = systray.AddMenuItem("", "Open storage & billing")
	mUsage.Hide()

	mApproveLink = systray.AddMenuItem("", "Approve a pending device-link request")
	mApproveLink.Hide()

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

	mLoginItem = systray.AddMenuItem("Start at Login", "Launch smuggle automatically at login")
	if isLoginItem() {
		mLoginItem.Check()
	}

	systray.AddSeparator()

	mQuit = systray.AddMenuItem("Quit", "")

	go pollLoop()
	go usagePollLoop(agentCtx)
	go pendingLinkPollLoop(agentCtx)
	go func() {
		for {
			select {
			case <-mLogin.ClickedCh:
				go handleLogin()
			case <-mUnlock.ClickedCh:
				go handleUnlock()
			case <-mLinkDevice.ClickedCh:
				go handleLinkDevice()
			case <-mApproveLink.ClickedCh:
				go handleApproveLink()
			case <-mLogout.ClickedCh:
				go handleLogout()
			case <-mUsage.ClickedCh:
				_ = deviceauth.OpenURL(getRemote() + "/dashboard")
			case <-mSyncAll.ClickedCh:
				go syncAll()
			case <-mLoginItem.ClickedCh:
				toggleLoginItem()
			case <-mQuit.ClickedCh:
				systray.Quit()
			}
		}
	}()
}

func onExit() {
	agentCancel()
}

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
	nearQuota := s.Usage != nil && s.Usage.QuotaBytes > 0 &&
		float64(s.Usage.UsedBytes)/float64(s.Usage.QuotaBytes) >= quotaWarnRatio

	if s.Auth.LoggedIn {
		mLogin.Hide()
		mLogout.Show()
		if session.HasAccountKey(getRemote()) {
			if nearQuota {
				// Same amber used for "needs unlock" below — storage is the
				// only thing needing attention here, auth is otherwise fine.
				systray.SetIcon(iconBytes("warn"))
			} else {
				systray.SetIcon(iconBytes("ok"))
			}
			mAuth.SetTitle("Logged in")
			mUnlock.Hide()
			mLinkDevice.Hide()
		} else {
			// Authenticated but decryption still locked (needs recovery key,
			// or another already-unlocked device can hand it over instead).
			systray.SetIcon(iconBytes("warn"))
			mAuth.SetTitle("Logged in — unlock to decrypt")
			mUnlock.Show()
			mLinkDevice.Show()
		}
	} else {
		systray.SetIcon(iconBytes("error"))
		mAuth.SetTitle("Not logged in")
		mLogin.Show()
		mUnlock.Hide()
		mLinkDevice.Hide()
		mLogout.Hide()
	}

	updateUsage(s.Usage, nearQuota)
	updateApproveLink(s.PendingLink)
	updateSlots(s.Workspaces)
}

func updateApproveLink(link *devicelink.PendingLink) {
	if link == nil {
		mApproveLink.Hide()
		return
	}
	mApproveLink.SetTitle(fmt.Sprintf("Approve device link (%s)…", link.Fingerprint))
	mApproveLink.Show()
}

func updateUsage(usage *api.AccountStatus, nearQuota bool) {
	if usage == nil || usage.QuotaBytes <= 0 {
		mUsage.Hide()
		return
	}
	pct := int(float64(usage.UsedBytes) / float64(usage.QuotaBytes) * 100)
	title := fmt.Sprintf("Storage: %d%% used", pct)
	if nearQuota {
		title = fmt.Sprintf("⚠ %s — tap to upgrade", title)
	}
	mUsage.SetTitle(title)
	mUsage.Show()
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

func toggleLoginItem() {
	if isLoginItem() {
		if removeLoginItem() == nil {
			mLoginItem.Uncheck()
		}
	} else {
		if addLoginItem() == nil {
			mLoginItem.Check()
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
	if self, err := os.Executable(); err == nil {
		candidate := filepath.Join(filepath.Dir(self), "smuggle")
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}
	return exec.LookPath("smuggle")
}
