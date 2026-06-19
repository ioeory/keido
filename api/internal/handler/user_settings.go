package handler

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"github.com/keido/keido/api/internal/middleware"
)

type UserSettingsHandler struct {
	DB *sql.DB
}

var allowedUserSettings = map[string]bool{
	"locale":        true,
	"theme_style":   true,
	"theme_mode":    true,
	"code_theme":    true,
	"theme_custom":    true,
	"theme_background": true,
}

func (h *UserSettingsHandler) Get(c *gin.Context) {
	claims := middleware.GetClaims(c)
	rows, err := h.DB.Query("SELECT key, value FROM user_settings WHERE user_id=?", claims.UserID)
	if err != nil {
		writeInternal(c, "query error")
		return
	}
	defer rows.Close()
	settings := map[string]string{}
	for rows.Next() {
		var k, v string
		rows.Scan(&k, &v)
		settings[k] = v
	}
	writeJSON(c, 200, settings)
}

func (h *UserSettingsHandler) Update(c *gin.Context) {
	claims := middleware.GetClaims(c)
	var req map[string]string
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBadRequest(c, "invalid json")
		return
	}
	for k, v := range req {
		if !allowedUserSettings[k] {
			continue
		}
		_, err := h.DB.Exec(
			`INSERT INTO user_settings (user_id, key, value) VALUES (?, ?, ?)
			 ON CONFLICT(user_id, key) DO UPDATE SET value=excluded.value`,
			claims.UserID, k, v,
		)
		if err != nil {
			writeInternal(c, "update error")
			return
		}
	}
	writeJSON(c, 200, gin.H{"message": "updated"})
}

func getUserSetting(db *sql.DB, userID int64, key, def string) string {
	var v string
	err := db.QueryRow("SELECT value FROM user_settings WHERE user_id=? AND key=?", userID, key).Scan(&v)
	if err != nil {
		return def
	}
	return v
}
