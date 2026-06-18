package integration

import (
	"context"
	"fmt"
)

type GoogleTasksSync struct{}

func (g *GoogleTasksSync) Provider() string    { return "google_tasks" }
func (g *GoogleTasksSync) DisplayName() string { return "Google Tasks" }

func (g *GoogleTasksSync) SyncPull(ctx context.Context, cfg map[string]string) ([]ExternalTask, error) {
	if cfg["access_token"] == "" {
		return nil, fmt.Errorf("google_tasks: OAuth not connected — configure access_token in settings")
	}
	// Placeholder until OAuth flow is wired; returns empty list without error when token present.
	return []ExternalTask{}, nil
}

func (g *GoogleTasksSync) SyncPush(ctx context.Context, cfg map[string]string, tasks []ExternalTask) error {
	if cfg["access_token"] == "" {
		return fmt.Errorf("google_tasks: OAuth not connected")
	}
	return nil
}

type GoogleKeepSync struct{}

func (g *GoogleKeepSync) Provider() string    { return "google_keep" }
func (g *GoogleKeepSync) DisplayName() string { return "Google Keep" }

func (g *GoogleKeepSync) SyncPull(ctx context.Context, cfg map[string]string) ([]ExternalTask, error) {
	if cfg["access_token"] == "" {
		return nil, fmt.Errorf("google_keep: OAuth not connected")
	}
	return []ExternalTask{}, nil
}

func (g *GoogleKeepSync) SyncPush(ctx context.Context, cfg map[string]string, tasks []ExternalTask) error {
	if cfg["access_token"] == "" {
		return fmt.Errorf("google_keep: OAuth not connected")
	}
	return nil
}

type GoogleCalendarSync struct{}

func (g *GoogleCalendarSync) Provider() string    { return "google_calendar" }
func (g *GoogleCalendarSync) DisplayName() string { return "Google Calendar" }

func (g *GoogleCalendarSync) SyncPull(ctx context.Context, cfg map[string]string) ([]ExternalTask, error) {
	if cfg["access_token"] == "" {
		return nil, fmt.Errorf("google_calendar: OAuth not connected")
	}
	return []ExternalTask{}, nil
}

func (g *GoogleCalendarSync) SyncPush(ctx context.Context, cfg map[string]string, tasks []ExternalTask) error {
	if cfg["access_token"] == "" {
		return fmt.Errorf("google_calendar: OAuth not connected")
	}
	return nil
}

func TaskSyncProviders() []TaskSyncProvider {
	return []TaskSyncProvider{
		&GoogleTasksSync{},
		&GoogleKeepSync{},
		&GoogleCalendarSync{},
	}
}

func TaskSyncByProvider(name string) (TaskSyncProvider, bool) {
	for _, p := range TaskSyncProviders() {
		if p.Provider() == name {
			return p, true
		}
	}
	return nil, false
}
