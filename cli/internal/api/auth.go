package api

import (
	"bytes"
	"context"
	"encoding/json"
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
	Password             string `json:"password"`
	RecoverySaltB64      string `json:"recovery_salt_b64"`
	RecoveryVerifier     string `json:"recovery_verifier"`
	WrappedAccountKeyB64 string `json:"wrapped_account_key_b64"`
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
