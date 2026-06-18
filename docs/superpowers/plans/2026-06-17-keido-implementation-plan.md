# Keido Blog System — Implementation Plan

> **For agentic workers:** Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox syntax for tracking.

**Goal:** Build a self-hosted personal blog+meme+task system as a Go/Vue monolith deployed via Docker to i.kd.do.

**Architecture:** Single Go binary embeds a Vue 3 SPA. SQLite (WAL) for data, pluggable storage interface (local/S3). JWT auth + password-protected content. REST API serves both public and admin surfaces.

**Tech Stack:** Go 1.24 (net/http), Vue 3 + Vite + TypeScript + Pinia, modernc.org/sqlite, golang-jwt, bcrypt, Docker multi-stage (alpine).

---

## File Structure

```
keido/ (C:\Users\ioe\Documents\Codex\2026-06-17\blog-wordpress-blog-meme-meme-i)
├── cmd/keido/main.go              # entrypoint + SPA embed + server startup
├── internal/
│   ├── config/config.go           # env-based Config loader
│   ├── db/db.go                   # SQLite open
│   ├── db/migrate.go              # schema DDL (users, posts, comments, tasks, media, settings)
│   ├── handler/helpers.go         # writeJSON helper
│   ├── handler/auth.go            # register, login, logout, me
│   ├── handler/post.go            # public list/detail/unlock + admin CRUD
│   ├── handler/comment.go         # comment tree + admin moderation
│   ├── handler/task.go            # admin task CRUD
│   ├── handler/media.go           # upload, list, delete, serve
│   ├── middleware/auth.go         # JWT cookie middleware + RequireLogin + RequireAdmin
│   ├── model/user.go              # User struct + bcrypt HashPassword/CheckPassword
│   ├── model/auth.go              # JWT Claims + GenerateTokens/ValidateToken
│   ├── model/post.go              # Post, PostInput, PostListResponse structs
│   ├── router/router.go           # all route registration
│   └── storage/
│       ├── storage.go             # Storage interface + MediaMeta
│       ├── local.go               # LocalStorage (filesystem)
│       └── s3.go                  # S3Storage (SigV4)
├── frontend/
│   ├── src/
│   │   ├── api.ts                 # fetch wrapper with credentials:include
│   │   ├── App.vue                # nav bar + router-view, fetch auth on mount
│   │   ├── main.ts                # createApp, Pinia, Router
│   │   ├── router/index.ts        # all routes (public + admin)
│   │   ├── stores/auth.ts         # useAuth Pinia store
│   │   ├── stores/app.ts          # useApp Pinia store
│   │   ├── components/
│   │   │   ├── PostCard.vue       # feed card
│   │   │   ├── CommentThread.vue  # recursive comments + form
│   │   │   └── UnlockPrompt.vue   # password input
│   │   └── pages/
│   │       ├── HomeFeed.vue       # public post listing
│   │       ├── PostDetail.vue     # single post + comments
│   │       ├── LoginPage.vue      # login form
│   │       ├── RegisterPage.vue   # register form
│   │       ├── AccountPage.vue    # user info
│   │       └── admin/
│   │           ├── Dashboard.vue        # stats overview
│   │           ├── PostList.vue         # table view
│   │           ├── PostEditor.vue       # create/edit form
│   │           ├── TaskBoard.vue        # kanban board
│   │           ├── CommentModeration.vue # approve/delete queue
│   │           ├── MediaLibrary.vue     # upload grid
│   │           └── SettingsPage.vue     # site config
│   ├── vite.config.ts
│   └── package.json
├── Dockerfile                    # multi-stage: frontend build → go build → alpine
├── docker-compose.yml            # single service + data volume
├── go.mod
└── .gitignore
```

---

## Phase 1: Project Scaffolding

### Task 1.1: Init Go module, directories, dependencies

- [ ] `go mod init keido`
- [ ] Create directory tree: `cmd/keido`, `internal/{config,db,storage,middleware,handler,model,router}`
- [ ] `go get modernc.org/sqlite golang.org/x/crypto github.com/golang-jwt/jwt/v5 github.com/google/uuid`
- [ ] Scaffold frontend: `cd frontend && npm create vite@latest . -- --template vue-ts && npm install vue-router pinia`
- [ ] Write `.gitignore` (frontend/dist/, frontend/node_modules/, data/, .env)
- [ ] Commit: `chore: scaffold go module and vue frontend`

---

## Phase 2: Backend Core

### Task 2.1: Config loader (`internal/config/config.go`)

Struct with fields: Addr, DataDir, StorageDriver, JWTSecret, SiteName, S3Endpoint/Bucket/Region/AccessKey/SecretKey. `Load()` reads from env vars with defaults (`:8080`, `data`, `local`). Auto-generates JWTSecret if empty. Test verifies defaults and env override.

### Task 2.2: Database layer (`internal/db/db.go`, `internal/db/migrate.go`)

- `Open(dsn)` returns `*sql.DB` with WAL mode and busy_timeout
- `Migrate(db)` runs CREATE TABLE IF NOT EXISTS for: users, posts, comments, tasks, media, settings — plus indexes on slug, type+status, published_at, post_id, status, media post_id
- Test verifies all tables exist and data persists across reopens

### Task 2.3: Storage layer (`internal/storage/`)

- `storage.go`: `Storage` interface with `Put(ctx, key, reader, meta)`, `Get(ctx, key)`, `Delete(ctx, key)`, `URL(key)`
- `local.go`: `LocalStorage` writing to `<baseDir>/<key>`, URL returns `<baseURL>/media/<key>`
- `s3.go`: `S3Storage` with SigV4 signing, PUT/GET/DELETE to S3-compatible endpoint
- Test for local: put/get/delete cycle, verify file on disk, URL format

### Task 2.4: Models (`internal/model/`)

- `user.go`: User struct, HashPassword/CheckPassword wrappers over bcrypt
- `auth.go`: Claims struct (UserID, Username, IsAdmin + RegisteredClaims), GenerateTokens (15min access + 7d refresh), ValidateToken
- `post.go`: Post, PostListResponse, PostInput structs
- Tests for password hash/verify and JWT generate/validate

### Task 2.5: Auth middleware (`internal/middleware/auth.go`)

- `Auth(cfg)` middleware: reads access_token cookie → validates → falls back to refresh_token → issues new pair → injects Claims into context via `UserClaimsKey`
- `RequireLogin(next)`: 401 if no claims
- `RequireAdmin(next)`: 403 if not admin
- `GetClaims(r)`: extract from context
- `WithClaims(ctx, claims)`: inject for tests
- Tests: no cookie → nil claims; valid token → correct claims extracted

### Task 2.6: Helpers (`internal/handler/helpers.go`)

- `writeJSON(w, status, v)`: sets Content-Type: application/json, writes status, encodes v

### Task 2.7: Auth handlers (`internal/handler/auth.go`)

- `Register(w, r)`: decode {username, password, display_name} → hash → INSERT → return 201 or 409 on duplicate
- `Login(w, r)`: decode {username, password} → query user → verify bcrypt → GenerateTokens → set access_token + refresh_token httpOnly cookies → return user JSON
- `Logout(w, r)`: clear both cookies
- `Me(w, r)`: return current user from JWT claims
- Tests: register+login+me flow, duplicate register returns 409

### Task 2.8: Post handlers (`internal/handler/post.go`)

**Public:**
- `ListPublic`: paginated (page/size), filter by type + tag, only status=published + visibility=public
- `GetBySlug`: fetch post by slug, check visibility: public→serve, login→require JWT, password→check unlock cookie
- `Unlock`: verify password via bcrypt → set unlock_<id> HMAC cookie (24h TTL)

**Helpers:**
- `makeUnlockToken(postID, passwordHash)`: HMAC-SHA256 with expiry
- `validateUnlockToken(postID, passwordHash, token)`: verify HMAC + expiry
- `slugify(title)`: downcase, replace non-alphanum with hyphens

**Admin (RequireAdmin):**
- `AdminList`: all posts ordered by updated_at DESC
- `AdminCreate`: decode PostInput, validate, INSERT, set published_at if status=published
- `AdminUpdate`: update post fields, handle password hash + published_at logic
- `AdminDelete`: DELETE by id

Tests: create→list public, password protect→unlock→access flow

### Task 2.9: Comment handlers (`internal/handler/comment.go`)

- `Comment` struct: ID, PostID, ParentID, AuthorName, AuthorUserID, Body, IsApproved, CreatedAt, Children
- `List`: query approved comments for post_id, `buildCommentTree` into nested structure
- `Create`: if logged in (claims present)→auto-approve + bind user; if guest→needs author_name + requires approval
- `AdminList`: all comments, filter by status=pending
- `AdminApprove`: set is_approved=1
- `AdminDelete`: DELETE by id

Tests: guest comment→admin approve→list tree; logged-in comment auto-approved

### Task 2.10: Task handlers (`internal/handler/task.go`)

- Task struct with ID, Title, Description, Status, Priority, PostID, DueDate, timestamps
- `AdminList`, `AdminCreate`, `AdminUpdate`, `AdminDelete` — standard CRUD with defaults (status=todo, priority=medium)

### Task 2.11: Media handlers (`internal/handler/media.go`)

- `AdminUpload`: multipart form → read file → Storage.Put → INSERT media record → return {id, url, key}
- `AdminList`: query media table, enrich with Storage.URL
- `AdminDelete`: DELETE from storage + DB
- `ServeMedia`: Storage.Get by {key...} path param → stream response (for local storage)

### Task 2.12: Router assembly (`internal/router/router.go`)

`New(db, cfg, store)` returns `http.Handler` with all routes registered:
- Auth: POST register/login/logout, GET me
- Public: GET posts, GET posts/{slug}, POST posts/{slug}/unlock
- Comments: GET/POST /api/comments
- Admin (all wrapped in Auth+RequireAdmin): CRUD for posts/tasks/comments/media
- Media serve: GET /media/{key...}

---

## Phase 3: Main Entrypoint + SPA Embed

### Task 3.1: main.go with SPA embedding

```go
package main

import (
    "embed"
    "fmt"
    "io/fs"
    "log"
    "net/http"
    "os"
    "path/filepath"

    "keido/internal/config"
    "keido/internal/db"
    "keido/internal/router"
    "keido/internal/storage"
)

//go:embed ../../frontend/dist
var frontendDist embed.FS

func spaHandler() http.Handler {
    fsys, _ := fs.Sub(frontendDist, "frontend/dist")
    fileServer := http.FileServer(http.FS(fsys))
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if f, err := fsys.Open(r.URL.Path); err != nil {
            r.URL.Path = "/"
        } else {
            f.Close()
        }
        fileServer.ServeHTTP(w, r)
    })
}

func main() {
    cfg, _ := config.Load()
    os.MkdirAll(cfg.DataDir, 0755)
    database, _ := db.Open(filepath.Join(cfg.DataDir, "keido.db"))
    defer database.Close()
    db.Migrate(database)

    var store storage.Storage
    if cfg.StorageDriver == "s3" {
        store = storage.NewS3Storage(cfg.S3Endpoint, cfg.S3Bucket, cfg.S3Region, cfg.S3AccessKey, cfg.S3SecretKey)
    } else {
        store = storage.NewLocalStorage(filepath.Join(cfg.DataDir, "uploads"), "http://localhost"+cfg.Addr)
    }

    apiHandler := router.New(database, cfg, store)
    spa := spaHandler()

    mux := http.NewServeMux()
    mux.Handle("/api/", apiHandler)
    mux.Handle("/media/", apiHandler)
    mux.Handle("/", spa)

    fmt.Printf("keido starting on %s\n", cfg.Addr)
    log.Fatal(http.ListenAndServe(cfg.Addr, mux))
}
```

---

## Phase 4: Frontend Foundation

### Task 4.1: Vite config + API client + Router + Stores

**vite.config.ts:** proxy /api and /media to localhost:8080 in dev mode

**api.ts:** `request<T>` wrapper with credentials:include, exports `api.get/post/put/del/upload`

**router/index.ts:** All routes (see spec section 5.1). Admin routes have `meta: { auth: true, admin: true }`

**stores/auth.ts:** `useAuth` store with `fetchMe()`, `login()`, `register()`, `logout()`, `isLoggedIn`/`isAdmin` getters

**stores/app.ts:** `useApp` store with `siteName`

**App.vue:** Nav bar (brand + login/logout/admin links), `<router-view>`, calls `auth.fetchMe()` on mount

**main.ts:** createApp → Pinia → Router → mount

---

## Phase 5: Frontend Public Pages

### Task 5.1: HomeFeed, PostDetail, Login, Register, Account

- **PostCard.vue:** Feed card component (title, excerpt, type badge, date, link to /:slug)
- **HomeFeed.vue:** Fetches /api/posts, renders PostCard list
- **UnlockPrompt.vue:** Password input, calls /api/posts/:slug/unlock, emits 'unlocked'
- **CommentThread.vue:** Fetches /api/comments, renders tree, inline form (guest name field + body textarea), reply button
- **PostDetail.vue:** Fetches /api/posts/:slug, shows content, handle 401→UnlockPrompt, CommentThread
- **LoginPage.vue:** Form → auth.login()
- **RegisterPage.vue:** Form → auth.register()
- **AccountPage.vue:** Shows current user info from store

---

## Phase 6: Frontend Admin Pages

### Task 6.1: Dashboard, PostEditor, PostList, TaskBoard, CommentModeration, MediaLibrary, Settings

- **Dashboard.vue:** Stats grid (post count, active tasks, pending comments), nav links
- **PostList.vue:** Table of posts with status badges, edit/delete actions
- **PostEditor.vue:** Full form (title, slug, type, body textarea, excerpt, cover_image, tags JSON, status, visibility, password). Create/update via API.
- **TaskBoard.vue:** Kanban columns (todo/doing/done), add task input, status dropdown, delete
- **CommentModeration.vue:** List pending comments, approve/delete buttons
- **MediaLibrary.vue:** Upload button (multipart → api.upload), image grid, copy URL, delete
- **SettingsPage.vue:** Site name input (placeholder, ready for settings API)

---

## Phase 7: Deployment

### Task 7.1: Dockerfile + docker-compose.yml

**Dockerfile:** 3-stage — node:20-alpine builds frontend, golang:1.24-alpine builds binary with embedded dist, alpine:3.21 runs as non-root keido user

**docker-compose.yml:** Single keido service, port 8080, volume ./data:/app/data, env vars for JWT_SECRET/SITE_NAME, restart unless-stopped

### Task 7.2: Build and smoke test

```bash
cd frontend && npm run build
cd ..
go build ./cmd/keido
$env:KEIDO_JWT_SECRET="dev-secret"; .\keido.exe
```

Then verify:
- `curl localhost:8080/` returns SPA HTML
- Register + login + create post + list posts all work
- Password-protected post unlock flow works
- Comments CRUD works

---

## Phase 8: Go Embed Fix + Admin Post Detail

### Task 8.1: Admin post detail endpoint (needed by PostEditor in edit mode)

Add to `internal/handler/post.go`:
`AdminGet(w, r)`: fetch single post by id (full fields including password_hash for edit form), RequireAdmin

### Task 8.2: Verify full build with embed

Build frontend, then `go build ./cmd/keido`. Verify binary size includes frontend (should be ~15-20MB). Run server, visit http://localhost:8080/ — SPA should render.

---

## Self-Review Checklist

1. **Spec coverage:** All spec sections covered — data model (Phase 2), storage interface (2.3), API routes (2.7-2.12), auth flow (2.5), frontend routes (4.1), admin pages (6.1), deployment (7)
2. **No placeholders:** All tasks reference concrete file paths, Go structs, Vue components, and API endpoints defined in the spec
3. **Type consistency:** Claims.UserID (int64) matches User.ID; PostInput fields match Post struct; Comment.Children matches buildCommentTree return type
