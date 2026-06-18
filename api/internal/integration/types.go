package integration

import (
	"context"
	"encoding/json"
)

// IMPublisher publishes content from instant messaging platforms.
type IMPublisher interface {
	Provider() string
	PublishPost(ctx context.Context, cfg map[string]string, title, body, slug string) error
}

// TaskSyncProvider syncs tasks with external systems.
type TaskSyncProvider interface {
	Provider() string
	DisplayName() string
	SyncPull(ctx context.Context, cfg map[string]string) ([]ExternalTask, error)
	SyncPush(ctx context.Context, cfg map[string]string, tasks []ExternalTask) error
}

type ExternalTask struct {
	ExternalID  string `json:"external_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
	Priority    string `json:"priority"`
	DueDate     string `json:"due_date,omitempty"`
}

func ParseConfig(raw string) map[string]string {
	if raw == "" {
		return map[string]string{}
	}
	out := map[string]string{}
	_ = json.Unmarshal([]byte(raw), &out)
	return out
}

func EncodeConfig(cfg map[string]string) string {
	if cfg == nil {
		cfg = map[string]string{}
	}
	b, _ := json.Marshal(cfg)
	return string(b)
}
