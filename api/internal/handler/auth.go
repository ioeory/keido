package handler

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/keido/keido/api/internal/config"
	"github.com/keido/keido/api/internal/middleware"
	"github.com/keido/keido/api/internal/model"
)

type AuthHandler struct {
	DB  *sql.DB
	Cfg *config.Config
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req struct {
		Username    string `json:"username"`
		Password    string `json:"password"`
		DisplayName string `json:"display_name"`
		InviteCode  string `json:"invite_code"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBadRequest(c, "invalid json")
		return
	}
	if req.Username == "" || req.Password == "" {
		writeBadRequest(c, "username and password required")
		return
	}
	if err := model.ValidatePassword(req.Password); err != nil {
		writeBadRequest(c, err.Error())
		return
	}

	role, err := h.resolveRegisterRole(req.InviteCode)
	if err != nil {
		if err.Error() == "internal error" {
			writeInternal(c, "internal error")
		} else if err.Error() == "registration requires an invite code" || err.Error() == "invalid or expired invite code" {
			writeForbidden(c, err.Error())
		} else {
			writeBadRequest(c, err.Error())
		}
		return
	}

	hash, err := model.HashPassword(req.Password)
	if err != nil {
		writeInternal(c, "internal error")
		return
	}

	tx, err := h.DB.Begin()
	if err != nil {
		writeInternal(c, "internal error")
		return
	}
	defer tx.Rollback()

	result, err := tx.Exec(
		"INSERT INTO users (username, password_hash, display_name, role) VALUES (?, ?, ?, ?)",
		req.Username, hash, req.DisplayName, role,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			writeConflict(c, "username taken")
			return
		}
		writeInternal(c, "internal error")
		return
	}
	userID, _ := result.LastInsertId()

	if req.InviteCode != "" {
		now := time.Now().UTC().Format(time.RFC3339)
		res, err := tx.Exec(
			`UPDATE invites SET used_at=?, used_by=? WHERE code=? AND used_at IS NULL AND expires_at > datetime('now')`,
			now, userID, req.InviteCode,
		)
		if err != nil {
			writeInternal(c, "internal error")
			return
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			writeBadRequest(c, "invalid or expired invite code")
			return
		}
	}

	if err := tx.Commit(); err != nil {
		writeInternal(c, "internal error")
		return
	}

	writeJSON(c, 201, gin.H{"message": "registered", "role": role})
}

func (h *AuthHandler) resolveRegisterRole(inviteCode string) (string, error) {
	var adminCount int
	if err := h.DB.QueryRow("SELECT COUNT(*) FROM users WHERE role=?", model.RoleAdmin).Scan(&adminCount); err != nil {
		return "", fmt.Errorf("internal error")
	}
	if adminCount == 0 {
		return model.RoleAdmin, nil
	}

	if inviteCode != "" {
		var id int64
		err := h.DB.QueryRow(
			`SELECT id FROM invites WHERE code=? AND used_at IS NULL AND expires_at > datetime('now')`,
			inviteCode,
		).Scan(&id)
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("invalid or expired invite code")
		}
		if err != nil {
			return "", fmt.Errorf("internal error")
		}
		return model.RoleAuthor, nil
	}

	if boolSetting(h.DB, "allow_open_register", true) {
		return model.RoleMember, nil
	}
	return "", fmt.Errorf("registration requires an invite code")
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBadRequest(c, "invalid json")
		return
	}

	var user model.User
	err := h.DB.QueryRow(
		"SELECT id, username, password_hash, display_name, role FROM users WHERE username=?",
		req.Username,
	).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.DisplayName, &user.Role)
	if err == sql.ErrNoRows {
		writeUnauthorized(c, "invalid credentials")
		return
	}
	if err != nil {
		writeInternal(c, "internal error")
		return
	}
	if !model.CheckPassword(user.PasswordHash, req.Password) {
		writeUnauthorized(c, "invalid credentials")
		return
	}

	pair, err := model.GenerateTokens(string(h.Cfg.JWTSecret), user.ID, user.Username, user.Role)
	if err != nil {
		writeInternal(c, "internal error")
		return
	}
	secure := c.Request.TLS != nil || strings.HasPrefix(c.GetHeader("X-Forwarded-Proto"), "https")
	middleware.SetTokenCookies(c, pair, secure)
	writeJSON(c, 200, gin.H{
		"user": gin.H{
			"id": user.ID, "username": user.Username,
			"display_name": user.DisplayName, "role": user.Role,
		},
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	middleware.ClearTokenCookies(c)
	writeJSON(c, 200, gin.H{"message": "logged out"})
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	rc, err := c.Cookie("refresh_token")
	if err != nil {
		writeUnauthorized(c, "refresh token required")
		return
	}
	claims, err := model.ValidateToken(string(h.Cfg.JWTSecret), rc)
	if err != nil {
		writeUnauthorized(c, "invalid refresh token")
		return
	}
	pair, err := model.GenerateTokens(string(h.Cfg.JWTSecret), claims.UserID, claims.Username, claims.Role)
	if err != nil {
		writeInternal(c, "internal error")
		return
	}
	secure := c.Request.TLS != nil || strings.HasPrefix(c.GetHeader("X-Forwarded-Proto"), "https")
	middleware.SetTokenCookies(c, pair, secure)
	writeJSON(c, 200, gin.H{"message": "refreshed"})
}

func (h *AuthHandler) Me(c *gin.Context) {
	claims := middleware.GetClaims(c)
	if claims == nil {
		writeUnauthorized(c, "not authenticated")
		return
	}
	var displayName string
	_ = h.DB.QueryRow("SELECT display_name FROM users WHERE id=?", claims.UserID).Scan(&displayName)
	writeJSON(c, 200, gin.H{
		"user": gin.H{
			"id": claims.UserID, "username": claims.Username,
			"display_name": displayName, "role": claims.Role,
		},
	})
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	claims := middleware.GetClaims(c)
	var req struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBadRequest(c, "invalid json")
		return
	}
	if req.CurrentPassword == "" || req.NewPassword == "" {
		writeBadRequest(c, "current and new password required")
		return
	}
	if err := model.ValidatePassword(req.NewPassword); err != nil {
		writeBadRequest(c, err.Error())
		return
	}

	var hash string
	err := h.DB.QueryRow("SELECT password_hash FROM users WHERE id=?", claims.UserID).Scan(&hash)
	if err != nil {
		writeInternal(c, "internal error")
		return
	}
	if !model.CheckPassword(hash, req.CurrentPassword) {
		writeUnauthorized(c, "current password is incorrect")
		return
	}
	if model.CheckPassword(hash, req.NewPassword) {
		writeBadRequest(c, "new password must differ from current password")
		return
	}

	newHash, err := model.HashPassword(req.NewPassword)
	if err != nil {
		writeInternal(c, "internal error")
		return
	}
	if _, err := h.DB.Exec("UPDATE users SET password_hash=? WHERE id=?", newHash, claims.UserID); err != nil {
		writeInternal(c, "update error")
		return
	}
	writeJSON(c, 200, gin.H{"message": "password updated"})
}

func generateInviteCode() (string, error) {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "inv_" + hex.EncodeToString(b), nil
}
