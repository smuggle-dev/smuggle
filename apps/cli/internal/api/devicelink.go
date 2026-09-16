package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
)

// DeviceLinkCreateResp is the server's reply to starting a device-link request.
type DeviceLinkCreateResp struct {
	ID        string `json:"id"`
	ExpiresIn int    `json:"expires_in"`
}

// CreateDeviceLink starts a device-link request from a brand-new device,
// authenticated as the account it's already logged into (both sides of this
// flow are already proven to be the same user via their own Bearer tokens).
func CreateDeviceLink(ctx context.Context, baseURL, token, ephemeralPubB64 string) (DeviceLinkCreateResp, error) {
	body, _ := json.Marshal(map[string]string{"ephemeral_pub_b64": ephemeralPubB64})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/api/auth/device-link", bytes.NewReader(body))
	if err != nil {
		return DeviceLinkCreateResp{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := authHTTP.Do(req)
	if err != nil {
		return DeviceLinkCreateResp{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return DeviceLinkCreateResp{}, httpErr("create device link", resp)
	}
	var out DeviceLinkCreateResp
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return DeviceLinkCreateResp{}, err
	}
	return out, nil
}

// PollDeviceLink polls once for the sealed account key. On success it returns
// the sealed key (base64) and an empty status; otherwise a status
// ("pending", "expired", "not_found").
func PollDeviceLink(ctx context.Context, baseURL, token, id string) (sealedKeyB64, status string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/api/auth/device-link/"+id+"/poll", nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := authHTTP.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", httpErr("poll device link", resp)
	}
	var out struct {
		SealedKeyB64 string `json:"sealed_key_b64"`
		Status       string `json:"status"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", "", err
	}
	if out.SealedKeyB64 != "" {
		return out.SealedKeyB64, "", nil
	}
	return "", out.Status, nil
}

// PendingDeviceLink is a link request awaiting approval, as seen by the
// trusted device.
type PendingDeviceLink struct {
	ID              string `json:"id"`
	EphemeralPubB64 string `json:"ephemeral_pub_b64"`
	CreatedAt       int64  `json:"created_at"`
}

// ListPendingDeviceLinks returns this account's pending link requests.
func ListPendingDeviceLinks(ctx context.Context, baseURL, token string) ([]PendingDeviceLink, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/auth/device-link/pending", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := authHTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, httpErr("list device links", resp)
	}
	var out struct {
		Links []PendingDeviceLink `json:"links"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out.Links, nil
}

// ApproveDeviceLink uploads the account key sealed to the requester's
// ephemeral public key.
func ApproveDeviceLink(ctx context.Context, baseURL, token, id, sealedKeyB64 string) error {
	body, _ := json.Marshal(map[string]string{"sealed_key_b64": sealedKeyB64})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/api/auth/device-link/"+id+"/approve", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := authHTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return httpErr("approve device link", resp)
	}
	return nil
}
