package dingtalk

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"DeepLens/internal/channel"
)

const dingtalkOpenAPIBase = "https://oapi.dingtalk.com"

// Client calls DingTalk OpenAPI to send replies asynchronously.
type Client struct {
	AccessToken string
	HTTPClient  *http.Client
}

// NewClient creates a DingTalk OpenAPI client.
func NewClient(accessToken string) *Client {
	return &Client{
		AccessToken: accessToken,
		HTTPClient:  http.DefaultClient,
	}
}

// SendReply sends a text message back to the conversation identified by msg.
// In production this should select single-chat vs group-chat endpoints based on msg.IsGroup.
func (c *Client) SendReply(ctx context.Context, msg *channel.IMMessage, text string) error {
	if c.AccessToken == "" {
		return fmt.Errorf("dingtalk access token not configured")
	}

	payload := map[string]any{
		"msgtype": "text",
		"text": map[string]string{
			"content": text,
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("%s/robot/send?access_token=%s", dingtalkOpenAPIBase, c.AccessToken)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("dingtalk send failed: %s", resp.Status)
	}
	return nil
}

// SendReply implements channel.IMAdapter by delegating to the OpenAPI client.
func (a *Adapter) SendReply(ctx context.Context, msg *channel.IMMessage, text string) error {
	return NewClient(a.AccessToken).SendReply(ctx, msg, text)
}
