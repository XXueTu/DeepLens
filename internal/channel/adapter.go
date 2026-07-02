package channel

import (
	"context"
	"net/http"
)

// IMMessage is the canonical representation of an incoming IM message.
// It is produced by platform-specific adapters and consumed by the agent dispatcher.
type IMMessage struct {
	Platform    string
	ChannelID   string
	SenderID    string
	SenderName  string
	Content     string
	IsGroup     bool
	IsMentioned bool
	Raw         []byte
}

// IMAdapter abstracts DingTalk, WeChat, Feishu, and future IM platforms.
type IMAdapter interface {
	// Verify validates the authenticity of an incoming webhook request.
	Verify(r *http.Request) error

	// ParseIncoming extracts a canonical IMMessage from a webhook request body.
	ParseIncoming(r *http.Request) (*IMMessage, error)

	// SendReply delivers the agent response back to the user/channel.
	SendReply(ctx context.Context, msg *IMMessage, text string) error
}
