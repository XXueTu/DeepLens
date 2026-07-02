package dingtalk

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"DeepLens/internal/channel"
)

// WebhookHandler receives DingTalk reverse webhooks and dispatches them to the agent runtime.
type WebhookHandler struct {
	adapter    channel.IMAdapter
	dispatcher Dispatcher
}

// Dispatcher forwards an IM message to the core agent API and sends the reply.
type Dispatcher interface {
	Dispatch(ctx context.Context, msg *channel.IMMessage)
}

// NewWebhookHandler creates a handler bound to the given adapter and dispatcher.
func NewWebhookHandler(adapter channel.IMAdapter, dispatcher Dispatcher) *WebhookHandler {
	return &WebhookHandler{adapter: adapter, dispatcher: dispatcher}
}

// ServeHTTP implements http.Handler.
// It verifies the request, parses the message, and acknowledges immediately to avoid DingTalk's 5s timeout.
func (h *WebhookHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := h.adapter.Verify(r); err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	msg, err := h.adapter.ParseIncoming(r)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	// Ignore group messages where the bot is not mentioned.
	if msg.IsGroup && !msg.IsMentioned {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Dispatch asynchronously; the actual reply is sent via DingTalk OpenAPI.
	go h.dispatcher.Dispatch(r.Context(), msg)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"msgtype": "text",
		"text":    map[string]string{"content": "已收到，正在处理…"},
	})
}

// dingtalkWebhookBody mirrors the JSON payload sent by DingTalk chatbot webhooks.
type dingtalkWebhookBody struct {
	ConversationType string `json:"conversationType"` // 1 = single chat, 2 = group chat
	ChatbotCorpID    string `json:"chatbotCorpId"`
	ChatbotUserID    string `json:"chatbotUserId"`
	SenderStaffID    string `json:"senderStaffId"`
	SenderNick       string `json:"senderNick"`
	Text             struct {
		Content string `json:"content"`
	} `json:"text"`
	AtUsers []struct {
		DingtalkID string `json:"dingtalkId"`
	} `json:"atUsers"`
}

// ParseIncoming extracts a canonical IMMessage from a DingTalk webhook request.
func (a *Adapter) ParseIncoming(r *http.Request) (*channel.IMMessage, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}

	var payload dingtalkWebhookBody
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}

	content := strings.TrimSpace(payload.Text.Content)
	isGroup := payload.ConversationType == "2"
	isMentioned := len(payload.AtUsers) > 0

	return &channel.IMMessage{
		Platform:    "dingtalk",
		ChannelID:   payload.ChatbotCorpID,
		SenderID:    payload.SenderStaffID,
		SenderName:  payload.SenderNick,
		Content:     content,
		IsGroup:     isGroup,
		IsMentioned: isMentioned,
		Raw:         body,
	}, nil
}
