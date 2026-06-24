// Package deviceauth runs the browser device-authorization login flow shared by
// the smuggle CLI (`login --browser`) and the tray ("Log in…"): request a code,
// send the user to the browser to approve, then poll until a token is issued.
package deviceauth

import (
	"context"
	"fmt"
	"time"

	"github.com/smuggle-dev/smuggle/internal/api"
)

// RunDeviceLogin performs the full flow and returns the access token. It calls
// progress with human-readable status updates (may be nil). If openBrowser is
// true it opens the verification URL automatically. Honors ctx cancellation.
func RunDeviceLogin(ctx context.Context, remote string, openBrowser bool, progress func(string)) (string, error) {
	report := func(m string) {
		if progress != nil {
			progress(m)
		}
	}

	resp, err := api.RequestDeviceCode(ctx, remote)
	if err != nil {
		return "", fmt.Errorf("starting login: %w", err)
	}

	report(fmt.Sprintf("Approve in browser — code %s", resp.UserCode))
	if openBrowser {
		_ = OpenURL(resp.VerificationURIComplete)
	}

	interval := resp.Interval
	if interval <= 0 {
		interval = 5
	}
	deadline := time.Now().Add(time.Duration(resp.ExpiresIn) * time.Second)
	ticker := time.NewTicker(time.Duration(interval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-ticker.C:
			if time.Now().After(deadline) {
				return "", fmt.Errorf("login code expired — try again")
			}
			token, status, err := api.PollDeviceToken(ctx, remote, resp.DeviceCode)
			if err != nil {
				return "", err
			}
			switch {
			case token != "":
				return token, nil
			case status == "authorization_pending":
				// keep waiting
			case status == "slow_down":
				interval += 5
				ticker.Reset(time.Duration(interval) * time.Second)
			case status == "access_denied":
				return "", fmt.Errorf("login was denied")
			case status == "expired":
				return "", fmt.Errorf("login code expired — try again")
			default:
				return "", fmt.Errorf("login failed (%s)", status)
			}
		}
	}
}
