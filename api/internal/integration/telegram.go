package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type TelegramPublisher struct {
	Client *http.Client
}

func NewTelegramPublisher() *TelegramPublisher {
	return &TelegramPublisher{Client: &http.Client{Timeout: 15 * time.Second}}
}

func (t *TelegramPublisher) Provider() string { return "telegram" }

func (t *TelegramPublisher) PublishPost(ctx context.Context, cfg map[string]string, title, body, slug string) error {
	token := strings.TrimSpace(cfg["bot_token"])
	chatID := strings.TrimSpace(cfg["chat_id"])
	if token == "" || chatID == "" {
		return fmt.Errorf("telegram bot_token and chat_id required")
	}

	text := strings.TrimSpace(title)
	if body != "" {
		if text != "" {
			text += "\n\n"
		}
		text += body
	}
	if slug != "" {
		text += "\n\n/" + slug
	}
	if len(text) > 4000 {
		text = text[:3997] + "..."
	}

	payload := map[string]interface{}{
		"chat_id": chatID,
		"text":    text,
	}
	b, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", token),
		bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := t.Client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		return fmt.Errorf("telegram API error: %s", res.Status)
	}
	return nil
}
