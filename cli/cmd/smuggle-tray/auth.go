package main

import (
	"encoding/base64"
	"fmt"

	"github.com/smuggle-dev/smuggle/internal/deviceauth"
	"github.com/smuggle-dev/smuggle/internal/devicelink"
	"github.com/smuggle-dev/smuggle/internal/keystore"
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

// handleLinkDevice runs on a locked device: requests the account key from an
// already-unlocked device instead of prompting for the recovery key.
func handleLinkDevice() {
	remote := getRemote()
	token, err := session.LoadToken(remote)
	if err != nil {
		return
	}
	mLinkDevice.SetTitle("Starting device link…")
	req, err := devicelink.StartLink(agentCtx, remote, token)
	if err != nil {
		mLinkDevice.SetTitle("Device link failed to start")
		return
	}
	_ = showCode("Smuggle — Link Device",
		"On an already-unlocked device, choose \"Approve device link…\" and confirm this EXACT code matches before approving:",
		req.Fingerprint)
	mLinkDevice.SetTitle("Waiting for approval…")
	accountKey, err := devicelink.PollLink(agentCtx, remote, token, req)
	if err != nil {
		mLinkDevice.SetTitle("Device link failed or expired")
		return
	}
	if err := session.CacheAccountKey(agentCtx, remote, token, accountKey); err != nil {
		mAuth.SetTitle("Device link error — could not save key")
		return
	}
	update()
}

// handleApproveLink runs on an already-unlocked device: shows the pending
// request's fingerprint and, only after explicit human confirmation that it
// matches what the new device is showing, seals the account key to it.
func handleApproveLink() {
	remote := getRemote()
	token, err := session.LoadToken(remote)
	if err != nil {
		return
	}
	accountKey, err := loadAccountKeyRaw(remote)
	if err != nil {
		return
	}
	links, err := devicelink.ListPending(agentCtx, remote, token)
	if err != nil || len(links) == 0 {
		return
	}
	link := links[0]
	ok, err := confirmCode("Smuggle — Approve Device Link",
		"Does this EXACTLY match the code shown by \"Link another device…\" on the new device? Only approve if you have verified this yourself.",
		link.Fingerprint)
	if err != nil || !ok {
		return
	}
	if err := devicelink.Approve(agentCtx, remote, token, link, accountKey); err != nil {
		mApproveLink.SetTitle("Approve failed")
		return
	}
	update()
}

// loadAccountKeyRaw reads the cached, unwrapped account key directly from the
// keystore (session only exposes a HasAccountKey boolean check).
func loadAccountKeyRaw(remote string) ([]byte, error) {
	ks, err := keystore.Open()
	if err != nil {
		return nil, err
	}
	akB64, ok, err := ks.Get(keystore.AccountKeyKey(remote))
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("locked on this device")
	}
	return base64.StdEncoding.DecodeString(akB64)
}
