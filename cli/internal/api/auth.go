package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

var authHTTP = &http.Client{Timeout: 30 * time.Second}

// Prelogin fetches the recovery salt the client needs to derive recovery keys
// before authenticating (used by `smuggle recover`).
func Prelogin(ctx context.Context, baseURL, email string) (recoverySaltB64 string, err error) {
	var out struct {
		RecoverySaltB64 string `json:"recovery_salt_b64"`
	}
	if err := postJSON(ctx, baseURL+"/api/auth/prelogin", map[string]string{"email": email}, &out); err != nil {
		return "", err
	}
	return out.RecoverySaltB64, nil
}

// RegisterReq carries a normal password plus the recovery verifier and the
// account key wrapped by the recovery key.
type RegisterReq struct {
	Email                string `json:"email"`
	Username             string `json:"username"`
	Password             string `json:"password"`
	RecoverySaltB64      string `json:"recovery_salt_b64"`
	RecoveryVerifier     string `json:"recovery_verifier"`
	WrappedAccountKeyB64 string `json:"wrapped_account_key_b64"`
	PublicKeyB64         string `json:"public_key_b64"`
}

// Register creates an account and returns an access token.
func Register(ctx context.Context, baseURL string, req RegisterReq) (token string, err error) {
	var out struct {
		AccessToken string `json:"access_token"`
	}
	if err := postJSON(ctx, baseURL+"/api/auth/register", req, &out); err != nil {
		return "", err
	}
	return out.AccessToken, nil
}

// Login authenticates with email + password and returns an access token.
func Login(ctx context.Context, baseURL, email, password string) (token string, err error) {
	var out struct {
		AccessToken string `json:"access_token"`
	}
	if err := postJSON(ctx, baseURL+"/api/auth/login", map[string]string{"email": email, "password": password}, &out); err != nil {
		return "", err
	}
	return out.AccessToken, nil
}

// GetAccount returns the recovery salt and recovery-wrapped account key for the
// authenticated user (used by `smuggle unlock`).
func GetAccount(ctx context.Context, baseURL, token string) (recoverySaltB64, wrappedAccountKeyB64 string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/account", nil)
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
		return "", "", httpErr("get account", resp)
	}
	var out struct {
		RecoverySaltB64      string `json:"recovery_salt_b64"`
		WrappedAccountKeyB64 string `json:"wrapped_account_key_b64"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", "", err
	}
	return out.RecoverySaltB64, out.WrappedAccountKeyB64, nil
}

// RecoverReq resets a forgotten password using the recovery key.
type RecoverReq struct {
	Email            string `json:"email"`
	RecoveryVerifier string `json:"recovery_verifier"`
	NewPassword      string `json:"new_password"`
}

// Recover resets the password and returns a fresh access token.
func Recover(ctx context.Context, baseURL string, req RecoverReq) (token string, err error) {
	var out struct {
		AccessToken string `json:"access_token"`
	}
	if err := postJSON(ctx, baseURL+"/api/auth/recover", req, &out); err != nil {
		return "", err
	}
	return out.AccessToken, nil
}

// SetPublicKey uploads the user's X25519 public key to the server.
func SetPublicKey(ctx context.Context, baseURL, token, pubKeyB64 string) error {
	body, _ := json.Marshal(map[string]string{"public_key_b64": pubKeyB64})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/api/me/pubkey", bytes.NewReader(body))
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
		return httpErr("set public key", resp)
	}
	return nil
}

// GetUserPubKey fetches another user's X25519 public key for ECIES wrapping.
// Returns (userID, pubKeyB64, error).
func GetUserPubKey(ctx context.Context, baseURL, token, username string) (userID, pubKeyB64 string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/users/"+username+"/pubkey", nil)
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
		return "", "", httpErr("get user pubkey", resp)
	}
	var out struct {
		UserID       string `json:"user_id"`
		PublicKeyB64 string `json:"public_key_b64"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", "", err
	}
	return out.UserID, out.PublicKeyB64, nil
}

// GetUser fetches a user's ID by username.
func GetUser(ctx context.Context, baseURL, token, username string) (userID string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/users/"+username, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := authHTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", httpErr("get user", resp)
	}
	var out struct {
		UserID string `json:"user_id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	return out.UserID, nil
}

// ResolveSlug resolves "owner/workspace" to a workspace ID.
func ResolveSlug(ctx context.Context, baseURL, token, ownerUsername, name string) (workspaceID string, err error) {
	url := fmt.Sprintf("%s/api/users/%s/workspaces/%s", baseURL, ownerUsername, name)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := authHTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", httpErr("resolve slug", resp)
	}
	var out struct {
		WorkspaceID string `json:"workspace_id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	return out.WorkspaceID, nil
}

// GetMe returns the authenticated user's username and public key.
func GetMe(ctx context.Context, baseURL, token string) (username, publicKeyB64 string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/me", nil)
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
		return "", "", httpErr("get me", resp)
	}
	var out struct {
		Username     string `json:"username"`
		PublicKeyB64 string `json:"public_key_b64"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", "", err
	}
	return out.Username, out.PublicKeyB64, nil
}

// AccountStatus is the authenticated user's plan and storage usage, as
// reported by the server (ciphertext bytes only — the server can't see
// plaintext content or sizes).
type AccountStatus struct {
	Plan       string
	UsedBytes  int64
	QuotaBytes int64
}

// GetAccountStatus fetches the authenticated user's plan and storage usage.
func GetAccountStatus(ctx context.Context, baseURL, token string) (AccountStatus, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/me", nil)
	if err != nil {
		return AccountStatus{}, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := authHTTP.Do(req)
	if err != nil {
		return AccountStatus{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return AccountStatus{}, httpErr("get account status", resp)
	}
	var out struct {
		Plan       string `json:"plan"`
		UsedBytes  int64  `json:"used_bytes"`
		QuotaBytes int64  `json:"quota_bytes"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return AccountStatus{}, err
	}
	return AccountStatus{Plan: out.Plan, UsedBytes: out.UsedBytes, QuotaBytes: out.QuotaBytes}, nil
}

// UpdateProfile updates the authenticated user's username and/or public key.
func UpdateProfile(ctx context.Context, baseURL, token string, username, publicKeyB64 string) error {
	body := map[string]string{}
	if username != "" {
		body["username"] = username
	}
	if publicKeyB64 != "" {
		body["public_key_b64"] = publicKeyB64
	}
	data, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, baseURL+"/api/me", bytes.NewReader(data))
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
		return httpErr("update profile", resp)
	}
	return nil
}

func postJSON(ctx context.Context, url string, in, out any) error {
	body, _ := json.Marshal(in)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := authHTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return httpErr("auth", resp)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
