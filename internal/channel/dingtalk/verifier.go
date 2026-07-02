package dingtalk

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

// Adapter implements channel.IMAdapter for DingTalk chatbots.
type Adapter struct {
	WebhookSecret string
	AccessToken   string
}

// NewAdapter creates a DingTalk adapter with the bot's webhook secret and access token.
func NewAdapter(webhookSecret, accessToken string) *Adapter {
	return &Adapter{
		WebhookSecret: webhookSecret,
		AccessToken:   accessToken,
	}
}

// Verify checks the HMAC-SHA256 signature on the DingTalk webhook request.
func (a *Adapter) Verify(r *http.Request) error {
	timestamp := r.Header.Get("timestamp")
	signature := r.Header.Get("sign")

	body, err := io.ReadAll(r.Body)
	if err != nil {
		return fmt.Errorf("read body: %w", err)
	}
	// Restore body so ParseIncoming can read it again.
	r.Body = io.NopCloser(bytes.NewReader(body))

	if a.WebhookSecret == "" {
		return fmt.Errorf("webhook secret not configured")
	}

	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid timestamp: %w", err)
	}
	if time.Since(time.UnixMilli(ts)) > 5*time.Minute {
		return fmt.Errorf("timestamp expired")
	}

	mac := hmac.New(sha256.New, []byte(a.WebhookSecret))
	mac.Write([]byte(timestamp + "\n" + string(body)))
	expected := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	if !hmac.Equal([]byte(signature), []byte(expected)) {
		return fmt.Errorf("signature mismatch")
	}
	return nil
}
