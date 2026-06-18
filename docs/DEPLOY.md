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

## Updating

Pull new images and recreate containers:

```bash
docker compose -f deploy/docker-compose.yml --env-file deploy/.env pull
docker compose -f deploy/docker-compose.yml --env-file deploy/.env up -d
```

Pin a specific release by setting image tags in `deploy/.env`, e.g. `ghcr.io/owner/keido-api:v1.0.0`.

## Building from Source

Instead of pre-built images, build locally:

```bash
docker compose -f deploy/docker-compose.yml --env-file deploy/.env build
```

Add `build` contexts to `deploy/docker-compose.yml` or override images with locally tagged builds.

## Troubleshooting

| Symptom | Check |
|---------|-------|
| 502 on `/api/*` | `docker compose logs api` — JWT secret set? volume writable? |
| Blank page on routes | Web container running; Caddy proxies `/` to `web:80` |
| Cookies not persisting | Access site via the same host configured in `SITE_HOST` |

## Environment Reference

See `deploy/.env.example` for all supported variables. API configuration is loaded from environment variables documented in the [design spec](superpowers/specs/2026-06-19-keido-v2-design.md).
