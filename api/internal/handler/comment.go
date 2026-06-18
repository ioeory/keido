package handler

import (
	"database/sql"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/keido/keido/api/internal/config"
	"github.com/keido/keido/api/internal/middleware"
)

type CommentHandler struct {
	DB  *sql.DB
	Cfg *config.Config
}

type Comment struct {
	ID           int64      `json:"id"`
	PostID       int64      `json:"post_id"`
	ParentID     *int64     `json:"parent_id"`
	AuthorName   string     `json:"author_name"`
	AuthorUserID *int64     `json:"author_user_id"`
	Body         string     `json:"body"`
	IsApproved   bool       `json:"is_approved"`
	CreatedAt    string     `json:"created_at"`
	Children     []*Comment `json:"children,omitempty"`
}

func (h *CommentHandler) List(c *gin.Context) {
	postID, _ := strconv.ParseInt(c.Query("post_id"), 10, 64)
	rows, err := h.DB.Query(
		`SELECT id, post_id, parent_id, author_name, author_user_id, body, is_approved, created_at
		 FROM comments WHERE post_id=? AND is_approved=1 ORDER BY created_at ASC`, postID)
	if err != nil {
		writeInternal(c, "query error")
		return
	}
	defer rows.Close()

	var all []Comment
	for rows.Next() {
		var cm Comment
		var isApproved int
		rows.Scan(&cm.ID, &cm.PostID, &cm.ParentID, &cm.AuthorName, &cm.AuthorUserID, &cm.Body, &isApproved, &cm.CreatedAt)
		cm.IsApproved = isApproved == 1
		all = append(all, cm)
	}
	writeJSON(c, 200, buildCommentTree(all))
}

func buildCommentTree(comments []Comment) []*Comment {
	byID := make(map[int64]*Comment)
	var roots []*Comment
	for i := range comments {
		cm := &comments[i]
		cm.Children = []*Comment{}
		byID[cm.ID] = cm
	}
	for _, cm := range byID {
		if cm.ParentID != nil {
			if parent, ok := byID[*cm.ParentID]; ok {
				parent.Children = append(parent.Children, cm)
			}
		} else {
			roots = append(roots, cm)
		}
	}
	return roots
}

func (h *CommentHandler) Create(c *gin.Context) {
	var req struct {
		PostID      int64  `json:"post_id"`
		ParentID    *int64 `json:"parent_id"`
		AuthorName  string `json:"author_name"`
		AuthorEmail string `json:"author_email"`
		Body        string `json:"body"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBadRequest(c, "invalid json")
		return
	}
	if req.Body == "" {
		writeBadRequest(c, "body required")
		return
	}

	claims := middleware.GetClaims(c)
	isApproved := 0
	var authorName string
	var authorUserID *int64

	if claims != nil {
		authorName = claims.Username
		authorUserID = &claims.UserID
		isApproved = 1
	} else {
		authorName = req.AuthorName
		if authorName == "" {
			authorName = "Anonymous"
		}
		if !boolSetting(h.DB, "guest_comment_moderation", true) {
			isApproved = 1
		}
	}

	result, err := h.DB.Exec(
		`INSERT INTO comments (post_id, parent_id, author_name, author_email, author_user_id, body, is_approved)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		req.PostID, req.ParentID, authorName, req.AuthorEmail, authorUserID, req.Body, isApproved,
	)
	if err != nil {
		writeInternal(c, err.Error())
		return
	}
	id, _ := result.LastInsertId()
	writeJSON(c, 201, gin.H{"id": id, "is_approved": isApproved == 1})
}

func (h *CommentHandler) AdminList(c *gin.Context) {
	status := c.Query("status")
	query := "SELECT id, post_id, parent_id, author_name, author_user_id, body, is_approved, created_at FROM comments"
	if status == "pending" {
		query += " WHERE is_approved=0"
	}
	query += " ORDER BY created_at DESC LIMIT 100"
	rows, _ := h.DB.Query(query)
	defer rows.Close()
	var comments []Comment
	for rows.Next() {
		var cm Comment
		var isApproved int
		rows.Scan(&cm.ID, &cm.PostID, &cm.ParentID, &cm.AuthorName, &cm.AuthorUserID, &cm.Body, &isApproved, &cm.CreatedAt)
		cm.IsApproved = isApproved == 1
		comments = append(comments, cm)
	}
	writeJSON(c, 200, comments)
}

func (h *CommentHandler) AdminApprove(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	h.DB.Exec("UPDATE comments SET is_approved=1 WHERE id=?", id)
	writeJSON(c, 200, gin.H{"message": "approved"})
}

func (h *CommentHandler) AdminDelete(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	h.DB.Exec("DELETE FROM comments WHERE id=?", id)
	writeJSON(c, 200, gin.H{"message": "deleted"})
}
