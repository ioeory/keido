package handler

import (
	"database/sql"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/keido/keido/api/internal/middleware"
	"github.com/keido/keido/api/internal/model"
)

type TaskHandler struct {
	DB *sql.DB
}

type Task struct {
	ID          int64   `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Status      string  `json:"status"`
	Priority    string  `json:"priority"`
	OwnerID     int64   `json:"owner_id"`
	PostID      *int64  `json:"post_id"`
	DueDate     *string `json:"due_date"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

func (h *TaskHandler) List(c *gin.Context) {
	claims := middleware.GetClaims(c)
	query := `SELECT id, title, description, status, priority, owner_id, post_id, due_date, created_at, updated_at FROM tasks`
	args := []interface{}{}
	if claims.Role != model.RoleAdmin {
		query += " WHERE owner_id=?"
		args = append(args, claims.UserID)
	}
	query += " ORDER BY created_at DESC"
	rows, err := h.DB.Query(query, args...)
	if err != nil {
		writeInternal(c, "query error")
		return
	}
	defer rows.Close()
	var tasks []Task
	for rows.Next() {
		var t Task
		rows.Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.Priority, &t.OwnerID, &t.PostID, &t.DueDate, &t.CreatedAt, &t.UpdatedAt)
		tasks = append(tasks, t)
	}
	writeJSON(c, 200, tasks)
}

func (h *TaskHandler) Get(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	claims := middleware.GetClaims(c)
	var t Task
	err := h.DB.QueryRow(
		`SELECT id, title, description, status, priority, owner_id, post_id, due_date, created_at, updated_at FROM tasks WHERE id=?`, id,
	).Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.Priority, &t.OwnerID, &t.PostID, &t.DueDate, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		writeNotFound(c, "not found")
		return
	}
	if claims.Role != model.RoleAdmin && t.OwnerID != claims.UserID {
		writeForbidden(c, "not allowed")
		return
	}
	writeJSON(c, 200, t)
}

func (h *TaskHandler) Create(c *gin.Context) {
	claims := middleware.GetClaims(c)
	var t Task
	if err := c.ShouldBindJSON(&t); err != nil {
		writeBadRequest(c, "invalid json")
		return
	}
	if t.Title == "" {
		writeBadRequest(c, "title required")
		return
	}
	if t.Status == "" {
		t.Status = "todo"
	}
	if t.Priority == "" {
		t.Priority = "medium"
	}
	ownerID := claims.UserID
	if claims.Role == model.RoleAdmin && t.OwnerID > 0 {
		ownerID = t.OwnerID
	}

	result, err := h.DB.Exec(
		"INSERT INTO tasks (title, description, status, priority, owner_id, post_id, due_date) VALUES (?, ?, ?, ?, ?, ?, ?)",
		t.Title, t.Description, t.Status, t.Priority, ownerID, t.PostID, t.DueDate,
	)
	if err != nil {
		writeInternal(c, err.Error())
		return
	}
	id, _ := result.LastInsertId()
	writeJSON(c, 201, gin.H{"id": id})
}

func (h *TaskHandler) Update(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	claims := middleware.GetClaims(c)
	if !h.canEditTask(claims, id) {
		writeForbidden(c, "not allowed")
		return
	}

	var t Task
	if err := c.ShouldBindJSON(&t); err != nil {
		writeBadRequest(c, "invalid json")
		return
	}
	ownerID := claims.UserID
	if claims.Role == model.RoleAdmin && t.OwnerID > 0 {
		ownerID = t.OwnerID
	}
	_, err := h.DB.Exec(
		"UPDATE tasks SET title=?, description=?, status=?, priority=?, owner_id=?, post_id=?, due_date=?, updated_at=datetime('now') WHERE id=?",
		t.Title, t.Description, t.Status, t.Priority, ownerID, t.PostID, t.DueDate, id,
	)
	if err != nil {
		writeInternal(c, err.Error())
		return
	}
	writeJSON(c, 200, gin.H{"message": "updated"})
}

func (h *TaskHandler) Delete(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	claims := middleware.GetClaims(c)
	if !h.canEditTask(claims, id) {
		writeForbidden(c, "not allowed")
		return
	}
	h.DB.Exec("DELETE FROM tasks WHERE id=?", id)
	writeJSON(c, 200, gin.H{"message": "deleted"})
}

func (h *TaskHandler) canEditTask(claims *model.Claims, taskID int64) bool {
	if claims.Role == model.RoleAdmin {
		return true
	}
	var ownerID int64
	err := h.DB.QueryRow("SELECT owner_id FROM tasks WHERE id=?", taskID).Scan(&ownerID)
	return err == nil && ownerID == claims.UserID
}
