package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/keido/keido/api/internal/config"
	"github.com/keido/keido/api/internal/db"
)

func setupPostHandler(t *testing.T) (*PostHandler, *gin.Engine) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	dsn := "file:" + t.TempDir() + "/test.db?_journal_mode=WAL"
	database, err := db.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	if err := db.Migrate(database); err != nil {
		t.Fatal(err)
	}

	res, err := database.Exec(
		`INSERT INTO users (username, password_hash, display_name, role) VALUES ('alice', 'hash', 'Alice', 'author')`,
	)
	if err != nil {
		t.Fatal(err)
	}
	authorID, err := res.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}

	_, err = database.Exec(
		`INSERT INTO posts (type, title, slug, body, author_id, status, visibility, tags, published_at)
		 VALUES ('meme', '', 'quick-thought', 'a short note', ?, 'published', 'public', '[]', datetime('now'))`,
		authorID,
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = database.Exec(
		`INSERT INTO posts (type, title, slug, body, author_id, status, visibility, tags, published_at)
		 VALUES ('article', 'Long read', 'long-read', 'full markdown body', ?, 'published', 'public', '[]', datetime('now'))`,
		authorID,
	)
	if err != nil {
		t.Fatal(err)
	}

	h := &PostHandler{DB: database, Cfg: &config.Config{}}
	r := gin.New()
	r.GET("/posts", h.ListPublic)
	return h, r
}

func TestListPublicMemeIncludesBody(t *testing.T) {
	_, r := setupPostHandler(t)

	req := httptest.NewRequest(http.MethodGet, "/posts?type=meme", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list: expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Posts []struct {
			Type string `json:"type"`
			Body string `json:"body"`
		} `json:"posts"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Posts) != 1 {
		t.Fatalf("expected 1 meme, got %d", len(resp.Posts))
	}
	if resp.Posts[0].Body != "a short note" {
		t.Errorf("expected meme body in list response, got %q", resp.Posts[0].Body)
	}
}

func TestListPublicArticleOmitsBody(t *testing.T) {
	_, r := setupPostHandler(t)

	req := httptest.NewRequest(http.MethodGet, "/posts?type=article", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list: expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Posts []struct {
			Type string `json:"type"`
			Body string `json:"body"`
		} `json:"posts"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Posts) != 1 {
		t.Fatalf("expected 1 article, got %d", len(resp.Posts))
	}
	if resp.Posts[0].Body != "" {
		t.Errorf("expected empty article body in list response, got %q", resp.Posts[0].Body)
	}
}

func TestListPublicPagination(t *testing.T) {
	h, r := setupPostHandler(t)

	var authorID int64
	if err := h.DB.QueryRow(`SELECT id FROM users WHERE username='alice'`).Scan(&authorID); err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 25; i++ {
		slug := fmt.Sprintf("meme-extra-%d", i)
		_, err := h.DB.Exec(
			`INSERT INTO posts (type, title, slug, body, author_id, status, visibility, tags, published_at)
			 VALUES ('meme', '', ?, ?, ?, 'published', 'public', '[]', datetime('now'))`,
			slug, "note", authorID,
		)
		if err != nil {
			t.Fatal(err)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/posts?type=meme&page=1&size=20", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("page 1: expected 200, got %d", rec.Code)
	}

	var page1 struct {
		Posts []struct {
			Slug string `json:"slug"`
		} `json:"posts"`
		Total int `json:"total"`
		Page  int `json:"page"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &page1); err != nil {
		t.Fatal(err)
	}
	if len(page1.Posts) != 20 {
		t.Errorf("page 1: expected 20 posts, got %d", len(page1.Posts))
	}
	if page1.Total < 26 {
		t.Errorf("expected total >= 26, got %d", page1.Total)
	}

	req = httptest.NewRequest(http.MethodGet, "/posts?type=meme&page=2&size=20", nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	var page2 struct {
		Posts []struct {
			Slug string `json:"slug"`
		} `json:"posts"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &page2); err != nil {
		t.Fatal(err)
	}
	if len(page2.Posts) < 6 {
		t.Errorf("page 2: expected at least 6 posts, got %d", len(page2.Posts))
	}
}
