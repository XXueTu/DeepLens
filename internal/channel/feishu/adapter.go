package feishu

import (
	"context"
	"fmt"
	"net/http"

	"DeepLens/internal/channel"
)

// Adapter is a placeholder implementation of channel.IMAdapter for Feishu.
type Adapter struct{}

func NewAdapter() *Adapter { return &Adapter{} }

func (a *Adapter) Verify(r *http.Request) error { return nil }

func (a *Adapter) ParseIncoming(r *http.Request) (*channel.IMMessage, error) {
	return nil, fmt.Errorf("feishu adapter not implemented")
}

func (a *Adapter) SendReply(ctx context.Context, msg *channel.IMMessage, text string) error {
	return fmt.Errorf("feishu adapter not implemented")
}
