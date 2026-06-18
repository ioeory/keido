package handler

import (
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/keido/keido/api/internal/config"
	"github.com/keido/keido/api/internal/middleware"
	"github.com/keido/keido/api/internal/model"
)

type PostHandler struct {
	DB  *sql.DB
	Cfg *config.Config
}

func (h *PostHandler) ListPublic(c *gin.Context) {
	page, _ := strconv.Atoi(c.Query("page"))
	if page < 1 {
		page = 1
	}
	size, _ := strconv.Atoi(c.Query("size"))
	if size < 1 || size > 50 {
		size = 20
	}
	postType := c.Query("type")
	tag := c.Query("tag")
	author := c.Query("author")

	offset := (page - 1) * size
	where := "WHERE status='published' AND visibility='public'"
	args := []interface{}{}
	if postType != "" {
		where += " AND type=?"
		args = append(args, postType)
	}
	if tag != "" {
		where += " AND tags LIKE ?"
		args = append(args, fmt.Sprintf("%%%s%%", tag))
	}
	if author != "" {
		where += " AND author_id IN (SELECT id FROM users WHERE username=?)"
		args = append(args, author)
	}

	var total int64
	h.DB.QueryRow("SELECT COUNT(*) FROM posts "+where, args...).Scan(&total)

	query := fmt.Sprintf(`SELECT id, type, title, slug, excerpt, cover_image, tags, created_at, published_at
		FROM posts %s ORDER BY published_at DESC LIMIT ? OFFSET ?`, where)
	args = append(args, size, offset)
	rows, err := h.DB.Query(query, args...)
	if err != nil {
		writeInternal(c, "query error")
		return
	}
	defer rows.Close()

	posts := []model.Post{}
	for rows.Next() {
		var p model.Post
		var tagsStr string
		rows.Scan(&p.ID, &p.Type, &p.Title, &p.Slug, &p.Excerpt, &p.CoverImage, &tagsStr, &p.CreatedAt, &p.PublishedAt)
		p.Tags = json.RawMessage(tagsStr)
		posts = append(posts, p)
	}
	writeJSON(c, 200, model.PostListResponse{
		Posts: posts, Total: total, Page: page,
		TotalPages: int(math.Ceil(float64(total) / float64(size))),
	})
}

func (h *PostHandler) GetBySlug(c *gin.Context) {
	slug := c.Param("slug")
	var p model.Post
	var pwN sql.NullString
	var tagsStr string
	err := h.DB.QueryRow(
		`SELECT id, type, title, slug, body, excerpt, cover_image, author_id,
		        status, visibility, password_hash, tags, created_at, updated_at, published_at
		 FROM posts WHERE slug=?`, slug,
	).Scan(&p.ID, &p.Type, &p.Title, &p.Slug, &p.Body, &p.Excerpt, &p.CoverImage,
		&p.AuthorID, &p.Status, &p.Visibility, &pwN, &tagsStr,
		&p.CreatedAt, &p.UpdatedAt, &p.PublishedAt)
	p.PasswordHash = pwN.String
	p.Tags = json.RawMessage(tagsStr)
	if err == sql.ErrNoRows {
		writeNotFound(c, "not found")
		return
	}
	if err != nil {
		writeInternal(c, err.Error())
		return
	}
	if p.Status != "published" {
		claims := middleware.GetClaims(c)
		if claims == nil || (claims.Role != model.RoleAdmin && claims.UserID != p.AuthorID) {
			writeNotFound(c, "not found")
			return
		}
	}

	switch p.Visibility {
	case "public":
		writeJSON(c, 200, p)
	case "login":
		if middleware.GetClaims(c) == nil {
			c.Header("X-Visibility", "login")
			writeError(c, 403, "FORBIDDEN", "login required")
			return
		}
		writeJSON(c, 200, p)
	case "password":
		cookie, err := c.Cookie(fmt.Sprintf("unlock_%d", p.ID))
		if err == nil && h.validateUnlockToken(p.ID, p.PasswordHash, cookie) {
			writeJSON(c, 200, p)
			return
		}
		c.Header("X-Visibility", "password")
		writeError(c, 403, "FORBIDDEN", "password required")
	default:
		writeJSON(c, 200, p)
	}
}

func (h *PostHandler) Unlock(c *gin.Context) {
	slug := c.Param("slug")
	var req struct {
		Password string `json:"password"`
	}
	c.ShouldBindJSON(&req)

	var p model.Post
	err := h.DB.QueryRow("SELECT id, visibility, password_hash FROM posts WHERE slug=?", slug).
		Scan(&p.ID, &p.Visibility, &p.PasswordHash)
	if err != nil {
		writeNotFound(c, "not found")
		return
	}
	if p.Visibility != "password" {
		writeBadRequest(c, "post is not password-protected")
		return
	}
	if !model.CheckPassword(p.PasswordHash, req.Password) {
		writeForbidden(c, "wrong password")
		return
	}
	token := h.makeUnlockToken(p.ID, p.PasswordHash)
	secure := c.Request.TLS != nil || strings.HasPrefix(c.GetHeader("X-Forwarded-Proto"), "https")
	c.SetCookie(fmt.Sprintf("unlock_%d", p.ID), token, 86400, "/", "", secure, true)
	writeJSON(c, 200, gin.H{"message": "unlocked"})
}

func (h *PostHandler) scanPost(row *sql.Row) (model.Post, error) {
	var p model.Post
	var pwN sql.NullString
	var tagsStr string
	err := row.Scan(&p.ID, &p.Type, &p.Title, &p.Slug, &p.Body, &p.Excerpt, &p.CoverImage,
		&p.AuthorID, &p.Status, &p.Visibility, &pwN, &tagsStr,
		&p.CreatedAt, &p.UpdatedAt, &p.PublishedAt)
	p.PasswordHash = pwN.String
	p.Tags = json.RawMessage(tagsStr)
	return p, err
}

func (h *PostHandler) Get(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	p, err := h.scanPost(h.DB.QueryRow(
		`SELECT id, type, title, slug, body, excerpt, cover_image, author_id,
		        status, visibility, password_hash, tags, created_at, updated_at, published_at
		 FROM posts WHERE id=?`, id,
	))
	if err != nil {
		writeNotFound(c, "not found")
		return
	}
	writeJSON(c, 200, p)
}

func (h *PostHandler) List(c *gin.Context) {
	claims := middleware.GetClaims(c)
	query := `SELECT id, type, title, slug, status, visibility, author_id, created_at, updated_at, published_at FROM posts`
	args := []interface{}{}
	if claims.Role != model.RoleAdmin {
		query += " WHERE author_id=?"
		args = append(args, claims.UserID)
	}
	query += " ORDER BY updated_at DESC"
	rows, err := h.DB.Query(query, args...)
	if err != nil {
		writeInternal(c, "query error")
		return
	}
	defer rows.Close()
	posts := []model.Post{}
	for rows.Next() {
		var p model.Post
		rows.Scan(&p.ID, &p.Type, &p.Title, &p.Slug, &p.Status, &p.Visibility, &p.AuthorID, &p.CreatedAt, &p.UpdatedAt, &p.PublishedAt)
		posts = append(posts, p)
	}
	writeJSON(c, 200, posts)
}

func (h *PostHandler) Create(c *gin.Context) {
	claims := middleware.GetClaims(c)
	var input model.PostInput
	if err := c.ShouldBindJSON(&input); err != nil {
		writeBadRequest(c, "invalid json")
		return
	}
	if input.Type == "" {
		input.Type = "article"
	}
	if input.Type == "article" && input.Title == "" {
		writeBadRequest(c, "title required")
		return
	}
	if input.Slug == "" {
		base := input.Title
		if base == "" {
			base = "meme"
		}
		input.Slug = slugify(base) + "-" + strconv.FormatInt(time.Now().Unix(), 10)
	}
	if input.Status == "" {
		input.Status = "draft"
	}
	if input.Visibility == "" {
		input.Visibility = "public"
	}
	if input.Tags == nil {
		input.Tags = json.RawMessage("[]")
	}

	var passwordHash string
	if input.Password != "" {
		hash, _ := model.HashPassword(input.Password)
		passwordHash = hash
	}
	var publishedAt *string
	if input.Status == "published" {
		now := time.Now().UTC().Format(time.RFC3339)
		publishedAt = &now
	}

	result, err := h.DB.Exec(
		`INSERT INTO posts (type, title, slug, body, excerpt, cover_image, author_id, status, visibility, password_hash, tags, published_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		input.Type, input.Title, input.Slug, input.Body, input.Excerpt, input.CoverImage,
		claims.UserID, input.Status, input.Visibility, passwordHash, string(input.Tags), publishedAt,
	)
	if err != nil {
		writeInternal(c, err.Error())
		return
	}
	id, _ := result.LastInsertId()
	writeJSON(c, 201, gin.H{"id": id})
}

func (h *PostHandler) Update(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	claims := middleware.GetClaims(c)
	if !h.canEditPost(claims, id) {
		writeForbidden(c, "not allowed")
		return
	}

	var input model.PostInput
	if err := c.ShouldBindJSON(&input); err != nil {
		writeBadRequest(c, "invalid json")
		return
	}
	var passwordHash sql.NullString
	if input.Password != "" {
		hash, _ := model.HashPassword(input.Password)
		passwordHash = sql.NullString{String: hash, Valid: true}
	}
	var publishedAt sql.NullString
	var existingPublishedAt sql.NullString
	h.DB.QueryRow("SELECT published_at FROM posts WHERE id=?", id).Scan(&existingPublishedAt)
	if input.Status == "published" && !existingPublishedAt.Valid {
		now := time.Now().UTC().Format(time.RFC3339)
		publishedAt = sql.NullString{String: now, Valid: true}
	}

	query := `UPDATE posts SET type=?, title=?, slug=?, body=?, excerpt=?, cover_image=?, status=?, visibility=?, tags=?, updated_at=datetime('now')`
	args := []interface{}{input.Type, input.Title, input.Slug, input.Body, input.Excerpt, input.CoverImage, input.Status, input.Visibility, string(input.Tags)}
	if passwordHash.Valid {
		query += ", password_hash=?"
		args = append(args, passwordHash.String)
	}
	if publishedAt.Valid {
		query += ", published_at=?"
		args = append(args, publishedAt.String)
	}
	query += " WHERE id=?"
	args = append(args, id)
	if _, err := h.DB.Exec(query, args...); err != nil {
		writeInternal(c, err.Error())
		return
	}
	writeJSON(c, 200, gin.H{"message": "updated"})
}

func (h *PostHandler) Delete(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	claims := middleware.GetClaims(c)
	if !h.canEditPost(claims, id) {
		writeForbidden(c, "not allowed")
		return
	}
	h.DB.Exec("DELETE FROM posts WHERE id=?", id)
	writeJSON(c, 200, gin.H{"message": "deleted"})
}

func (h *PostHandler) canEditPost(claims *model.Claims, postID int64) bool {
	if claims.Role == model.RoleAdmin {
		return true
	}
	var authorID int64
	err := h.DB.QueryRow("SELECT author_id FROM posts WHERE id=?", postID).Scan(&authorID)
	return err == nil && authorID == claims.UserID
}

func (h *PostHandler) makeUnlockToken(postID int64, passwordHash string) string {
	expiry := time.Now().Add(24 * time.Hour).Unix()
	msg := fmt.Sprintf("%d:%s:%d", postID, passwordHash, expiry)
	mac := hmac.New(sha256.New, h.Cfg.JWTSecret)
	mac.Write([]byte(msg))
	return fmt.Sprintf("%s.%d", hex.EncodeToString(mac.Sum(nil)), expiry)
}

func (h *PostHandler) validateUnlockToken(postID int64, passwordHash, token string) bool {
	parts := strings.SplitN(token, ".", 2)
	if len(parts) != 2 {
		return false
	}
	expiry, _ := strconv.ParseInt(parts[1], 10, 64)
	if time.Now().Unix() > expiry {
		return false
	}
	msg := fmt.Sprintf("%d:%s:%d", postID, passwordHash, expiry)
	mac := hmac.New(sha256.New, h.Cfg.JWTSecret)
	mac.Write([]byte(msg))
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(parts[0]), []byte(expected))
}
