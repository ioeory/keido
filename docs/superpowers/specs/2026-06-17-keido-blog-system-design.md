# Keido — Personal Blog & Meme System Design Spec

**Date:** 2026-06-17
**Status:** Draft
**Author:** Codex + User

---

## 1. Summary

A self-hosted personal content system (blog + short-form meme posts + simple task management) deployed to i.kd.do via Docker. Built as a Go monolith embedding a Vue 3 SPA frontend, with SQLite for data and a pluggable storage layer (local filesystem → S3-compatible). Content supports three-tier access control: public, password-protected, and login-required. Interactions include threaded comments open to both guests and logged-in users. Tasks can stand alone or link to content posts.

---

## 2. Architecture

### 2.1 Runtime Topology

Single Docker container running one Go binary that serves both the REST API and the embedded Vue 3 SPA. SQLite (WAL mode) lives on a mounted volume alongside uploaded media. No external services required in the default configuration.

### 2.2 Tech Stack

| Layer | Choice | Notes |
|-------|--------|-------|
| Backend | Go 1.24+ | Stdlib router (net/http) + minimal deps |
| Frontend | Vue 3 + Vite | SPA, built to static dist/, embedded via go:embed |
| Database | SQLite (WAL) | Via modernc.org/sqlite (CGo-free) |
| Auth | JWT (access+refresh) | httpOnly cookies |
| Content | Markdown | Rendered server-side for API, client-side for preview |
| Storage | Interface (local / S3) | Config-driven, default local filesystem |
| Deployment | Docker (alpine) | Multi-stage build, non-root user |

### 2.3 Design Principles

- **Zero external deps by default**: SQLite + local storage means the app boots with nothing but the binary and a data directory.
- **Pluggable where it matters**: Storage is an interface so S3 can be dropped in without schema changes.
- **Progressive complexity**: Public pages are lightweight; admin surfaces are tool-like and functional.
- **Single port, single binary**: Deploy is docker compose up -d.

---

## 3. Data Model

### 3.1 Tables

**users**
| Column | Type | Notes |
|--------|------|-------|
| id | INTEGER PK | |
| username | TEXT UNIQUE | |
| password_hash | TEXT | bcrypt |
| display_name | TEXT | |
| is_admin | INTEGER | 0/1 |
| created_at | TEXT | ISO 8601 |

**posts**
| Column | Type | Notes |
|--------|------|-------|
| id | INTEGER PK | |
| type | TEXT | rticle or meme |
| title | TEXT | |
| slug | TEXT UNIQUE | URL-safe identifier |
| body | TEXT | Markdown |
| excerpt | TEXT | |
| cover_image | TEXT | storage_key |
| author_id | INTEGER | FK → users.id |
| status | TEXT | draft or published |
| visibility | TEXT | public, password, or login |
| password_hash | TEXT | bcrypt, NULL unless visibility=password |
| tags | TEXT | JSON array of strings |
| created_at | TEXT | ISO 8601 |
| updated_at | TEXT | ISO 8601 |
| published_at | TEXT | ISO 8601, nullable |

**comments**
| Column | Type | Notes |
|--------|------|-------|
| id | INTEGER PK | |
| post_id | INTEGER | FK → posts.id |
| parent_id | INTEGER NULL | FK → comments.id (single-level nesting) |
| author_name | TEXT | |
| author_email | TEXT NULL | |
| author_user_id | INTEGER NULL | FK → users.id (when logged in) |
| body | TEXT | |
| is_approved | INTEGER | 0/1, default 1 for logged-in, 0 for guests |
| created_at | TEXT | ISO 8601 |

**tasks**
| Column | Type | Notes |
|--------|------|-------|
| id | INTEGER PK | |
| title | TEXT | |
| description | TEXT | Markdown, nullable |
| status | TEXT | 	odo, doing, done |
| priority | TEXT | low, medium, high |
| post_id | INTEGER NULL | FK → posts.id (NULL = standalone task) |
| due_date | TEXT NULL | ISO 8601 date |
| created_at | TEXT | ISO 8601 |
| updated_at | TEXT | ISO 8601 |

**media**
| Column | Type | Notes |
|--------|------|-------|
| id | INTEGER PK | |
| storage_key | TEXT | Unified logical identifier for storage layer |
| mime_type | TEXT | |
| width | INTEGER NULL | |
| height | INTEGER NULL | |
| size | INTEGER | bytes |
| post_id | INTEGER NULL | FK → posts.id (optional association) |
| created_at | TEXT | ISO 8601 |

### 3.2 Storage Interface

`go
type MediaMeta struct {
    Key      string
    MimeType string
    Size     int64
    Width    int
    Height   int
}

type Storage interface {
    Put(ctx context.Context, key string, reader io.Reader, meta MediaMeta) error
    Get(ctx context.Context, key string) (io.ReadCloser, error)
    Delete(ctx context.Context, key string) error
    URL(key string) string
}
`

- LocalStorage: writes to <data>/uploads/, URL returns /media/<key> served by the app.
- S3Storage: writes to configured S3 bucket, URL returns presigned GET URL.
- Driver selected via KEIDO_STORAGE_DRIVER env var. S3 config via standard AWS env vars / credentials chain.

---

## 4. API Design

### 4.1 Public Routes (no auth required)

| Method | Path | Description |
|--------|------|-------------|
| GET | /api/posts | Paginated published public posts. Query: 	ype, 	ag, page, size |
| GET | /api/posts/:slug | Single post. If visibility≠public, returns 401 with visibility hint |
| POST | /api/posts/:slug/unlock | Body: {password}. Returns set-cookie with HMAC unlock token (24h) |
| GET | /api/comments | Query: post_id. Returns approved comment tree |
| POST | /api/comments | Guest comment. Body: {post_id, parent_id?, author_name, author_email?, body}. Requires CAPTCHA if configured |

### 4.2 Auth Routes

| Method | Path | Description |
|--------|------|-------------|
| POST | /api/auth/register | Body: {username, password, display_name} |
| POST | /api/auth/login | Returns access+refresh JWT as httpOnly cookies |
| POST | /api/auth/logout | Clears cookies |
| GET | /api/auth/me | Current user info (from JWT) |

### 4.3 Authenticated Routes (login required)

| Method | Path | Description |
|--------|------|-------------|
| POST | /api/comments | Same path, but body author fields optional — user identity from JWT |

### 4.4 Admin Routes (login + is_admin)

| Method | Path | Description |
|--------|------|-------------|
| GET | /api/admin/posts | All posts including drafts |
| POST | /api/admin/posts | Create post |
| PUT | /api/admin/posts/:id | Update post |
| DELETE | /api/admin/posts/:id | Delete post |
| POST | /api/admin/media/upload | Multipart file upload |
| DELETE | /api/admin/media/:id | Delete media record + file |
| GET | /api/admin/tasks | List tasks |
| POST | /api/admin/tasks | Create task |
| PUT | /api/admin/tasks/:id | Update task |
| DELETE | /api/admin/tasks/:id | Delete task |
| GET | /api/admin/comments | All comments, filter by status |
| PUT | /api/admin/comments/:id/approve | Approve pending comment |
| DELETE | /api/admin/comments/:id | Delete comment |
| GET | /api/admin/settings | Site settings |
| PUT | /api/admin/settings | Update settings |

### 4.5 Permission Flow

`
Request → Cookie middleware (parses JWT + unlock tokens, never rejects)
        → Handler checks post.visibility:
            public   → serve
            password → check unlock_<post_id> cookie HMAC
            login    → check JWT validity
        → Admin routes additionally check JWT claims.is_admin
`

- JWT: access token 15min, refresh token 7d. Rotated silently via refresh endpoint.
- Password unlock: HMAC-SHA256(post_id + password_hash + expiry), stored as cookie unlock_<id>, 24h TTL.
- Guest moderation: comments from non-logged-in users default is_approved=0, require admin approval before public visibility.

---

## 5. Frontend Structure

### 5.1 Routes (Vue Router)

| Path | Component | Auth |
|------|-----------|------|
| / | HomeFeed | none |
| /:slug | PostDetail | none (gate per visibility) |
| /login | LoginPage | none |
| /register | RegisterPage | none |
| /account | AccountPage | login |
| /admin | AdminDashboard | admin |
| /admin/posts | PostList | admin |
| /admin/posts/new | PostEditor | admin |
| /admin/posts/:id/edit | PostEditor | admin |
| /admin/tasks | TaskBoard | admin |
| /admin/comments | CommentModeration | admin |
| /admin/media | MediaLibrary | admin |
| /admin/settings | SettingsPage | admin |

### 5.2 Component Tree (key components)

**Public surface:**
- PostCard — summary card for feed (title, excerpt, date, type badge)
- PostDetail — full post render (Markdown → HTML), comment section
- CommentThread — recursive comment tree (single-level nesting)
- CommentForm — inline form, guest mode vs. logged-in mode
- UnlockPrompt — password input for protected posts
- Pagination — page nav

**Admin surface:**
- PostEditor — Markdown editor with live preview, visibility controls, slug generator
- TaskBoard — kanban-style columns (todo/doing/done) or list toggle
- MediaPicker — modal for selecting/uploading images
- CommentModeration — approve/delete queue
- SettingsForm — site name, tagline, storage config display

### 5.3 State Management (Pinia)

- useAuth store: user, isLoggedIn, isAdmin, login(), logout(), etchMe()
- useApp store: siteName, siteSettings (loaded from public settings endpoint)

Page-level data fetched via composables/composition API etch in onMounted — no global content store needed.

---

## 6. Deployment

### 6.1 Dockerfile (multi-stage)

`dockerfile
# Stage 1: Build frontend
FROM node:20-alpine AS frontend
WORKDIR /src
COPY frontend/ .
RUN npm ci && npm run build

# Stage 2: Build Go binary
FROM golang:1.24-alpine AS backend
WORKDIR /src
COPY . .
COPY --from=frontend /src/dist ./frontend/dist/
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /keido ./cmd/keido

# Stage 3: Runtime
FROM alpine:3.21
RUN adduser -D -h /app keido
WORKDIR /app
COPY --from=backend /keido .
USER keido
EXPOSE 8080
CMD ["./keido"]
`

### 6.2 docker-compose.yml

`yaml
services:
  keido:
    build: .
    ports:
      - ":8080"
    volumes:
      - ./data:/app/data
    environment:
      - KEIDO_STORAGE_DRIVER=
      - KEIDO_JWT_SECRET=
      - KEIDO_SITE_NAME=
      - KEIDO_ADDR=:8080
    restart: unless-stopped
`

### 6.3 Deploy to i.kd.do

1. git clone <repo> on VPS
2. Create .env with KEIDO_JWT_SECRET (generate: openssl rand -hex 32)
3. docker compose up -d --build
4. Configure nginx/Caddy on VPS to reverse-proxy i.kd.do → localhost:8080

---

## 7. Extensibility Points

- **Storage driver**: add new Storage implementations (S3, GCS, Azure Blob, Cloudflare R2) — one Go file + config block
- **Content types**: posts.type enum is extendable (e.g., link, gallery) — add UI template + minor API work
- **Task system**: can grow labels, assignees, subtasks — all additive to the 	asks table
- **Themes/frontend**: Vue SPA can be swapped or themed without touching backend
- **Database**: SQLite → Postgres migration path via Go migration tool (database/sql driver swap)

---

## 8. Assumptions

- Single user (or small trusted group) — no RBAC beyond is_admin flag in v1
- Markdown content, no WYSIWYG editor in v1 (code-editor-like Markdown with live preview)
- Comments are flat + one level of nesting (reply to comment, not reply to reply)
- Guest comments default to approval queue; logged-in users auto-approved
- No federation (ActivityPub), no RSS (add later if needed)
- No email integration in v1 (password reset, notifications deferred)
- Deployment target is a single VPS running Docker
- HTTPS handled by reverse proxy (nginx/Caddy) in front of the Docker container

---

## 9. Test Plan

- **Backend unit tests**: storage drivers, auth middleware, visibility gating, comment tree building
- **Backend integration tests**: SQLite-backed handler tests for CRUD on posts/tasks/comments, password unlock flow
- **Frontend**: component-level tests for CommentThread, UnlockPrompt, TaskBoard state transitions
- **E2E smoke**: public feed loads, password-protected post unlock, admin CRUD flow
- **Storage**: integration test running both local and S3 backends (local default, S3 via optional env flag)

---

## 10. Out of Scope (v1)

- RSS/Atom feeds
- Email notifications / password reset
- WYSIWYG editor
- Multi-user collaborative editing
- Federation (ActivityPub)
- Analytics / hit counters
- Plugin system
- Import from WordPress
