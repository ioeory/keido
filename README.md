# Keido

Self-hosted blog and meme platform with comments, invite-only authors, and a lightweight task board.

**License:** [MIT](LICENSE)

## Features

- **Blog & Meme posts** — long-form Markdown blogs and short meme posts with optional images
- **Comments** — single-level threading; guest comments require moderation
- **Visibility tiers** — `public`, `password`, or `login`-gated content per post
- **Multi-author** — authors join via admin-issued invite codes
- **Task board** — Kanban-style board for admin and authors
- **Self-hosted** — SQLite + local storage by default; S3-compatible object storage optional
- **Decoupled stack** — Go REST API + Vue 3 SPA behind Caddy

## Quick Start (Docker Compose)

```bash
cp deploy/.env.example deploy/.env
# Edit KEIDO_JWT_SECRET (openssl rand -hex 32) and SITE_HOST
cp deploy/Caddyfile.example deploy/Caddyfile
docker compose -f deploy/docker-compose.yml --env-file deploy/.env up -d
```

Visit `/register` to create the bootstrap admin account.

See [docs/DEPLOY.md](docs/DEPLOY.md) for TLS, updates, and troubleshooting.

## Development Setup

### API (Go 1.24)

```bash
cd api
go test ./...
go run ./cmd/server
```

The API listens on `:8080` by default. Data is stored under `./data/`.

### Web (Vue 3 + Vite)

```bash
cd web
npm ci
npm run dev
```

Vite dev server proxies `/api` and `/media` to `http://localhost:8080`.

### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `KEIDO_JWT_SECRET` | random (dev) | JWT signing secret — **set in production** |
| `KEIDO_ADDR` | `:8080` | API listen address |
| `KEIDO_DATA_DIR` | `data` | SQLite DB and uploads directory |
| `KEIDO_SITE_NAME` | `Keido` | Site display name |
| `KEIDO_STORAGE_DRIVER` | `local` | `local` or `s3` |
| `KEIDO_S3_*` | — | S3 endpoint, bucket, keys (see `.env.example`) |

Full deployment variables are documented in [deploy/.env.example](deploy/.env.example).

### Object storage (S3 / MinIO / R2)

Set `KEIDO_STORAGE_DRIVER=s3` and configure bucket credentials in `deploy/.env`. Media URLs default to `/media/...` (API proxies from object storage). For a public CDN or bucket URL, set `KEIDO_S3_PUBLIC_BASE` or `KEIDO_PUBLIC_URL`.

Local MinIO stack (optional):

```bash
docker compose -f deploy/docker-compose.yml -f deploy/docker-compose.s3.yml --env-file deploy/.env up -d
```

## Release Process

1. Ensure `go test ./...` (in `api/`) and `npm run build` (in `web/`) pass.
2. Tag a semver release:

   ```bash
   git tag v1.0.0
   git push origin v1.0.0
   ```

3. CI builds and pushes container images:
   - **GitHub Actions** → `ghcr.io/<owner>/keido-api` and `keido-web`
   - **GitLab CI** → `$CI_REGISTRY_IMAGE/api` and `/web`

Stable tags (no `-rc`/`-beta` suffix) also receive the `:latest` tag.

## Project Layout

```text
keido/
├── api/          Go REST API
├── web/          Vue 3 SPA
├── deploy/       Docker Compose + Caddy config
├── docs/         Deployment and design docs
└── LICENSE       MIT
```

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for development workflow and release steps.
