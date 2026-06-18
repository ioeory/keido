# Keido v2 — Personal Blog & Meme Platform Design Spec

**Date:** 2026-06-19  
**Status:** Approved  
**License:** MIT

---

## 1. Summary

Keido v2 is an open-source, self-hosted content platform for blogs, short-form meme posts, threaded comments, and a lightweight task board. The system uses a **decoupled architecture**: a Go REST API and a Vue 3 SPA, deployed via Docker Compose with Caddy as reverse proxy.

Key capabilities:

- **Blog** (long-form Markdown) and **Meme** (short posts with optional images)
- **Comments** with single-level nesting; guest comments require moderation
- **Three-tier visibility** per post: `public`, `password`, `login`
- **Multi-author** small-circle model: authors join via admin-issued invite codes only
- **Task board** (Kanban) for admin and authors, optionally linked to posts
- **Extensible** storage (local → S3) and database (SQLite → Postgres) via repository interfaces

The project is published on **GitHub** as open source. Release images are built automatically on git tag push via **GitHub Actions** (GHCR) and **GitLab CI** (GitLab Container Registry).

---

## 2. Architecture

### 2.1 Runtime Topology

```text
Internet
   │
   ▼
┌─────────────┐
│   Caddy     │  :443 (TLS auto or manual)
│  (reverse)  │
└──────┬──────┘
       │
   ┌───┴───┐
   │       │
   ▼       ▼
/api/*   /*
┌────────┐ ┌────────┐
│ Go API │ │  Web   │
│ :8080  │ │ Nginx  │
└───┬────┘ │ :80    │
    │      └────────┘
    ▼
┌────────┐  ┌──────────┐
│ SQLite │  │ uploads  │
│ (volume)│  │ (volume) │
└────────┘  └──────────┘
```

### 2.2 Tech Stack

| Layer | Choice | Notes |
|-------|--------|-------|
| API | Go 1.24, Gin, sqlc, golang-migrate | Layered handler → service → repository |
| DB | SQLite v1 (WAL) | Repository interface; Postgres via config switch |
| Auth | JWT access (15m) + refresh (7d) | httpOnly cookies |
| Content | Markdown | Server render for API; client preview in editor |
| Storage | Interface (local / S3-compatible) | Config-driven |
| Frontend | Vue 3 + Vite + TS + Pinia + Vue Router | SPA |
| UI | Tailwind CSS 4 + Lucide icons | ui-ux-pro-max design tokens |
| Deploy | Docker Compose | caddy + api + web |
| CI/CD | GitHub Actions + GitLab CI | Tag-triggered image build & push |

### 2.3 Design Principles

- **Decoupled frontend/backend**: independent build, test, and deploy lifecycles
- **Zero external deps by default**: SQLite + local storage; single `docker compose up`
- **Pluggable persistence**: Repository + Storage interfaces; no schema lock-in to SQLite
- **OSS-first**: generic deployment docs; no hard-coded domain or vendor assumptions
- **Release via tags**: semver tags (`v*`) trigger reproducible container images

### 2.4 Monorepo Layout

```text
keido/
├── api/                      # Go backend
│   ├── cmd/server/
│   ├── internal/
│   │   ├── domain/
│   │   ├── repository/
│   │   ├── handler/
│   │   └── middleware/
│   ├── sql/                  # sqlc queries + migrations
│   └── Dockerfile
├── web/                      # Vue SPA
│   ├── src/
│   └── Dockerfile            # nginx:alpine + dist
├── deploy/
│   ├── docker-compose.yml
│   ├── docker-compose.prod.yml   # optional: pin image tags
│   └── Caddyfile.example
├── .github/
│   └── workflows/
│       └── release.yml       # tag → build & push to GHCR
├── .gitlab-ci.yml            # tag → build & push to GitLab CR
├── docs/
│   ├── DEPLOY.md
│   └── superpowers/specs/
├── LICENSE
└── README.md
```

---

## 3. Roles & Permissions

| Role | Capabilities |
|------|--------------|
| **guest** | View public posts; post comments (pending approval) |
| **member** | Registered without invite; view `login`-gated posts; comments auto-approved |
| **author** | CRUD own posts & tasks & media; view all content they are permitted to see |
| **admin** | Full site control: all posts, users, invites, comment moderation, settings |

**Author onboarding:** invite-only. Admin creates invite codes; registrants with a valid code become `author`. Open registration (without invite) creates `member` if enabled in settings.

**Bootstrap:** First registered user becomes `admin` when no admin exists in the system.

---

## 4. Data Model

### 4.1 Tables

#### `users`

| Column | Type | Notes |
|--------|------|-------|
| id | INTEGER PK | |
| username | TEXT UNIQUE | |
| password_hash | TEXT | bcrypt |
| display_name | TEXT | |
| role | TEXT | `admin`, `author`, `member` |
| created_at | TIMESTAMPTZ | |

#### `invites`

| Column | Type | Notes |
|--------|------|-------|
| id | INTEGER PK | |
| code | TEXT UNIQUE | URL-safe token, e.g. `inv_xxxx` |
| created_by | INTEGER FK → users | admin only |
| expires_at | TIMESTAMPTZ | default 7 days |
| used_at | TIMESTAMPTZ NULL | |
| used_by | INTEGER NULL FK → users | |
| created_at | TIMESTAMPTZ | |

#### `posts`

| Column | Type | Notes |
|--------|------|-------|
| id | INTEGER PK | |
| type | TEXT | `article`, `meme` |
| title | TEXT | optional for meme |
| slug | TEXT UNIQUE | globally unique |
| body | TEXT | Markdown |
| excerpt | TEXT | |
| cover_image | TEXT | storage_key |
| author_id | INTEGER FK → users | |
| status | TEXT | `draft`, `published` |
| visibility | TEXT | `public`, `password`, `login` |
| password_hash | TEXT NULL | bcrypt when visibility=password |
| tags | JSON/TEXT | `["tag1"]` |
| created_at / updated_at / published_at | TIMESTAMPTZ | |

#### `comments`

| Column | Type | Notes |
|--------|------|-------|
| id | INTEGER PK | |
| post_id | INTEGER FK | |
| parent_id | INTEGER NULL | single-level nesting only |
| author_user_id | INTEGER NULL FK | |
| author_name | TEXT | required for guests |
| author_email | TEXT NULL | |
| body | TEXT | |
| is_approved | INTEGER | guest=0, logged-in=1 |
| created_at | TIMESTAMPTZ | |

#### `tasks`

| Column | Type | Notes |
|--------|------|-------|
| id | INTEGER PK | |
| title | TEXT | |
| description | TEXT NULL | Markdown |
| status | TEXT | `todo`, `doing`, `done` |
| priority | TEXT | `low`, `medium`, `high` |
| owner_id | INTEGER FK → users | |
| post_id | INTEGER NULL FK | |
| due_date | DATE NULL | |
| created_at / updated_at | TIMESTAMPTZ | |

#### `media`

| Column | Type | Notes |
|--------|------|-------|
| id | INTEGER PK | |
| storage_key | TEXT UNIQUE | |
| mime_type | TEXT | |
| width / height | INTEGER NULL | |
| size | INTEGER | bytes |
| uploader_id | INTEGER FK → users | |
| post_id | INTEGER NULL FK | |
| created_at | TIMESTAMPTZ | |

#### `settings`

Key-value store: `site_name`, `site_tagline`, `allow_open_register`, `guest_comment_moderation`.

### 4.2 Repository Interface (SQLite ↔ Postgres)

Each domain exposes a Go interface implemented by sqlc-generated queries. Switching to Postgres requires:

1. Add Postgres migration files (golang-migrate)
2. Regenerate sqlc with Postgres dialect
3. Set `KEIDO_DB_DRIVER=postgres` and `KEIDO_DB_DSN`

---

## 5. API Design

Base path: `/api`  
Auth: JWT in httpOnly cookies (`access_token`, `refresh_token`)  
Password posts: HMAC unlock cookie `unlock_{post_id}`, 24h TTL

### 5.1 Public Routes

| Method | Path | Description |
|--------|------|-------------|
| GET | `/posts` | Paginated published public posts. Query: `type`, `tag`, `author`, `page`, `size` |
| GET | `/posts/:slug` | Single post; non-public returns 403 + visibility hint |
| POST | `/posts/:slug/unlock` | Body: `{password}` |
| GET | `/comments?post_id=` | Approved comment tree |
| POST | `/comments` | Guest comment (moderation queue) |
| GET | `/settings/public` | Site name, tagline |

### 5.2 Auth Routes

| Method | Path | Description |
|--------|------|-------------|
| POST | `/auth/register` | Body: `{username, password, display_name, invite_code?}` |
| POST | `/auth/login` | Sets JWT cookies |
| POST | `/auth/logout` | Clears cookies |
| POST | `/auth/refresh` | Silent access token refresh |
| GET | `/auth/me` | Current user |

### 5.3 Author Routes (role ≥ author)

CRUD for own `/author/posts`, `/author/tasks`, `/author/media`.

### 5.4 Admin Routes (role = admin)

Full post management, `/admin/users`, `/admin/invites`, `/admin/comments`, `/admin/settings`.

### 5.5 Permission Flow

```text
Request → AuthMiddleware (parse JWT + unlock cookies, never reject)
        → Handler checks post.visibility:
            public   → serve
            password → verify unlock cookie HMAC
            login    → require valid JWT (member/author/admin)
        → Resource ownership: admin OR owner_id == jwt.sub
```

### 5.6 Error Format

```json
{ "error": { "code": "FORBIDDEN", "message": "..." } }
```

---

## 6. Frontend Structure

### 6.1 Routes

| Path | Page | Auth |
|------|------|------|
| `/` | FeedPage | public |
| `/articles`, `/memes` | Filtered lists | public |
| `/p/:slug` | PostDetailPage | visibility gate |
| `/authors/:username` | AuthorProfilePage | public |
| `/login`, `/register` | Auth pages | public (`?invite=code`) |
| `/account` | AccountPage | login |
| `/studio/*` | Author workspace | author/admin |
| `/admin/*` | Admin panel | admin |

### 6.2 Pinia Stores

- `useAuthStore`: user, roles, login/logout/register/fetchMe
- `useAppStore`: site settings, theme (light/dark/system)

Page data fetched via composables; no global content store.

### 6.3 UI Design System (ui-ux-pro-max)

| Dimension | Choice |
|-----------|--------|
| Style | Swiss Modernism 2.0 — 12-column grid, rational spacing |
| Colors | Background `#FAFAFA`, Primary `#18181B`, Accent `#EC4899` |
| Typography | Heading: Caveat; Body: Quicksand |
| Icons | Lucide Vue (no emoji as icons) |
| Dark mode | Full support via `data-theme` + CSS variables |
| a11y | 4.5:1 contrast, visible focus rings, 44px touch targets, form labels |

Design tokens live in `web/src/styles/tokens.css`.

---

## 7. Deployment

### 7.1 Self-Hosted (Generic)

Users deploy with Docker Compose. No domain is hard-coded; `Caddyfile.example` uses `{host}` placeholder.

```yaml
# deploy/docker-compose.yml
services:
  caddy:
    image: caddy:2-alpine
    ports: ["80:80", "443:443"]
    volumes:
      - ./Caddyfile:/etc/caddy/Caddyfile
      - caddy_data:/data
    depends_on: [api, web]
    restart: unless-stopped

  api:
    image: ${KEIDO_API_IMAGE:-ghcr.io/OWNER/keido-api:latest}
    environment:
      KEIDO_ADDR: ":8080"
      KEIDO_DB_DRIVER: sqlite
      KEIDO_DB_DSN: /data/keido.db
      KEIDO_JWT_SECRET: ${KEIDO_JWT_SECRET:?required}
      KEIDO_DATA_DIR: /data
    volumes: [keido_data:/data]
    restart: unless-stopped

  web:
    image: ${KEIDO_WEB_IMAGE:-ghcr.io/OWNER/keido-web:latest}
    restart: unless-stopped

volumes:
  keido_data:
  caddy_data:
```

```caddyfile
# deploy/Caddyfile.example
{$SITE_HOST} {
    encode gzip zstd
    handle /api/* { reverse_proxy api:8080 }
    handle /media/* { reverse_proxy api:8080 }
    handle { reverse_proxy web:80 }
}
```

### 7.2 Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `KEIDO_JWT_SECRET` | yes | — | `openssl rand -hex 32` |
| `KEIDO_SITE_NAME` | no | Keido | Display name |
| `KEIDO_DB_DRIVER` | no | sqlite | `postgres` for PG |
| `KEIDO_DB_DSN` | no | /data/keido.db | Connection string |
| `KEIDO_STORAGE_DRIVER` | no | local | `s3` optional |
| `SITE_HOST` | no | localhost | Caddy site block |
| `KEIDO_API_IMAGE` | no | ghcr.io/.../keido-api:latest | Override for GitLab images |
| `KEIDO_WEB_IMAGE` | no | ghcr.io/.../keido-web:latest | Override for GitLab images |

### 7.3 Quick Start (from release images)

```bash
cp deploy/.env.example deploy/.env
# Edit KEIDO_JWT_SECRET and SITE_HOST
docker compose -f deploy/docker-compose.yml up -d
```

First visit `/register` to create the bootstrap admin account.

---

## 8. CI/CD — Tag-Triggered Image Builds

Both pipelines trigger **only on version tags** matching semver: `v*.*.*` (e.g. `v1.0.0`, `v1.2.3-rc1`).

### 8.1 Images Produced

| Image | Dockerfile | Registry (GitHub) | Registry (GitLab) |
|-------|------------|-------------------|-------------------|
| `keido-api` | `api/Dockerfile` | `ghcr.io/<owner>/keido-api` | `registry.gitlab.com/<group>/keido/api` |
| `keido-web` | `web/Dockerfile` | `ghcr.io/<owner>/keido-web` | `registry.gitlab.com/<group>/keido/web` |

Each tag push produces:

- `:<tag>` — e.g. `v1.0.0`
- `:latest` — only on stable semver tags (no `-rc`/`-beta` suffix)

### 8.2 GitHub Actions (`.github/workflows/release.yml`)

**Trigger:**

```yaml
on:
  push:
    tags: ['v*']
```

**Jobs:**

1. **test** — run `go test ./...` in `api/`; `npm ci && npm run build` in `web/`
2. **build-api** — build & push `api/Dockerfile` to GHCR
3. **build-web** — build & push `web/Dockerfile` to GHCR

**Auth:** `GITHUB_TOKEN` with `packages: write` permission.

**Tags applied:**

```text
ghcr.io/${{ github.repository_owner }}/keido-api:${{ github.ref_name }}
ghcr.io/${{ github.repository_owner }}/keido-api:latest   # if stable
ghcr.io/${{ github.repository_owner }}/keido-web:${{ github.ref_name }}
ghcr.io/${{ github.repository_owner }}/keido-web:latest  # if stable
```

**Build args (web):** `VITE_API_BASE=/api` baked at build time (relative path; Caddy proxies).

### 8.3 GitLab CI (`.gitlab-ci.yml`)

**Trigger:**

```yaml
workflow:
  rules:
    - if: $CI_COMMIT_TAG =~ /^v\d+\.\d+\.\d+/
```

**Stages:** `test` → `build` → `release`

**Jobs:**

| Job | Stage | Action |
|-----|-------|--------|
| `test:api` | test | `go test ./...` |
| `test:web` | test | `npm ci && npm run build` |
| `build:api` | build | kaniko or docker build → GitLab CR |
| `build:web` | build | kaniko or docker build → GitLab CR |

**Registry paths:**

```text
$CI_REGISTRY_IMAGE/api:$CI_COMMIT_TAG
$CI_REGISTRY_IMAGE/api:latest
$CI_REGISTRY_IMAGE/web:$CI_COMMIT_TAG
$CI_REGISTRY_IMAGE/web:latest
```

GitLab provides `CI_REGISTRY_USER` / `CI_REGISTRY_PASSWORD` automatically.

### 8.4 Release Workflow (Maintainer)

```bash
git tag v1.0.0
git push origin v1.0.0        # triggers GitHub Actions
git push gitlab v1.0.0        # triggers GitLab CI (if mirrored)
```

GitHub Releases (optional v1.1): Actions job creates release notes from changelog on stable tags.

### 8.5 CI Secrets Required

| Platform | Secret | Purpose |
|----------|--------|---------|
| GitHub | (none for GHCR) | `GITHUB_TOKEN` is automatic |
| GitLab | (none for GitLab CR) | Built-in registry credentials |
| Both | Optional `CODECOV_TOKEN` | Coverage upload (future) |

---

## 9. Extensibility

- **Storage driver**: add S3/R2/GCS implementations behind `Storage` interface
- **Content types**: extend `posts.type` enum + new card components
- **Tasks**: add labels, subtasks, assignees to `tasks` table
- **Database**: Postgres via repository swap + migrations
- **Themes**: CSS variables in frontend; no backend changes
- **RSS**: add `/feed.xml` handler (read-only)

---

## 10. Out of Scope (v1)

- WordPress import
- Email notifications / password reset
- WYSIWYG editor
- ActivityPub federation
- Open registration as author (invite-only)
- Multi-level comment nesting
- Plugin system
- Analytics

---

## 11. Test Plan

| Layer | Scope |
|-------|-------|
| API unit | auth, visibility gating, invite flow, role checks |
| API integration | SQLite CRUD, password unlock, comment tree |
| Frontend component | CommentThread, UnlockPrompt, TaskBoard |
| E2E smoke | bootstrap admin → invite → author post → comment → moderate |
| CI | test jobs must pass before image push |

---

## 12. Open Source Checklist

- [ ] `LICENSE` (MIT recommended)
- [ ] `README.md` with features, screenshots, quick start
- [ ] `CONTRIBUTING.md` with dev setup and tag release process
- [ ] `docs/DEPLOY.md` generic self-host guide
- [ ] `.env.example` with all variables documented
- [ ] GitHub issue templates / PR template (optional v1.1)
- [ ] Container images public on GHCR; GitLab CR public if mirrored
