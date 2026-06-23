package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"time"
)

var authHTTP = &http.Client{Timeout: 30 * time.Second}

// Prelogin fetches the public Argon2id salts the client needs to derive its keys.
func Prelogin(ctx context.Context, baseURL, email string) (loginSaltB64, recoverySaltB64 string, err error) {
	var out struct {
		LoginSaltB64    string `json:"login_salt_b64"`
		RecoverySaltB64 string `json:"recovery_salt_b64"`
	}
	if err := postJSON(ctx, baseURL+"/api/auth/prelogin", map[string]string{"email": email}, &out); err != nil {
		return "", "", err
	}
	return out.LoginSaltB64, out.RecoverySaltB64, nil
}

// RegisterReq carries the verifiers and wrapped keys produced on the client.
type RegisterReq struct {
	Email                        string `json:"email"`
	LoginKey                     string `json:"login_key"`
	LoginSaltB64                 string `json:"login_salt_b64"`
	WrappedAccountKeyB64         string `json:"wrapped_account_key_b64"`
	RecoverySaltB64              string `json:"recovery_salt_b64"`
	RecoveryVerifier             string `json:"recovery_verifier"`
	WrappedAccountKeyRecoveryB64 string `json:"wrapped_account_key_recovery_b64"`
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

// Login verifies the client-derived login key and returns the token plus the
// wrapped account key for the client to unwrap.
func Login(ctx context.Context, baseURL, email, loginKeyB64 string) (token, wrappedAccountKeyB64 string, err error) {
	var out struct {
		AccessToken          string `json:"access_token"`
		WrappedAccountKeyB64 string `json:"wrapped_account_key_b64"`
	}
	body := map[string]string{"email": email, "login_key": loginKeyB64}
	if err := postJSON(ctx, baseURL+"/api/auth/login", body, &out); err != nil {
		return "", "", err
	}
	return out.AccessToken, out.WrappedAccountKeyB64, nil
}

// RecoverUnwrap proves possession of the recovery key and returns the
// recovery-wrapped account key.
func RecoverUnwrap(ctx context.Context, baseURL, email, recoveryVerifierB64 string) (wrappedAccountKeyRecoveryB64 string, err error) {
	var out struct {
		WrappedAccountKeyRecoveryB64 string `json:"wrapped_account_key_recovery_b64"`
	}
	body := map[string]string{"email": email, "recovery_verifier": recoveryVerifierB64}
	if err := postJSON(ctx, baseURL+"/api/auth/recover/unwrap", body, &out); err != nil {
		return "", err
	}
	return out.WrappedAccountKeyRecoveryB64, nil
}

// RecoverReq resets the password using the recovery key.
type RecoverReq struct {
	Email                   string `json:"email"`
	RecoveryVerifier        string `json:"recovery_verifier"`
	NewLoginKey             string `json:"new_login_key"`
	NewLoginSaltB64         string `json:"new_login_salt_b64"`
	NewWrappedAccountKeyB64 string `json:"new_wrapped_account_key_b64"`
}

// Recover finishes a recovery: stores new credentials and returns a token.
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
