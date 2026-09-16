package ipc

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/smuggle-dev/smuggle/internal/devicelink"
	"github.com/smuggle-dev/smuggle/internal/session"
)

// RegisterDeviceLinkMethods wires the device.link.* methods onto s.
func RegisterDeviceLinkMethods(s *Server) {
	logf := s.Log
	if logf == nil {
		logf = func(string, ...any) {}
	}
	s.Handle("device.link.start", func(ctx context.Context, params json.RawMessage) (any, error) {
		return handleDeviceLinkStart(ctx, params, logf)
	})
	s.Handle("device.link.pending", handleDeviceLinkPending)
	s.Handle("device.link.approve", handleDeviceLinkApprove)
}

type deviceLinkStartParams struct {
	Remote string `json:"remote"`
}

type deviceLinkStartResult struct {
	Remote      string `json:"remote"`
	LinkID      string `json:"linkId"`
	Fingerprint string `json:"fingerprint"`
}

// handleDeviceLinkStart registers the request and returns immediately with
// the verification fingerprint to display — it does not block waiting for
// approval, since that can take minutes and would stall this connection's
// other requests. Approval is picked up in the background; poll auth.status
// (its `unlocked` field) to see when it completes.
func handleDeviceLinkStart(ctx context.Context, params json.RawMessage, logf func(string, ...any)) (any, error) {
	p, err := decodeParams[deviceLinkStartParams](params)
	if err != nil {
		return nil, err
	}
	remote := remoteOrDefault(p.Remote)
	token, err := session.LoadToken(remote)
	if err != nil {
		return nil, err
	}
	req, err := devicelink.StartLink(ctx, remote, token)
	if err != nil {
		return nil, err
	}
	go func() {
		accountKey, err := devicelink.PollLink(ctx, remote, token, req)
		if err != nil {
			logf("device link %s: %v", req.ID, err)
			return
		}
		if err := session.CacheAccountKey(ctx, remote, token, accountKey); err != nil {
			logf("device link %s: caching account key: %v", req.ID, err)
		}
	}()
	return deviceLinkStartResult{Remote: remote, LinkID: req.ID, Fingerprint: req.Fingerprint}, nil
}

type deviceLinkPendingParams struct {
	Remote string `json:"remote"`
}

type pendingLinkInfo struct {
	ID          string `json:"id"`
	Fingerprint string `json:"fingerprint"`
}

func handleDeviceLinkPending(ctx context.Context, params json.RawMessage) (any, error) {
	p, err := decodeParams[deviceLinkPendingParams](params)
	if err != nil {
		return nil, err
	}
	remote := remoteOrDefault(p.Remote)
	token, err := session.LoadToken(remote)
	if err != nil {
		return nil, err
	}
	links, err := devicelink.ListPending(ctx, remote, token)
	if err != nil {
		return nil, err
	}
	out := make([]pendingLinkInfo, len(links))
	for i, l := range links {
		out[i] = pendingLinkInfo{ID: l.ID, Fingerprint: l.Fingerprint}
	}
	return out, nil
}

type deviceLinkApproveParams struct {
	Remote string `json:"remote"`
	LinkID string `json:"linkId"`
}

// handleDeviceLinkApprove hands the account key to the device that requested
// linkId, sealed to its ephemeral public key.
//
// Security-critical precondition, enforced by the caller (the UI), not by
// this code: the human operating this device must have already visually
// confirmed that the fingerprint shown here for linkId matches the one shown
// on the requesting device, via a device.link.pending call, before this
// method is ever invoked. Skipping that confirmation defeats the entire
// point of device linking — see internal/devicelink's package doc.
func handleDeviceLinkApprove(ctx context.Context, params json.RawMessage) (any, error) {
	p, err := decodeParams[deviceLinkApproveParams](params)
	if err != nil {
		return nil, err
	}
	remote := remoteOrDefault(p.Remote)
	token, err := session.LoadToken(remote)
	if err != nil {
		return nil, err
	}
	links, err := devicelink.ListPending(ctx, remote, token)
	if err != nil {
		return nil, err
	}
	var match *devicelink.PendingLink
	for i := range links {
		if links[i].ID == p.LinkID {
			match = &links[i]
			break
		}
	}
	if match == nil {
		return nil, fmt.Errorf("no pending link request %q (it may have expired)", p.LinkID)
	}
	accountKey, err := session.LoadAccountKey(remote)
	if err != nil {
		return nil, err
	}
	if err := devicelink.Approve(ctx, remote, token, *match, accountKey); err != nil {
		return nil, err
	}
	return map[string]bool{"ok": true}, nil
}
