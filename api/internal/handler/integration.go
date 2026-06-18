package handler

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/keido/keido/api/internal/integration"
	"github.com/keido/keido/api/internal/middleware"
)

type IntegrationHandler struct {
	DB        *sql.DB
	Telegram  integration.IMPublisher
}

type IMIntegrationView struct {
	Provider      string            `json:"provider"`
	Enabled       bool              `json:"enabled"`
	Config        map[string]string `json:"config"`
	WebhookURL    string            `json:"webhook_url,omitempty"`
	HasWebhookKey bool              `json:"has_webhook_secret"`
}

type TaskSyncView struct {
	Provider   string            `json:"provider"`
	DisplayName string           `json:"display_name"`
	Enabled    bool              `json:"enabled"`
	Config     map[string]string `json:"config"`
	LastSyncAt *string           `json:"last_sync_at"`
	Connected  bool              `json:"connected"`
}

func (h *IntegrationHandler) ListIM(c *gin.Context) {
	claims := middleware.GetClaims(c)
	rows, err := h.DB.Query(
		`SELECT provider, config_json, enabled, webhook_secret FROM im_integrations WHERE user_id=?`,
		claims.UserID,
	)
	if err != nil {
		writeInternal(c, "query error")
		return
	}
	defer rows.Close()

	byProvider := map[string]IMIntegrationView{}
	for rows.Next() {
		var provider, cfgJSON, secret string
		var enabled int
		rows.Scan(&provider, &cfgJSON, &enabled, &secret)
		cfg := integration.ParseConfig(cfgJSON)
		safeCfg := map[string]string{}
		if v := cfg["chat_id"]; v != "" {
			safeCfg["chat_id"] = v
		}
		if cfg["bot_token"] != "" {
			safeCfg["bot_token"] = "••••••••"
		}
		byProvider[provider] = IMIntegrationView{
			Provider: provider, Enabled: enabled == 1, Config: safeCfg,
			HasWebhookKey: secret != "",
		}
	}

	out := make([]IMIntegrationView, 0)
	// Always expose telegram slot for UI
	if v, ok := byProvider["telegram"]; ok {
		v.WebhookURL = h.webhookURL(c, claims.UserID)
		out = append(out, v)
	} else {
		out = append(out, IMIntegrationView{
			Provider: "telegram", Enabled: false, Config: map[string]string{},
			WebhookURL: h.webhookURL(c, claims.UserID),
		})
	}
	writeJSON(c, 200, out)
}

func (h *IntegrationHandler) UpdateIM(c *gin.Context) {
	claims := middleware.GetClaims(c)
	provider := c.Param("provider")
	if provider != "telegram" {
		writeBadRequest(c, "unsupported provider")
		return
	}

	var req struct {
		Enabled       bool              `json:"enabled"`
		Config        map[string]string `json:"config"`
		WebhookSecret string            `json:"webhook_secret"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBadRequest(c, "invalid json")
		return
	}

	var existingCfg, existingSecret string
	_ = h.DB.QueryRow(
		`SELECT config_json, webhook_secret FROM im_integrations WHERE user_id=? AND provider=?`,
		claims.UserID, provider,
	).Scan(&existingCfg, &existingSecret)

	cfg := integration.ParseConfig(existingCfg)
	for k, v := range req.Config {
		if v == "••••••••" {
			continue
		}
		cfg[k] = strings.TrimSpace(v)
	}
	secret := existingSecret
	if req.WebhookSecret != "" {
		secret = req.WebhookSecret
	} else if secret == "" {
		secret = randomSecret()
	}

	enabled := 0
	if req.Enabled {
		enabled = 1
	}
	_, err := h.DB.Exec(
		`INSERT INTO im_integrations (user_id, provider, config_json, enabled, webhook_secret)
		 VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT(user_id, provider) DO UPDATE SET
		   config_json=excluded.config_json, enabled=excluded.enabled, webhook_secret=excluded.webhook_secret`,
		claims.UserID, provider, integration.EncodeConfig(cfg), enabled, secret,
	)
	if err != nil {
		writeInternal(c, "save error")
		return
	}
	writeJSON(c, 200, gin.H{"message": "updated", "webhook_url": h.webhookURL(c, claims.UserID)})
}

func (h *IntegrationHandler) ListTaskSync(c *gin.Context) {
	claims := middleware.GetClaims(c)
	rows, err := h.DB.Query(
		`SELECT provider, config_json, enabled, last_sync_at FROM task_sync_connections WHERE user_id=?`,
		claims.UserID,
	)
	if err != nil {
		writeInternal(c, "query error")
		return
	}
	defer rows.Close()

	saved := map[string]TaskSyncView{}
	for rows.Next() {
		var provider, cfgJSON string
		var enabled int
		var lastSync sql.NullString
		rows.Scan(&provider, &cfgJSON, &enabled, &lastSync)
		cfg := integration.ParseConfig(cfgJSON)
		safeCfg := map[string]string{}
		if cfg["access_token"] != "" {
			safeCfg["access_token"] = "••••••••"
		}
		if cfg["refresh_token"] != "" {
			safeCfg["refresh_token"] = "••••••••"
		}
		v := TaskSyncView{
			Provider: provider, Enabled: enabled == 1, Config: safeCfg,
			Connected: cfg["access_token"] != "",
		}
		if lastSync.Valid {
			v.LastSyncAt = &lastSync.String
		}
		saved[provider] = v
	}

	out := make([]TaskSyncView, 0)
	for _, p := range integration.TaskSyncProviders() {
		name := p.Provider()
		if v, ok := saved[name]; ok {
			v.DisplayName = p.DisplayName()
			out = append(out, v)
		} else {
			out = append(out, TaskSyncView{
				Provider: name, DisplayName: p.DisplayName(),
				Enabled: false, Config: map[string]string{}, Connected: false,
			})
		}
	}
	writeJSON(c, 200, out)
}

func (h *IntegrationHandler) UpdateTaskSync(c *gin.Context) {
	claims := middleware.GetClaims(c)
	provider := c.Param("provider")
	if _, ok := integration.TaskSyncByProvider(provider); !ok {
		writeBadRequest(c, "unsupported provider")
		return
	}

	var req struct {
		Enabled bool              `json:"enabled"`
		Config  map[string]string `json:"config"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBadRequest(c, "invalid json")
		return
	}

	var existingCfg string
	_ = h.DB.QueryRow(
		`SELECT config_json FROM task_sync_connections WHERE user_id=? AND provider=?`,
		claims.UserID, provider,
	).Scan(&existingCfg)

	cfg := integration.ParseConfig(existingCfg)
	for k, v := range req.Config {
		if v == "••••••••" {
			continue
		}
		cfg[k] = strings.TrimSpace(v)
	}
	enabled := 0
	if req.Enabled {
		enabled = 1
	}
	_, err := h.DB.Exec(
		`INSERT INTO task_sync_connections (user_id, provider, config_json, enabled)
		 VALUES (?, ?, ?, ?)
		 ON CONFLICT(user_id, provider) DO UPDATE SET
		   config_json=excluded.config_json, enabled=excluded.enabled`,
		claims.UserID, provider, integration.EncodeConfig(cfg), enabled,
	)
	if err != nil {
		writeInternal(c, "save error")
		return
	}
	writeJSON(c, 200, gin.H{"message": "updated"})
}

func (h *IntegrationHandler) SyncTasks(c *gin.Context) {
	claims := middleware.GetClaims(c)
	provider := c.Param("provider")
	p, ok := integration.TaskSyncByProvider(provider)
	if !ok {
		writeBadRequest(c, "unsupported provider")
		return
	}

	var cfgJSON string
	var enabled int
	err := h.DB.QueryRow(
		`SELECT config_json, enabled FROM task_sync_connections WHERE user_id=? AND provider=?`,
		claims.UserID, provider,
	).Scan(&cfgJSON, &enabled)
	if err == sql.ErrNoRows {
		writeBadRequest(c, "provider not configured")
		return
	}
	if err != nil {
		writeInternal(c, "query error")
		return
	}
	if enabled == 0 {
		writeBadRequest(c, "sync disabled for this provider")
		return
	}

	cfg := integration.ParseConfig(cfgJSON)
	external, err := p.SyncPull(context.Background(), cfg)
	if err != nil {
		writeBadRequest(c, err.Error())
		return
	}

	imported := 0
	for _, et := range external {
		status := et.Status
		if status == "" {
			status = "todo"
		}
		priority := et.Priority
		if priority == "" {
			priority = "medium"
		}
		_, err := h.DB.Exec(
			`INSERT INTO tasks (title, description, status, priority, owner_id, due_date)
			 VALUES (?, ?, ?, ?, ?, ?)`,
			et.Title, et.Description, status, priority, claims.UserID, nullIfEmpty(et.DueDate),
		)
		if err == nil {
			imported++
		}
	}

	h.DB.Exec(
		`UPDATE task_sync_connections SET last_sync_at=datetime('now') WHERE user_id=? AND provider=?`,
		claims.UserID, provider,
	)
	writeJSON(c, 200, gin.H{"message": "synced", "imported": imported})
}

func (h *IntegrationHandler) TelegramWebhook(c *gin.Context) {
	userID := c.Param("userId")
	secret := c.GetHeader("X-Keido-Webhook-Secret")
	if secret == "" {
		secret = c.Query("secret")
	}

	var cfgJSON, storedSecret string
	var enabled int
	err := h.DB.QueryRow(
		`SELECT config_json, webhook_secret, enabled FROM im_integrations
		 WHERE user_id=? AND provider='telegram'`,
		userID,
	).Scan(&cfgJSON, &storedSecret, &enabled)
	if err != nil || enabled == 0 || storedSecret == "" || storedSecret != secret {
		writeUnauthorized(c, "invalid webhook")
		return
	}

	var update struct {
		Message struct {
			Text string `json:"text"`
			Chat struct {
				ID int64 `json:"id"`
			} `json:"chat"`
		} `json:"message"`
	}
	if err := c.ShouldBindJSON(&update); err != nil {
		writeBadRequest(c, "invalid json")
		return
	}
	text := strings.TrimSpace(update.Message.Text)
	if text == "" {
		writeJSON(c, 200, gin.H{"ok": true})
		return
	}

	// Parse simple format: first line = title, rest = body
	lines := strings.SplitN(text, "\n", 2)
	title := strings.TrimSpace(lines[0])
	body := ""
	if len(lines) > 1 {
		body = strings.TrimSpace(lines[1])
	}
	slug := slugify(title)
	if slug == "" {
		slug = "telegram-" + randomSecret()[:8]
	}

	uid, err := strconv.ParseInt(userID, 10, 64)
	if err != nil {
		writeBadRequest(c, "invalid user")
		return
	}

	_, err = h.DB.Exec(
		`INSERT INTO posts (type, title, slug, body, author_id, status, visibility, published_at)
		 VALUES ('article', ?, ?, ?, ?, 'published', 'public', datetime('now'))`,
		title, slug, body, uid,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			slug = slug + "-" + randomSecret()[:6]
			h.DB.Exec(
				`INSERT INTO posts (type, title, slug, body, author_id, status, visibility, published_at)
				 VALUES ('article', ?, ?, ?, ?, 'published', 'public', datetime('now'))`,
				title, slug, body, uid,
			)
		}
	}
	writeJSON(c, 200, gin.H{"ok": true})
}

func (h *IntegrationHandler) webhookURL(c *gin.Context, userID int64) string {
	scheme := "http"
	if c.Request.TLS != nil || strings.HasPrefix(c.GetHeader("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	host := c.Request.Host
	return scheme + "://" + host + "/api/webhooks/telegram/" + strconv.FormatInt(userID, 10)
}

func randomSecret() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func nullIfEmpty(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

// PublishPostToIM sends a published post to configured IM channels.
func PublishPostToIM(db *sql.DB, pub integration.IMPublisher, authorID int64, title, body, slug string) {
	if pub == nil {
		pub = integration.NewTelegramPublisher()
	}
	var cfgJSON string
	var enabled int
	err := db.QueryRow(
		`SELECT config_json, enabled FROM im_integrations WHERE user_id=? AND provider='telegram' AND enabled=1`,
		authorID,
	).Scan(&cfgJSON, &enabled)
	if err != nil || enabled == 0 {
		return
	}
	cfg := integration.ParseConfig(cfgJSON)
	_ = pub.PublishPost(context.Background(), cfg, title, body, slug)
}
