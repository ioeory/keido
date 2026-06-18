package handler

import (
	"database/sql"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/keido/keido/api/internal/middleware"
	"github.com/keido/keido/api/internal/model"
)

type InviteHandler struct {
	DB *sql.DB
}

func (h *InviteHandler) List(c *gin.Context) {
	rows, err := h.DB.Query(
		`SELECT id, code, created_by, expires_at, used_at, used_by, created_at FROM invites ORDER BY created_at DESC LIMIT 100`,
	)
	if err != nil {
		writeInternal(c, "query error")
		return
	}
	defer rows.Close()

	var invites []model.Invite
	for rows.Next() {
		var inv model.Invite
		var usedAt sql.NullString
		var usedBy sql.NullInt64
		if err := rows.Scan(&inv.ID, &inv.Code, &inv.CreatedBy, &inv.ExpiresAt, &usedAt, &usedBy, &inv.CreatedAt); err != nil {
			continue
		}
		if usedAt.Valid {
			inv.UsedAt = &usedAt.String
		}
		if usedBy.Valid {
			v := usedBy.Int64
			inv.UsedBy = &v
		}
		invites = append(invites, inv)
	}
	writeJSON(c, 200, invites)
}

func (h *InviteHandler) Create(c *gin.Context) {
	claims := middleware.GetClaims(c)
	code, err := generateInviteCode()
	if err != nil {
		writeInternal(c, "internal error")
		return
	}
	expires := time.Now().UTC().Add(7 * 24 * time.Hour).Format(time.RFC3339)
	result, err := h.DB.Exec(
		"INSERT INTO invites (code, created_by, expires_at) VALUES (?, ?, ?)",
		code, claims.UserID, expires,
	)
	if err != nil {
		writeInternal(c, "internal error")
		return
	}
	id, _ := result.LastInsertId()
	writeJSON(c, 201, gin.H{"id": id, "code": code, "expires_at": expires})
}

func (h *InviteHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	res, err := h.DB.Exec("DELETE FROM invites WHERE id=? AND used_at IS NULL", id)
	if err != nil {
		writeInternal(c, "internal error")
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		writeNotFound(c, "invite not found or already used")
		return
	}
	writeJSON(c, 200, gin.H{"message": "deleted"})
}
