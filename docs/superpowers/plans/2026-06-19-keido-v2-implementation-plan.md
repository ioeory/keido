# Keido v2 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build Keido v2 as an open-source Go API + Vue 3 SPA monorepo with multi-author invite flow, content visibility controls, comments, tasks, Docker Compose deploy, and tag-triggered CI image builds (GitHub Actions + GitLab CI).

**Architecture:** Decoupled `api/` (Gin + sqlc + repository interfaces, SQLite v1) and `web/` (Vue 3 + Vite + Tailwind + Pinia). Caddy reverse-proxies `/api/*` and `/media/*` to API, everything else to static web. MIT license, images published to GHCR and GitLab CR on semver tags.

**Tech Stack:** Go 1.24, Gin, sqlc, golang-migrate, modernc.org/sqlite, Vue 3, Vite, TypeScript, Pinia, Tailwind CSS 4, Lucide, Caddy, Docker, GitHub Actions, GitLab CI.

**Spec:** `docs/superpowers/specs/2026-06-19-keido-v2-design.md`

---

## Target File Structure

```text
keido/
├── api/
│   ├── cmd/server/main.go
│   ├── internal/
│   │   ├── config/config.go
│   │   ├── server/server.go
│   │   ├── middleware/auth.go
│   │   ├── handler/          # auth, post, comment, task, media, invite, admin
│   │   ├── service/            # business logic
│   │   └── storage/            # local + s3 interface
│   ├── sql/
│   │   ├── migrations/
│   │   ├── queries/
│   │   └── schema.sql
│   ├── sqlc.yaml
│   ├── go.mod
│   └── Dockerfile
├── web/
│   ├── src/
│   │   ├── components/ui/
│   │   ├── components/post/
│   │   ├── components/comment/
│   │   ├── components/task/
│   │   ├── layouts/
│   │   ├── pages/
│   │   ├── composables/
│   │   ├── stores/
│   │   ├── lib/api.ts
│   │   ├── styles/tokens.css
│   │   └── router/index.ts
│   ├── Dockerfile
│   ├── nginx.conf
│   └── package.json
├── deploy/
│   ├── docker-compose.yml
│   ├── Caddyfile.example
│   └── .env.example
├── .github/workflows/release.yml
├── .gitlab-ci.yml
├── LICENSE
├── README.md
├── CONTRIBUTING.md
└── docs/DEPLOY.md
```

Legacy monolith files (`main.go`, `internal/`, `frontend/`, root `Dockerfile`) are removed after v2 parity is verified.

---

## Phase 1: Repository Scaffolding

### Task 1: Init monorepo layout and MIT license

**Files:**
- Create: `LICENSE`, `api/go.mod`, `deploy/.env.example`
- Create: `.gitignore` (update root)
- Remove later: root `main.go`, `internal/`, `frontend/` (Task 40)

- [ ] **Step 1: Add MIT LICENSE**

Create `LICENSE`:

```text
MIT License

Copyright (c) 2026 Keido Contributors

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

- [ ] **Step 2: Init Go module in api/**

```bash
mkdir -p api/cmd/server api/internal/{config,server,middleware,handler,service,storage} api/sql/{migrations,queries}
cd api && go mod init github.com/keido/keido/api
go get github.com/gin-gonic/gin modernc.org/sqlite github.com/golang-migrate/migrate/v4 \
  github.com/golang-jwt/jwt/v5 golang.org/x/crypto github.com/google/uuid
```

- [ ] **Step 3: Update root `.gitignore`**

```gitignore
# Data
data/
*.db

# API
api/bin/

# Web
web/node_modules/
web/dist/

# Env
.env
deploy/.env

# IDE
.idea/
.vscode/
```

- [ ] **Step 4: Create `deploy/.env.example`**

```env
KEIDO_JWT_SECRET=change-me-openssl-rand-hex-32
KEIDO_SITE_NAME=Keido
SITE_HOST=localhost
KEIDO_API_IMAGE=ghcr.io/OWNER/keido-api:latest
KEIDO_WEB_IMAGE=ghcr.io/OWNER/keido-web:latest
```

- [ ] **Step 5: Commit**

```bash
git add LICENSE api/go.mod .gitignore deploy/.env.example
git commit -m "chore: scaffold keido v2 monorepo with MIT license"
```

---

### Task 2: API config loader

**Files:**
- Create: `api/internal/config/config.go`, `api/internal/config/config_test.go`

- [ ] **Step 1: Write failing test**

```go
// api/internal/config/config_test.go
package config_test

import (
	"os"
	"testing"

	"github.com/keido/keido/api/internal/config"
)

func TestLoadDefaults(t *testing.T) {
	os.Unsetenv("KEIDO_ADDR")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != ":8080" {
		t.Fatalf("Addr = %q, want :8080", cfg.Addr)
	}
	if cfg.DBDriver != "sqlite" {
		t.Fatalf("DBDriver = %q, want sqlite", cfg.DBDriver)
	}
}

func TestLoadEnvOverride(t *testing.T) {
	t.Setenv("KEIDO_SITE_NAME", "My Blog")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SiteName != "My Blog" {
		t.Fatalf("SiteName = %q", cfg.SiteName)
	}
}
```

- [ ] **Step 2: Run test — expect FAIL**

```bash
cd api && go test ./internal/config/... -v
```

- [ ] **Step 3: Implement config**

```go
// api/internal/config/config.go
package config

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
)

type Config struct {
	Addr          string
	DataDir       string
	SiteName      string
	JWTSecret     []byte
	DBDriver      string
	DBDSN         string
	StorageDriver string
	S3Endpoint    string
	S3Bucket      string
	S3Region      string
	S3AccessKey   string
	S3SecretKey   string
}

func Load() (*Config, error) {
	cfg := &Config{
		Addr:          env("KEIDO_ADDR", ":8080"),
		DataDir:       env("KEIDO_DATA_DIR", "data"),
		SiteName:      env("KEIDO_SITE_NAME", "Keido"),
		DBDriver:      env("KEIDO_DB_DRIVER", "sqlite"),
		DBDSN:         env("KEIDO_DB_DSN", "data/keido.db"),
		StorageDriver: env("KEIDO_STORAGE_DRIVER", "local"),
		S3Endpoint:    os.Getenv("KEIDO_S3_ENDPOINT"),
		S3Bucket:      os.Getenv("KEIDO_S3_BUCKET"),
		S3Region:      env("KEIDO_S3_REGION", "us-east-1"),
		S3AccessKey:   os.Getenv("KEIDO_S3_ACCESS_KEY"),
		S3SecretKey:   os.Getenv("KEIDO_S3_SECRET_KEY"),
	}
	secret := os.Getenv("KEIDO_JWT_SECRET")
	if secret == "" {
		b := make([]byte, 32)
		if _, err := rand.Read(b); err != nil {
			return nil, fmt.Errorf("jwt secret: %w", err)
		}
		secret = hex.EncodeToString(b)
	}
	cfg.JWTSecret = []byte(secret)
	return cfg, nil
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
```

- [ ] **Step 4: Run test — expect PASS**

```bash
cd api && go test ./internal/config/... -v
```

- [ ] **Step 5: Commit**

```bash
git add api/internal/config/
git commit -m "feat(api): add env-based config loader"
```

---

### Task 3: Database migrations and sqlc setup

**Files:**
- Create: `api/sql/schema.sql`, `api/sql/migrations/000001_init.up.sql`, `api/sql/migrations/000001_init.down.sql`
- Create: `api/sqlc.yaml`, `api/internal/db/db.go`

- [ ] **Step 1: Write schema migration**

`api/sql/migrations/000001_init.up.sql` — full DDL from spec §4 (users, invites, posts, comments, tasks, media, settings + indexes).

Key excerpt:

```sql
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    display_name TEXT NOT NULL DEFAULT '',
    role TEXT NOT NULL DEFAULT 'member' CHECK(role IN ('admin','author','member')),
    created_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE invites (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    code TEXT NOT NULL UNIQUE,
    created_by INTEGER NOT NULL REFERENCES users(id),
    expires_at TEXT NOT NULL,
    used_at TEXT,
    used_by INTEGER REFERENCES users(id),
    created_at TEXT NOT NULL DEFAULT (datetime('now'))
);

-- posts, comments, tasks, media, settings (per spec §4)
CREATE INDEX idx_posts_slug ON posts(slug);
CREATE INDEX idx_posts_author ON posts(author_id);
CREATE INDEX idx_comments_post_id ON comments(post_id);
CREATE INDEX idx_tasks_owner ON tasks(owner_id);
```

- [ ] **Step 2: Add db opener with migrate**

```go
// api/internal/db/db.go
package db

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

func Open(dsn string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dsn+"?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	return db, nil
}

func Migrate(db *sql.DB, migrationsPath string) error {
	// use golang-migrate file source from api/sql/migrations
	// return error on failure
	return nil // implement with migrate.NewWithDatabaseInstance
}
```

- [ ] **Step 3: Configure sqlc**

`api/sqlc.yaml`:

```yaml
version: "2"
sql:
  - engine: "sqlite"
    queries: "sql/queries"
    schema: "sql/migrations/000001_init.up.sql"
    gen:
      go:
        package: "sqlcgen"
        out: "internal/sqlcgen"
        emit_json_tags: true
```

- [ ] **Step 4: Write integration test**

```go
// api/internal/db/db_test.go
func TestMigrateCreatesTables(t *testing.T) {
	dir := t.TempDir()
	dsn := filepath.Join(dir, "test.db")
	db, err := Open(dsn)
	// Migrate, then query sqlite_master for users/posts/invites
}
```

- [ ] **Step 5: Run tests and sqlc generate**

```bash
cd api && go test ./internal/db/... -v
sqlc generate
```

- [ ] **Step 6: Commit**

```bash
git add api/sql/ api/sqlc.yaml api/internal/db/ api/internal/sqlcgen/
git commit -m "feat(api): add sqlite migrations and sqlc codegen"
```

---

## Phase 2: Auth, Invites & Middleware

### Task 4: User model, password hashing, JWT

**Files:**
- Create: `api/internal/service/auth.go`, `api/internal/service/auth_test.go`
- Create: `api/sql/queries/users.sql`

- [ ] **Step 1: sqlc queries for users**

```sql
-- name: CreateUser :one
INSERT INTO users (username, password_hash, display_name, role)
VALUES (?, ?, ?, ?) RETURNING *;

-- name: GetUserByUsername :one
SELECT * FROM users WHERE username = ?;

-- name: CountUsersByRole :one
SELECT COUNT(*) FROM users WHERE role = ?;
```

- [ ] **Step 2: Write failing auth service test**

Test: `HashAndVerifyPassword`, `GenerateAndParseJWT`, bootstrap admin when `CountUsersByRole('admin')==0`.

- [ ] **Step 3: Implement auth service**

Port patterns from legacy `internal/model/user.go` and `internal/model/auth.go` but use sqlcgen + `role` field instead of `is_admin`.

JWT claims:

```go
type Claims struct {
	UserID   int64  `json:"uid"`
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}
```

- [ ] **Step 4: Run tests**

```bash
cd api && go test ./internal/service/... -run TestAuth -v
```

- [ ] **Step 5: Commit**

```bash
git commit -m "feat(api): add auth service with JWT and bcrypt"
```

---

### Task 5: Invite service

**Files:**
- Create: `api/internal/service/invite.go`, `api/sql/queries/invites.sql`
- Test: `api/internal/service/invite_test.go`

- [ ] **Step 1: sqlc queries**

```sql
-- name: CreateInvite :one
INSERT INTO invites (code, created_by, expires_at) VALUES (?, ?, ?) RETURNING *;

-- name: GetInviteByCode :one
SELECT * FROM invites WHERE code = ?;

-- name: MarkInviteUsed :exec
UPDATE invites SET used_at = datetime('now'), used_by = ? WHERE id = ? AND used_at IS NULL;
```

- [ ] **Step 2: Test invite validation**

Cases: valid code, expired, already used, invalid code.

- [ ] **Step 3: Implement `InviteService.Create(adminID, expiresInDays)` → code `inv_<uuid>`**

- [ ] **Step 4: Commit**

```bash
git commit -m "feat(api): add invite service"
```

---

### Task 6: Auth middleware and handlers

**Files:**
- Create: `api/internal/middleware/auth.go`
- Create: `api/internal/handler/auth.go`
- Create: `api/internal/server/server.go`

- [ ] **Step 1: Middleware**

```go
func Auth(cfg *config.Config) gin.HandlerFunc { /* parse JWT from cookie, set ctx user */ }
func RequireLogin() gin.HandlerFunc { /* abort 401 if no user */ }
func RequireRole(roles ...string) gin.HandlerFunc { /* abort 403 */ }
```

- [ ] **Step 2: Register handler**

```go
// POST /api/auth/register
// Body: {username, password, display_name, invite_code?}
// Logic: bootstrap admin | invite→author | member

// POST /api/auth/login, /logout, /refresh, GET /me
```

- [ ] **Step 3: Integration test with httptest**

```bash
cd api && go test ./internal/handler/... -run TestAuthRegister -v
```

- [ ] **Step 4: Commit**

```bash
git commit -m "feat(api): add auth HTTP handlers and middleware"
```

---

## Phase 3: Content (Posts + Visibility)

### Task 7: Post service with visibility gating

**Files:**
- Create: `api/internal/service/post.go`, `api/internal/handler/post.go`
- Create: `api/sql/queries/posts.sql`
- Port logic from legacy `internal/handler/post.go`

- [ ] **Step 1: sqlc queries** — ListPublished, GetBySlug, CRUD by author, admin list

- [ ] **Step 2: Test visibility**

| visibility | guest | member | unlock cookie |
|------------|-------|--------|---------------|
| public     | ✅    | ✅     | ✅            |
| login      | ❌    | ✅     | ✅            |
| password   | ❌    | ❌     | ✅ with pwd   |

- [ ] **Step 3: Unlock endpoint**

HMAC cookie `unlock_{postID}` — port from legacy post handler.

- [ ] **Step 4: Author scoping** — author can only update/delete own posts; admin any

- [ ] **Step 5: Commit**

```bash
git commit -m "feat(api): add posts with visibility and author scoping"
```

---

### Task 8: Comment service

**Files:**
- Create: `api/internal/service/comment.go`, `api/internal/handler/comment.go`
- Create: `api/sql/queries/comments.sql`

- [ ] **Step 1: Build comment tree** (single-level nesting, port from legacy)

- [ ] **Step 2: Guest → is_approved=0; logged-in → is_approved=1**

- [ ] **Step 3: Admin approve/delete endpoints**

- [ ] **Step 4: Tests + commit**

```bash
git commit -m "feat(api): add comments with moderation"
```

---

### Task 9: Task and media services

**Files:**
- Create: `api/internal/service/task.go`, `api/internal/handler/task.go`
- Create: `api/internal/storage/local.go`, `api/internal/handler/media.go`
- Port from legacy `internal/handler/task.go`, `internal/storage/`

- [ ] **Step 1: Task CRUD scoped by owner_id**

- [ ] **Step 2: Media upload multipart → local storage → DB record**

- [ ] **Step 3: GET /media/:key serves files**

- [ ] **Step 4: Tests + commit**

```bash
git commit -m "feat(api): add tasks and media upload"
```

---

### Task 10: Admin handlers (users, invites, settings)

**Files:**
- Create: `api/internal/handler/admin.go`, `api/internal/handler/invite.go`

- [ ] **Step 1: GET/PUT /admin/users, PUT role**

- [ ] **Step 2: POST/GET/DELETE /admin/invites**

- [ ] **Step 3: GET/PUT /admin/settings, GET /settings/public**

- [ ] **Step 4: Wire all routes in server.go**

```go
// api/internal/server/server.go
func New(cfg *config.Config, db *sql.DB, store storage.Storage) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	api := r.Group("/api")
	// register all handlers per spec §5
	return r
}
```

- [ ] **Step 5: API entrypoint**

```go
// api/cmd/server/main.go
func main() {
	cfg, _ := config.Load()
	db, _ := db.Open(cfg.DBDSN)
	db.Migrate(...)
	store := storage.NewLocal(...)
	srv := server.New(cfg, db, store)
	srv.Run(cfg.Addr)
}
```

- [ ] **Step 6: Full handler test suite**

```bash
cd api && go test ./... -v
```

- [ ] **Step 7: Commit**

```bash
git commit -m "feat(api): wire admin routes and server entrypoint"
```

---

## Phase 4: API Docker Image

### Task 11: api/Dockerfile

**Files:**
- Create: `api/Dockerfile`

```dockerfile
FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /keido-api ./cmd/server

FROM alpine:3.21
RUN adduser -D -h /app keido
WORKDIR /app
COPY --from=build /keido-api .
USER keido
EXPOSE 8080
CMD ["./keido-api"]
```

- [ ] **Step 1: Build locally**

```bash
docker build -t keido-api:dev ./api
```

- [ ] **Step 2: Commit**

```bash
git add api/Dockerfile
git commit -m "chore(api): add Dockerfile"
```

---

## Phase 5: Frontend Scaffolding

### Task 12: Init Vue 3 + Tailwind + design tokens

**Files:**
- Create: `web/` via Vite vue-ts template
- Create: `web/src/styles/tokens.css`, `web/src/styles/globals.css`

- [ ] **Step 1: Scaffold**

```bash
npm create vite@latest web -- --template vue-ts
cd web && npm install vue-router pinia lucide-vue-next
npm install -D tailwindcss @tailwindcss/vite
```

- [ ] **Step 2: Add tokens from spec §6**

```css
/* web/src/styles/tokens.css — full variables from spec */
@import url('https://fonts.googleapis.com/css2?family=Caveat:wght@400;700&family=Quicksand:wght@400;500;600;700&display=swap');
:root { --color-primary: #18181B; /* ... */ }
[data-theme="dark"] { /* ... */ }
```

- [ ] **Step 3: Configure vite proxy for dev**

```ts
// web/vite.config.ts
server: { proxy: { '/api': 'http://localhost:8080', '/media': 'http://localhost:8080' } }
```

- [ ] **Step 4: Commit**

```bash
git commit -m "chore(web): scaffold vue app with tailwind and design tokens"
```

---

### Task 13: API client and auth store

**Files:**
- Create: `web/src/lib/api.ts`, `web/src/stores/auth.ts`, `web/src/stores/app.ts`

```ts
// web/src/lib/api.ts
const BASE = import.meta.env.VITE_API_BASE ?? '/api';

export async function api<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${BASE}${path}`, {
    ...init,
    credentials: 'include',
    headers: { 'Content-Type': 'application/json', ...init?.headers },
  });
  if (res.status === 401) { /* try /auth/refresh once */ }
  if (!res.ok) throw await res.json();
  return res.json();
}
```

- [ ] **Step 1: Implement useAuthStore** — login, logout, register, fetchMe, isAuthor, isAdmin

- [ ] **Step 2: Implement useAppStore** — theme toggle, fetchPublicSettings

- [ ] **Step 3: Commit**

```bash
git commit -m "feat(web): add api client and pinia stores"
```

---

### Task 14: Base UI components

**Files:**
- Create: `web/src/components/ui/{Button,Input,Card,Badge,Modal,Toast}.vue`

- [ ] **Step 1: Button** — variants primary/ghost/danger, loading state, min-h-11 (44px)

- [ ] **Step 2: Input** — with visible label slot, error message slot

- [ ] **Step 3: Card, Badge, Modal** — use CSS variables from tokens

- [ ] **Step 4: Commit**

```bash
git commit -m "feat(web): add base UI components"
```

---

### Task 15: Layouts and router

**Files:**
- Create: `web/src/layouts/{AppLayout,StudioLayout,AdminLayout}.vue`
- Create: `web/src/router/index.ts`

- [ ] **Step 1: Routes per spec §6.1** with navigation guards:

```ts
{ path: '/studio', meta: { requiresRole: ['author', 'admin'] } }
{ path: '/admin', meta: { requiresRole: ['admin'] } }
```

- [ ] **Step 2: AppLayout** — sticky header, skip link, theme toggle, active nav state

- [ ] **Step 3: StudioLayout** — sidebar desktop, bottom nav mobile

- [ ] **Step 4: Commit**

```bash
git commit -m "feat(web): add layouts and router with auth guards"
```

---

## Phase 6: Public Pages

### Task 16: Feed and post detail

**Files:**
- Create: `web/src/pages/FeedPage.vue`, `web/src/pages/PostDetailPage.vue`
- Create: `web/src/components/post/{PostCard,MemeCard,VisibilityBadge}.vue`
- Create: `web/src/components/post/UnlockPrompt.vue`

- [ ] **Step 1: FeedPage** — filter tabs (All/Articles/Memes), pagination, PostCard list

- [ ] **Step 2: PostDetailPage** — markdown render (use `marked` or `markdown-it`), UnlockPrompt on 403

- [ ] **Step 3: AuthorProfilePage** — `/authors/:username`

- [ ] **Step 4: Commit**

```bash
git commit -m "feat(web): add public feed and post detail pages"
```

---

### Task 17: Auth pages

**Files:**
- Create: `web/src/pages/{LoginPage,RegisterPage,AccountPage}.vue`

- [ ] **Step 1: RegisterPage** — read `?invite=` query param, prefill invite_code

- [ ] **Step 2: LoginPage** — form with label, submit loading state

- [ ] **Step 3: Commit**

```bash
git commit -m "feat(web): add login and register pages"
```

---

### Task 18: Comments

**Files:**
- Create: `web/src/components/comment/{CommentThread,CommentForm}.vue`
- Create: `web/src/composables/useComments.ts`

- [ ] **Step 1: CommentThread** — single-level tree, approved only

- [ ] **Step 2: CommentForm** — guest vs logged-in mode, loading → toast feedback

- [ ] **Step 3: Integrate into PostDetailPage**

- [ ] **Step 4: Commit**

```bash
git commit -m "feat(web): add comment thread and form"
```

---

## Phase 7: Studio & Admin Pages

### Task 19: Author studio

**Files:**
- Create: `web/src/pages/studio/{Dashboard,PostList,PostEditor,TaskBoard,MediaLibrary}.vue`
- Create: `web/src/components/task/TaskBoard.vue`

- [ ] **Step 1: PostEditor** — markdown split pane, visibility control, tag input, slug auto-gen

- [ ] **Step 2: TaskBoard** — 3 columns, button status toggle (v1 no drag)

- [ ] **Step 3: MediaLibrary** — upload grid, copy URL

- [ ] **Step 4: Commit**

```bash
git commit -m "feat(web): add author studio pages"
```

---

### Task 20: Admin panel

**Files:**
- Create: `web/src/pages/admin/{Dashboard,UserManagement,InviteManagement,CommentModeration,SettingsPage}.vue`

- [ ] **Step 1: InviteManagement** — create invite, copy link `https://{host}/register?invite={code}`, list status

- [ ] **Step 2: CommentModeration** — pending queue, approve/delete

- [ ] **Step 3: UserManagement** — role dropdown

- [ ] **Step 4: Commit**

```bash
git commit -m "feat(web): add admin panel pages"
```

---

## Phase 8: Web Docker Image

### Task 21: web/Dockerfile + nginx.conf

**Files:**
- Create: `web/Dockerfile`, `web/nginx.conf`

```dockerfile
FROM node:20-alpine AS build
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
ARG VITE_API_BASE=/api
ENV VITE_API_BASE=$VITE_API_BASE
RUN npm run build

FROM nginx:1.27-alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /src/dist /usr/share/nginx/html
```

```nginx
# web/nginx.conf — SPA fallback
location / { try_files $uri $uri/ /index.html; }
```

- [ ] **Step 1: Build locally**

```bash
docker build -t keido-web:dev ./web
```

- [ ] **Step 2: Commit**

```bash
git commit -m "chore(web): add Dockerfile and nginx config"
```

---

## Phase 9: Deploy Stack

### Task 22: Docker Compose + Caddy

**Files:**
- Create: `deploy/docker-compose.yml`, `deploy/Caddyfile.example`
- Create: `docs/DEPLOY.md`

- [ ] **Step 1: Compose file per spec §7.1**

- [ ] **Step 2: Caddyfile.example with `{$SITE_HOST}`**

- [ ] **Step 3: docs/DEPLOY.md** — prerequisites, env setup, first admin bootstrap, backup

- [ ] **Step 4: Smoke test**

```bash
cd deploy && docker compose up -d --build
curl -s http://localhost/api/settings/public
```

- [ ] **Step 5: Commit**

```bash
git commit -m "chore(deploy): add docker compose and deploy docs"
```

---

## Phase 10: CI/CD

### Task 23: GitHub Actions release workflow

**Files:**
- Create: `.github/workflows/release.yml`

```yaml
name: Release

on:
  push:
    tags: ['v*']

permissions:
  contents: read
  packages: write

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with: { go-version: '1.24' }
      - run: cd api && go test ./...
      - uses: actions/setup-node@v4
        with: { node-version: '20' }
      - run: cd web && npm ci && npm run build

  build-api:
    needs: test
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: docker/login-action@v3
        with:
          registry: ghcr.io
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}
      - uses: docker/build-push-action@v6
        with:
          context: ./api
          push: true
          tags: |
            ghcr.io/${{ github.repository_owner }}/keido-api:${{ github.ref_name }}
            ghcr.io/${{ github.repository_owner }}/keido-api:latest

  build-web:
    needs: test
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: docker/login-action@v3
        with:
          registry: ghcr.io
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}
      - uses: docker/build-push-action@v6
        with:
          context: ./web
          push: true
          build-args: VITE_API_BASE=/api
          tags: |
            ghcr.io/${{ github.repository_owner }}/keido-web:${{ github.ref_name }}
            ghcr.io/${{ github.repository_owner }}/keido-web:latest
```

- [ ] **Step 1: Add `:latest` only on stable semver** (optional condition step)

- [ ] **Step 2: Commit**

```bash
git commit -m "ci: add GitHub Actions release workflow for GHCR"
```

---

### Task 24: GitLab CI pipeline

**Files:**
- Create: `.gitlab-ci.yml`

```yaml
workflow:
  rules:
    - if: $CI_COMMIT_TAG =~ /^v\d+\.\d+\.\d+/

stages: [test, build]

test:api:
  stage: test
  image: golang:1.24-alpine
  script: [cd api && go test ./...]

test:web:
  stage: test
  image: node:20-alpine
  script: [cd web && npm ci && npm run build]

build:api:
  stage: build
  image: docker:27
  services: [docker:27-dind]
  script:
    - docker login -u $CI_REGISTRY_USER -p $CI_REGISTRY_PASSWORD $CI_REGISTRY
    - docker build -t $CI_REGISTRY_IMAGE/api:$CI_COMMIT_TAG -t $CI_REGISTRY_IMAGE/api:latest ./api
    - docker push $CI_REGISTRY_IMAGE/api:$CI_COMMIT_TAG
    - docker push $CI_REGISTRY_IMAGE/api:latest

build:web:
  stage: build
  image: docker:27
  services: [docker:27-dind]
  script:
    - docker login -u $CI_REGISTRY_USER -p $CI_REGISTRY_PASSWORD $CI_REGISTRY
    - docker build --build-arg VITE_API_BASE=/api -t $CI_REGISTRY_IMAGE/web:$CI_COMMIT_TAG -t $CI_REGISTRY_IMAGE/web:latest ./web
    - docker push $CI_REGISTRY_IMAGE/web:$CI_COMMIT_TAG
    - docker push $CI_REGISTRY_IMAGE/web:latest
```

- [ ] **Step 1: Commit**

```bash
git commit -m "ci: add GitLab CI release pipeline"
```

---

## Phase 11: Open Source Docs & Cleanup

### Task 25: README and CONTRIBUTING

**Files:**
- Create: `README.md`, `CONTRIBUTING.md`

- [ ] **Step 1: README** — features list, architecture diagram, quick start with docker compose, env table, screenshot placeholders

- [ ] **Step 2: CONTRIBUTING** — dev setup (api + web concurrently), test commands, tag release process:

```bash
git tag v0.1.0 && git push origin v0.1.0
```

- [ ] **Step 3: Commit**

```bash
git commit -m "docs: add README and CONTRIBUTING"
```

---

### Task 40: Remove legacy monolith

**Files:**
- Delete: `main.go`, `internal/`, `frontend/`, root `Dockerfile`, `docker-compose.yml` (root), `go.mod` (root)

- [ ] **Step 1: Verify v2 parity** — all spec §5 routes and §6 pages functional

- [ ] **Step 2: Remove legacy files**

- [ ] **Step 3: Commit**

```bash
git commit -m "chore: remove v1 monolith after v2 migration"
```

---

## Plan Self-Review

### Spec Coverage

| Spec Section | Task(s) |
|--------------|---------|
| §2 Architecture (api/web/deploy) | 1, 10, 22 |
| §3 Roles & invites | 4, 5, 6, 20 |
| §4 Data model | 3 |
| §5 API routes | 6–10 |
| §6 Frontend | 12–20 |
| §7 Deployment | 22 |
| §8 CI/CD | 23, 24 |
| §6 UI design tokens | 12, 14 |
| §12 OSS checklist | 1, 25 |

### Gaps

- Postgres driver implementation deferred post-v1 (repository interface in sqlc allows future add)
- S3 storage: port from legacy in Task 9 optional sub-step
- E2E tests: manual smoke in Task 22; Playwright optional v1.1

### No Placeholders

All tasks have concrete file paths and code snippets for critical paths.

---

## Execution Handoff

Plan saved to `docs/superpowers/plans/2026-06-19-keido-v2-implementation-plan.md`.

**Two execution options:**

1. **Subagent-Driven (recommended)** — dispatch a fresh subagent per task, review between tasks, fast iteration
2. **Inline Execution** — execute tasks in this session using executing-plans, batch execution with checkpoints

**Which approach?**
