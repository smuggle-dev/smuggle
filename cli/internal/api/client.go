// Package api is the HTTP client for the smuggle backend. It only ever moves
// ciphertext: the server stores encrypted blobs and encrypted manifests and
// never sees plaintext or keys. Encryption/decryption happens in the sync
// layer; this package is a thin transport.
package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// ErrVersionConflict is returned when a manifest push is rejected because the
// server's latest version no longer matches the parent the client pushed
// against (someone else synced first). The caller should re-sync and retry.
var ErrVersionConflict = fmt.Errorf("manifest version conflict")

// Client talks to one workspace on the backend.
type Client struct {
	BaseURL     string
	WorkspaceID string
	Token       string
	HTTP        *http.Client
}

// New returns a Client with a sensible default HTTP timeout.
func New(baseURL, workspaceID, token string) *Client {
	return &Client{
		BaseURL:     baseURL,
		WorkspaceID: workspaceID,
		Token:       token,
		HTTP:        &http.Client{Timeout: 30 * time.Second},
	}
}

// CreateWorkspace registers a new workspace owned by the authenticated user,
// storing the data key wrapped by the account key. Returns the assigned id.
func CreateWorkspace(ctx context.Context, baseURL, token, name, wrappedDataKeyB64 string) (workspaceID string, err error) {
	body, _ := json.Marshal(map[string]string{"name": name, "wrapped_data_key_b64": wrappedDataKeyB64})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/api/workspaces", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", httpErr("create workspace", resp)
	}
	var out struct {
		WorkspaceID string `json:"workspace_id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	return out.WorkspaceID, nil
}

// GetWrappedDataKey fetches the workspace's data key wrapped by the account key,
// for the client to unwrap with its (keychain-cached) account key.
// keyType is "account" for standard owner wrapping or "ecies" for member wrapping.
func (c *Client) GetWrappedDataKey(ctx context.Context) (wrappedDataKeyB64, keyType string, err error) {
	req := c.newReq(ctx, http.MethodGet, c.path(""), nil)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", httpErr("get workspace", resp)
	}
	var out struct {
		WrappedDataKeyB64 string `json:"wrapped_data_key_b64"`
		KeyType           string `json:"key_type"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", "", err
	}
	if out.KeyType == "" {
		out.KeyType = "account"
	}
	return out.WrappedDataKeyB64, out.KeyType, nil
}

// PutBlob uploads encrypted content addressed by id. It is idempotent: storing
// the same id twice is a no-op server-side (content-addressed dedup).
func (c *Client) PutBlob(ctx context.Context, id string, ciphertext []byte) error {
	req := c.newReq(ctx, http.MethodPut, c.path("/blobs/"+id), bytes.NewReader(ciphertext))
	req.Header.Set("Content-Type", "application/octet-stream")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return httpErr("put blob", resp)
	}
	return nil
}

// GetBlob downloads encrypted content by id.
func (c *Client) GetBlob(ctx context.Context, id string) ([]byte, error) {
	req := c.newReq(ctx, http.MethodGet, c.path("/blobs/"+id), nil)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, httpErr("get blob", resp)
	}
	return io.ReadAll(resp.Body)
}

// GetManifest returns the latest encrypted manifest and its version. exists is
// false when the workspace has no manifest yet (brand new).
func (c *Client) GetManifest(ctx context.Context) (ciphertext []byte, version int, exists bool, err error) {
	req := c.newReq(ctx, http.MethodGet, c.path("/manifest"), nil)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, 0, false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, 0, false, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, 0, false, httpErr("get manifest", resp)
	}
	var out struct {
		Version int    `json:"version"`
		DataB64 string `json:"data_b64"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, 0, false, err
	}
	data, err := base64.StdEncoding.DecodeString(out.DataB64)
	if err != nil {
		return nil, 0, false, err
	}
	return data, out.Version, true, nil
}

// PushManifest stores a new encrypted manifest snapshot. parentVersion is the
// version the client synced against; the server rejects the push with
// ErrVersionConflict if its latest no longer matches.
func (c *Client) PushManifest(ctx context.Context, parentVersion int, ciphertext []byte) (newVersion int, err error) {
	body, _ := json.Marshal(map[string]any{
		"parent_version": parentVersion,
		"data_b64":       base64.StdEncoding.EncodeToString(ciphertext),
	})
	req := c.newReq(ctx, http.MethodPost, c.path("/manifest"), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusConflict {
		return 0, ErrVersionConflict
	}
	if resp.StatusCode != http.StatusOK {
		return 0, httpErr("push manifest", resp)
	}
	var out struct {
		Version int `json:"version"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return 0, err
	}
	return out.Version, nil
}

// Member represents a workspace collaborator.
type Member struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
}

// AddMember invites a user to a workspace by storing their ECIES-wrapped data key.
func AddMember(ctx context.Context, baseURL, token, workspaceID, userID, wrappedDataKeyB64, role string) error {
	body, _ := json.Marshal(map[string]string{
		"user_id":              userID,
		"wrapped_data_key_b64": wrappedDataKeyB64,
		"role":                 role,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		fmt.Sprintf("%s/api/workspaces/%s/members", baseURL, workspaceID),
		bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return httpErr("add member", resp)
	}
	return nil
}

// RemoveMember revokes a user's workspace access.
func RemoveMember(ctx context.Context, baseURL, token, workspaceID, userID string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete,
		fmt.Sprintf("%s/api/workspaces/%s/members/%s", baseURL, workspaceID, userID),
		nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return httpErr("remove member", resp)
	}
	return nil
}

// ListMembers returns the members of a workspace (owner only).
func ListMembers(ctx context.Context, baseURL, token, workspaceID string) ([]Member, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		fmt.Sprintf("%s/api/workspaces/%s/members", baseURL, workspaceID),
		nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, httpErr("list members", resp)
	}
	var out struct {
		Members []Member `json:"members"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out.Members, nil
}

func (c *Client) path(suffix string) string {
	return fmt.Sprintf("%s/api/workspaces/%s%s", c.BaseURL, c.WorkspaceID, suffix)
}

func (c *Client) newReq(ctx context.Context, method, url string, body io.Reader) *http.Request {
	req, _ := http.NewRequestWithContext(ctx, method, url, body)
	req.Header.Set("Authorization", "Bearer "+c.Token)
	return req
}

func httpErr(op string, resp *http.Response) error {
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	return fmt.Errorf("%s: %s: %s", op, resp.Status, bytes.TrimSpace(b))
}
