package handler

import (
	"database/sql"
	"fmt"
	"io"
	"mime"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/keido/keido/api/internal/middleware"
	"github.com/keido/keido/api/internal/model"
	"github.com/keido/keido/api/internal/storage"
)

type MediaHandler struct {
	DB      *sql.DB
	Storage storage.Storage
}

type MediaItem struct {
	ID         int64  `json:"id"`
	StorageKey string `json:"storage_key"`
	MimeType   string `json:"mime_type"`
	Width      *int   `json:"width"`
	Height     *int   `json:"height"`
	Size       int64  `json:"size"`
	UploaderID int64  `json:"uploader_id"`
	PostID     *int64 `json:"post_id"`
	CreatedAt  string `json:"created_at"`
	URL        string `json:"url"`
}

func (h *MediaHandler) Upload(c *gin.Context) {
	claims := middleware.GetClaims(c)
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		writeBadRequest(c, "file required")
		return
	}
	defer file.Close()

	ext := filepath.Ext(header.Filename)
	mimeType := header.Header.Get("Content-Type")
	if mimeType == "" && ext != "" {
		mimeType = mime.TypeByExtension(ext)
	}
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	key := fmt.Sprintf("%s/%s%s", time.Now().Format("2006/01"), uuid.New().String(), ext)

	meta := storage.MediaMeta{
		Key:      key,
		MimeType: mimeType,
		Size:     header.Size,
	}

	if err := h.Storage.Put(c.Request.Context(), key, file, meta); err != nil {
		writeInternal(c, "upload failed: "+err.Error())
		return
	}

	postIDStr := c.PostForm("post_id")
	var postID *int64
	if postIDStr != "" {
		if pid, err := strconv.ParseInt(postIDStr, 10, 64); err == nil {
			postID = &pid
		}
	}

	result, err := h.DB.Exec(
		"INSERT INTO media (storage_key, mime_type, size, uploader_id, post_id) VALUES (?, ?, ?, ?, ?)",
		key, meta.MimeType, meta.Size, claims.UserID, postID,
	)
	if err != nil {
		writeInternal(c, "db error")
		return
	}
	id, _ := result.LastInsertId()
	writeJSON(c, 201, gin.H{
		"id": id, "url": h.Storage.URL(key), "key": key,
		"mime_type": meta.MimeType, "size": meta.Size,
	})
}

func (h *MediaHandler) List(c *gin.Context) {
	claims := middleware.GetClaims(c)
	query := "SELECT id, storage_key, mime_type, width, height, size, uploader_id, post_id, created_at FROM media"
	args := []interface{}{}
	if claims.Role != model.RoleAdmin {
		query += " WHERE uploader_id=?"
		args = append(args, claims.UserID)
	}
	query += " ORDER BY created_at DESC LIMIT 100"
	rows, _ := h.DB.Query(query, args...)
	defer rows.Close()
	var items []MediaItem
	for rows.Next() {
		var m MediaItem
		rows.Scan(&m.ID, &m.StorageKey, &m.MimeType, &m.Width, &m.Height, &m.Size, &m.UploaderID, &m.PostID, &m.CreatedAt)
		m.URL = h.Storage.URL(m.StorageKey)
		items = append(items, m)
	}
	writeJSON(c, 200, items)
}

func (h *MediaHandler) Delete(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	claims := middleware.GetClaims(c)
	var key string
	var uploaderID int64
	err := h.DB.QueryRow("SELECT storage_key, uploader_id FROM media WHERE id=?", id).Scan(&key, &uploaderID)
	if err != nil {
		writeNotFound(c, "not found")
		return
	}
	if claims.Role != model.RoleAdmin && uploaderID != claims.UserID {
		writeForbidden(c, "not allowed")
		return
	}
	h.Storage.Delete(c.Request.Context(), key)
	h.DB.Exec("DELETE FROM media WHERE id=?", id)
	writeJSON(c, 200, gin.H{"message": "deleted"})
}

func (h *MediaHandler) ServeMedia(c *gin.Context) {
	key := strings.TrimPrefix(c.Param("filepath"), "/")
	if key == "" {
		c.Status(404)
		return
	}
	reader, err := h.Storage.Get(c.Request.Context(), key)
	if err != nil {
		c.Status(404)
		return
	}
	defer reader.Close()

	if ct := mime.TypeByExtension(filepath.Ext(key)); ct != "" {
		c.Header("Content-Type", ct)
	}
	c.Header("Cache-Control", "public, max-age=31536000")
	_, _ = io.Copy(c.Writer, reader)
}
