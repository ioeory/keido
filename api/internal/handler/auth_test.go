package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/keido/keido/api/internal/config"
	"github.com/keido/keido/api/internal/db"
	"github.com/keido/keido/api/internal/middleware"
	"github.com/keido/keido/api/internal/model"
)

func setupAuthHandler(t *testing.T) (*AuthHandler, *gin.Engine) {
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
	cfg := &config.Config{JWTSecret: []byte("test-secret")}
	h := &AuthHandler{DB: database, Cfg: cfg}
	r := gin.New()
	r.Use(middleware.Auth(cfg))
	r.POST("/auth/register", h.Register)
	r.POST("/auth/login", h.Login)
	r.GET("/auth/me", middleware.RequireLogin(), h.Me)
	return h, r
}

func TestRegisterBootstrapAdmin(t *testing.T) {
	_, r := setupAuthHandler(t)

	body := `{"username":"alice","password":"Pass1234","display_name":"Alice"}`
	req := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("register: expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp map[string]interface{}
	json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp["role"] != model.RoleAdmin {
		t.Errorf("expected admin role, got %v", resp["role"])
	}
}

func TestRegisterAndLogin(t *testing.T) {
	_, r := setupAuthHandler(t)

	body := `{"username":"alice","password":"Pass1234","display_name":"Alice"}`
	req := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("register: expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	body = `{"username":"alice","password":"Pass1234"}`
	req = httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("login: expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var loginResp map[string]interface{}
	json.Unmarshal(rec.Body.Bytes(), &loginResp)
	user := loginResp["user"].(map[string]interface{})
	if user["username"] != "alice" {
		t.Errorf("expected alice, got %v", user["username"])
	}
	if user["role"] != model.RoleAdmin {
		t.Errorf("expected admin, got %v", user["role"])
	}

	req = httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	for _, c := range rec.Result().Cookies() {
		req.AddCookie(c)
	}
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("me: expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestRegisterDuplicate(t *testing.T) {
	_, r := setupAuthHandler(t)
	body := `{"username":"alice","password":"Pass1234"}`
	req := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(httptest.NewRecorder(), req)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(body)))
	if rec.Code != http.StatusConflict {
		t.Errorf("expected 409, got %d", rec.Code)
	}
}

func TestOpenRegisterMember(t *testing.T) {
	h, r := setupAuthHandler(t)
	// First user is admin
	h.DB.Exec("INSERT INTO users (username, password_hash, display_name, role) VALUES ('admin', 'x', 'Admin', 'admin')")

	body := `{"username":"bob","password":"Pass1234","display_name":"Bob"}`
	req := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("register: expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp map[string]interface{}
	json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp["role"] != model.RoleMember {
		t.Errorf("expected member, got %v", resp["role"])
	}
}
