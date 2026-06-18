package handler

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"github.com/keido/keido/api/internal/model"
)

type AdminHandler struct {
	DB *sql.DB
}

func (h *AdminHandler) PublicSettings(c *gin.Context) {
	name, _ := getSetting(h.DB, "site_name")
	tagline, _ := getSetting(h.DB, "site_tagline")
	writeJSON(c, 200, gin.H{"site_name": name, "site_tagline": tagline})
}

func (h *AdminHandler) GetSettings(c *gin.Context) {
	rows, err := h.DB.Query("SELECT key, value FROM settings")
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

func (h *AdminHandler) UpdateSettings(c *gin.Context) {
	var req map[string]string
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBadRequest(c, "invalid json")
		return
	}
	allowed := map[string]bool{
		"site_name": true, "site_tagline": true,
		"allow_open_register": true, "guest_comment_moderation": true,
	}
	for k, v := range req {
		if !allowed[k] {
			continue
		}
		h.DB.Exec("INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", k, v)
	}
	writeJSON(c, 200, gin.H{"message": "updated"})
}

func (h *AdminHandler) ListUsers(c *gin.Context) {
	rows, err := h.DB.Query("SELECT id, username, display_name, role, created_at FROM users ORDER BY created_at ASC")
	if err != nil {
		writeInternal(c, "query error")
		return
	}
	defer rows.Close()
	var users []model.User
	for rows.Next() {
		var u model.User
		rows.Scan(&u.ID, &u.Username, &u.DisplayName, &u.Role, &u.CreatedAt)
		users = append(users, u)
	}
	writeJSON(c, 200, users)
}

func (h *AdminHandler) UpdateUser(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		DisplayName string `json:"display_name"`
		Role        string `json:"role"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBadRequest(c, "invalid json")
		return
	}
	if req.Role != "" && !model.ValidRole(req.Role) {
		writeBadRequest(c, "invalid role")
		return
	}
	if req.DisplayName != "" && req.Role != "" {
		_, err := h.DB.Exec("UPDATE users SET display_name=?, role=? WHERE id=?", req.DisplayName, req.Role, id)
		if err != nil {
			writeInternal(c, "update error")
			return
		}
	} else if req.Role != "" {
		_, err := h.DB.Exec("UPDATE users SET role=? WHERE id=?", req.Role, id)
		if err != nil {
			writeInternal(c, "update error")
			return
		}
	} else if req.DisplayName != "" {
		_, err := h.DB.Exec("UPDATE users SET display_name=? WHERE id=?", req.DisplayName, id)
		if err != nil {
			writeInternal(c, "update error")
			return
		}
	}
	writeJSON(c, 200, gin.H{"message": "updated"})
}

func (h *AdminHandler) DeleteUser(c *gin.Context) {
	id := c.Param("id")
	var role string
	var userID int64
	if err := h.DB.QueryRow("SELECT id, role FROM users WHERE id=?", id).Scan(&userID, &role); err != nil {
		writeNotFound(c, "user not found")
		return
	}
	if role == model.RoleAdmin {
		var adminCount int
		h.DB.QueryRow("SELECT COUNT(*) FROM users WHERE role=?", model.RoleAdmin).Scan(&adminCount)
		if adminCount <= 1 {
			writeForbidden(c, "cannot delete the last admin")
			return
		}
	}
	res, err := h.DB.Exec("DELETE FROM users WHERE id=?", id)
	if err != nil {
		writeInternal(c, "delete error")
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		writeNotFound(c, "user not found")
		return
	}
	writeJSON(c, 200, gin.H{"message": "deleted"})
}
