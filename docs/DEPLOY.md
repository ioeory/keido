# Keido Self-Hosting Guide

Keido v2 runs as three containers: **Caddy** (reverse proxy + TLS), **API** (Go backend), and **Web** (Vue SPA served by Nginx).

## Prerequisites

- Docker Engine 24+ and Docker Compose v2
- A domain name (optional; `localhost` works for local testing)
- OpenSSL or similar to generate secrets

## Quick Start

1. Copy the example environment file and edit it:

   ```bash
   cp deploy/.env.example deploy/.env
   ```

2. Set required values in `deploy/.env`:

   | Variable | Example | Notes |
   |----------|---------|-------|
   | `KEIDO_JWT_SECRET` | output of `openssl rand -hex 32` | **Required** — used to sign JWT cookies |
   | `SITE_HOST` | `blog.example.com` or `localhost` | Caddy site block hostname |
   | `KEIDO_SITE_NAME` | `My Blog` | Display name shown in the UI |
   | `KEIDO_API_IMAGE` | `ghcr.io/<owner>/keido-api:latest` | Override for GitLab or pinned tags |
   | `KEIDO_WEB_IMAGE` | `ghcr.io/<owner>/keido-web:latest` | Override for GitLab or pinned tags |

3. Create the Caddy config from the example:

   ```bash
   cp deploy/Caddyfile.example deploy/Caddyfile
   ```

4. Start the stack:

   ```bash
   docker compose -f deploy/docker-compose.yml --env-file deploy/.env up -d
   ```

5. Open `http://<SITE_HOST>/register` and create the first account — it becomes **admin** automatically.

## Architecture

```text
Internet → Caddy (:80 / :443)
              ├── /api/*, /media/* → api:8080
              └── /*               → web:80 (SPA)
```

- **SQLite** database and uploaded media live in the `keido_data` Docker volume (`/data` inside the API container).
- The web SPA is built with `VITE_API_BASE=/api` so all API calls use relative paths through Caddy.

## TLS / HTTPS

For a public domain, set `SITE_HOST` to your FQDN. Caddy obtains and renews Let's Encrypt certificates automatically when ports 80 and 443 are reachable from the internet.

For local development, keep `SITE_HOST=localhost` and use plain HTTP on port 80.

## Local WSL / Dev (build from source)

Use `sudo docker` if your user cannot access the Docker socket directly, or if the
`desktop-linux` context fails with `protocol not available` in WSL.

1. Prepare config (first time only):

   ```bash
   cp deploy/.env.example deploy/.env
   # Edit KEIDO_JWT_SECRET: openssl rand -hex 32
   cp deploy/Caddyfile.local deploy/Caddyfile
   ```

2. Start with helper scripts:

   ```bash
   chmod +x deploy/local-up.sh deploy/local-down.sh
   ./deploy/local-up.sh
   ```

   Or run compose directly:

   ```bash
   sudo docker compose \
     -f deploy/docker-compose.yml \
     -f deploy/docker-compose.local.yml \
     --env-file deploy/.env \
     up -d --build
   ```

3. Open **http://localhost:8888** (not port 80 — WSL/Windows often has a conflict on `:80`).

4. Stop:

   ```bash
   ./deploy/local-down.sh
   # or: sudo docker compose -f deploy/docker-compose.yml -f deploy/docker-compose.local.yml --env-file deploy/.env down
   ```

5. Logs:

   ```bash
   sudo docker compose -f deploy/docker-compose.yml -f deploy/docker-compose.local.yml logs -f
   ```

`deploy/docker-compose.local.yml` builds `keido-api:local` and `keido-web:local` from source instead of pulling GHCR images.

## Updating

Pull new images and recreate containers:

```bash
docker compose -f deploy/docker-compose.yml --env-file deploy/.env pull
docker compose -f deploy/docker-compose.yml --env-file deploy/.env up -d
```

Pin a specific release by setting image tags in `deploy/.env`, e.g. `ghcr.io/owner/keido-api:v1.0.0`.

## S3 / Object Storage

For production media storage on S3-compatible services (AWS S3, Cloudflare R2, MinIO):

1. Create a bucket and IAM credentials with **least privilege** (read/write on that bucket only).
2. In `deploy/.env`:

   ```env
   KEIDO_STORAGE_DRIVER=s3
   KEIDO_S3_ENDPOINT=https://<endpoint>
   KEIDO_S3_BUCKET=keido-media
   KEIDO_S3_REGION=auto
   KEIDO_S3_ACCESS_KEY=...
   KEIDO_S3_SECRET_KEY=...
   KEIDO_S3_PATH_STYLE=true   # usually true for MinIO / R2
   KEIDO_PUBLIC_URL=https://your-site.example.com
   ```

3. **Optional:** set `KEIDO_S3_PUBLIC_BASE` if objects are served directly from a CDN or public bucket URL. Otherwise `/media/*` is proxied through the API.

4. Recreate the API container:

   ```bash
   docker compose -f deploy/docker-compose.yml --env-file deploy/.env up -d api
   ```

5. **Verify:** upload an image in Studio → Media, publish a note with that image, and confirm `/media/...` loads on the public site.

Local MinIO for testing:

```bash
docker compose \
  -f deploy/docker-compose.yml \
  -f deploy/docker-compose.s3.yml \
  --env-file deploy/.env \
  up -d --build
```

## Pre-release Checklist

Before tagging `v*`:

- [ ] `cd api && go test ./...`
- [ ] `cd web && npm run build`
- [ ] Bootstrap admin registration works on a fresh volume
- [ ] Article + note publish, feed pagination, and theme settings persist after login
- [ ] If using S3: upload and public `/media/` access verified
- [ ] `KEIDO_JWT_SECRET` is set to a strong random value in production `.env`

CI (GitHub Actions) runs API tests and web build automatically on semver tag push; see `.github/workflows/release.yml`.

## Building from Source

Instead of pre-built images, build locally:

```bash
docker compose -f deploy/docker-compose.yml --env-file deploy/.env build
```

Add `build` contexts to `deploy/docker-compose.yml` or override images with locally tagged builds.

## Troubleshooting

| Symptom | Check |
|---------|-------|
| `404 page not found` on `http://localhost` | WSL/Windows port 80 conflict — use **http://localhost:8888** with `docker-compose.local.yml` |
| 502 on `/api/*` | `docker compose logs api` — JWT secret set? volume writable? |
| Blank page on routes | Web container running; Caddy proxies `/` to `web:80` |
| Cookies not persisting | Access site via the same host configured in `SITE_HOST` |

## Environment Reference

See `deploy/.env.example` for all supported variables. API configuration is loaded from environment variables documented in the [design spec](superpowers/specs/2026-06-19-keido-v2-design.md).
