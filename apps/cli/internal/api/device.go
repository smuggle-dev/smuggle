package api

import "context"

// DeviceCodeResp is the server's reply to a device-authorization request.
type DeviceCodeResp struct {
	DeviceCode              string `json:"device_code"`
	UserCode                string `json:"user_code"`
	VerificationURI         string `json:"verification_uri"`
	VerificationURIComplete string `json:"verification_uri_complete"`
	Interval                int    `json:"interval"`
	ExpiresIn               int    `json:"expires_in"`
}

// RequestDeviceCode starts a device-authorization flow.
func RequestDeviceCode(ctx context.Context, baseURL string) (DeviceCodeResp, error) {
	var out DeviceCodeResp
	if err := postJSON(ctx, baseURL+"/api/auth/device/code", struct{}{}, &out); err != nil {
		return DeviceCodeResp{}, err
	}
	return out, nil
}

// PollDeviceToken polls once for the access token. On success it returns the
// token and an empty status; otherwise it returns the server status
// ("authorization_pending", "expired", "access_denied").
func PollDeviceToken(ctx context.Context, baseURL, deviceCode string) (token, status string, err error) {
	var out struct {
		AccessToken string `json:"access_token"`
		Status      string `json:"status"`
	}
	if err := postJSON(ctx, baseURL+"/api/auth/device/token", map[string]string{"device_code": deviceCode}, &out); err != nil {
		return "", "", err
	}
	if out.AccessToken != "" {
		return out.AccessToken, "", nil
	}
	return "", out.Status, nil
}
