package main

import (
	"github.com/smuggle-dev/smuggle/internal/deviceauth"
	"github.com/smuggle-dev/smuggle/internal/session"
)

// handleLogin runs the browser device-flow, updating the auth title as it goes.
func handleLogin() {
	remote := getRemote()
	mAuth.SetTitle("Starting login…")
	token, err := deviceauth.RunDeviceLogin(agentCtx, remote, true, func(m string) { mAuth.SetTitle(m) })
	if err != nil {
		mAuth.SetTitle("Login failed — click Log in… to retry")
		return
	}
	if err := session.SaveToken(remote, token); err != nil {
		mAuth.SetTitle("Login error — could not save token")
		return
	}
	update()
}

// handleUnlock prompts for the recovery key (locally) and caches the account key.
func handleUnlock() {
	key, err := promptRecoveryKey()
	if err != nil || key == "" {
		return // cancelled
	}
	mUnlock.SetTitle("Unlocking…")
	if err := session.UnlockWithKey(agentCtx, getRemote(), key); err != nil {
		mUnlock.SetTitle("Unlock…")
		mAuth.SetTitle("Unlock failed — wrong recovery key?")
		return
	}
	mUnlock.SetTitle("Unlock…")
	update()
}

// handleLogout removes this device's token (and account key) for the remote.
func handleLogout() {
	_ = session.ClearSession(getRemote())
	update()
}
