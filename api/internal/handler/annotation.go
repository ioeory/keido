package handler

import (
	"database/sql"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/keido/keido/api/internal/middleware"
)

type AnnotationHandler struct {
	DB *sql.DB
}

type Annotation struct {
	ID        int64  `json:"id"`
	PostID    int64  `json:"post_id"`
	UserID    int64  `json:"user_id"`
	Quote     string `json:"quote"`
	Body      string `json:"body"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

func (h *AnnotationHandler) List(c *gin.Context) {
	claims := middleware.GetClaims(c)
	if claims == nil {
		writeUnauthorized(c, "login required")
		return
	}

	postID, err := strconv.ParseInt(c.Param("postId"), 10, 64)
	if err != nil || postID <= 0 {
		writeBadRequest(c, "invalid post id")
		return
	}
	if !h.postExists(postID) {
		writeNotFound(c, "post not found")
		return
	}

	rows, err := h.DB.Query(
		`SELECT id, post_id, user_id, quote, body, created_at, updated_at
		 FROM post_annotations WHERE post_id=? AND user_id=? ORDER BY created_at ASC`,
		postID, claims.UserID,
	)
	if err != nil {
		writeInternal(c, "query error")
		return
	}
	defer rows.Close()

	items := []Annotation{}
	for rows.Next() {
		var a Annotation
		if err := rows.Scan(&a.ID, &a.PostID, &a.UserID, &a.Quote, &a.Body, &a.CreatedAt, &a.UpdatedAt); err != nil {
			writeInternal(c, "scan error")
			return
		}
		items = append(items, a)
	}
	writeJSON(c, 200, items)
}

func (h *AnnotationHandler) Create(c *gin.Context) {
	claims := middleware.GetClaims(c)
	if claims == nil {
		writeUnauthorized(c, "login required")
		return
	}

	postID, err := strconv.ParseInt(c.Param("postId"), 10, 64)
	if err != nil || postID <= 0 {
		writeBadRequest(c, "invalid post id")
		return
	}
	if !h.postExists(postID) {
		writeNotFound(c, "post not found")
		return
	}

	var req struct {
		Quote string `json:"quote"`
		Body  string `json:"body"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBadRequest(c, "invalid json")
		return
	}
	req.Body = strings.TrimSpace(req.Body)
	if req.Body == "" {
		writeBadRequest(c, "body required")
		return
	}
	req.Quote = strings.TrimSpace(req.Quote)

	result, err := h.DB.Exec(
		`INSERT INTO post_annotations (post_id, user_id, quote, body) VALUES (?, ?, ?, ?)`,
		postID, claims.UserID, req.Quote, req.Body,
	)
	if err != nil {
		writeInternal(c, err.Error())
		return
	}
	id, _ := result.LastInsertId()
	writeJSON(c, 201, gin.H{"id": id})
}

func (h *AnnotationHandler) Update(c *gin.Context) {
	claims := middleware.GetClaims(c)
	if claims == nil {
		writeUnauthorized(c, "login required")
		return
	}

	postID, _ := strconv.ParseInt(c.Param("postId"), 10, 64)
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	var req struct {
		Quote string `json:"quote"`
		Body  string `json:"body"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBadRequest(c, "invalid json")
		return
	}
	req.Body = strings.TrimSpace(req.Body)
	if req.Body == "" {
		writeBadRequest(c, "body required")
		return
	}
	req.Quote = strings.TrimSpace(req.Quote)

	res, err := h.DB.Exec(
		`UPDATE post_annotations SET quote=?, body=?, updated_at=datetime('now')
		 WHERE id=? AND post_id=? AND user_id=?`,
		req.Quote, req.Body, id, postID, claims.UserID,
	)
	if err != nil {
		writeInternal(c, err.Error())
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		writeNotFound(c, "not found")
		return
	}
	writeJSON(c, 200, gin.H{"message": "updated"})
}

func (h *AnnotationHandler) Delete(c *gin.Context) {
	claims := middleware.GetClaims(c)
	if claims == nil {
		writeUnauthorized(c, "login required")
		return
	}

	postID, _ := strconv.ParseInt(c.Param("postId"), 10, 64)
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	res, err := h.DB.Exec(
		`DELETE FROM post_annotations WHERE id=? AND post_id=? AND user_id=?`,
		id, postID, claims.UserID,
	)
	if err != nil {
		writeInternal(c, err.Error())
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		writeNotFound(c, "not found")
		return
	}
	writeJSON(c, 200, gin.H{"message": "deleted"})
}

func (h *AnnotationHandler) postExists(postID int64) bool {
	var n int
	err := h.DB.QueryRow("SELECT COUNT(*) FROM posts WHERE id=?", postID).Scan(&n)
	return err == nil && n > 0
}
