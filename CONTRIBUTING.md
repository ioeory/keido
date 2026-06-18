# Contributing to Keido

Thank you for your interest in Keido! This project is licensed under the [MIT License](LICENSE).

## Development Environment

### Prerequisites

- Go 1.24+
- Node.js 20+
- Docker (optional, for full-stack testing)

### API

```bash
cd api
go test ./...
go run ./cmd/server
```

Configuration is loaded from environment variables (see `api/internal/config/config.go`). For local development, defaults use `./data/` for SQLite and uploads.

### Web

```bash
cd web
npm ci
npm run dev      # dev server with API proxy
npm run build    # production build
```

### Full Stack Locally

Run the API on `:8080`, then start the web dev server — Vite proxies API requests automatically.

Alternatively, use the deploy stack with locally built images by customizing `deploy/docker-compose.yml`.

## Pull Requests

1. Fork the repository and create a feature branch from `main` (or the active development branch).
2. Keep changes focused — one logical change per PR.
3. Run tests before submitting:

   ```bash
   cd api && go test ./...
   cd web && npm run build
   ```

4. Describe what changed and why in the PR body.

## Tag Release Process (Maintainers)

Keido publishes container images on semver git tags.

1. Merge release-ready changes to the default branch.
2. Verify tests pass locally.
3. Create and push a tag:

   ```bash
   git tag v1.0.0
   git push origin v1.0.0
   ```

4. **GitHub Actions** (`.github/workflows/release.yml`) triggers on `v*` tags:
   - Runs API tests and web build
   - Pushes `ghcr.io/<owner>/keido-api:<tag>` and `keido-web:<tag>`
   - Adds `:latest` for stable tags (no pre-release suffix)

5. **GitLab CI** (`.gitlab-ci.yml`) triggers on tags matching `v*.*.*`:
   - Same test gate
   - Pushes `$CI_REGISTRY_IMAGE/api:<tag>` and `/web:<tag>`

6. Update deployment configs to pin the new tag if desired.

## Code Style

- **Go:** standard `gofmt`; follow existing handler → service patterns in `api/`.
- **Vue/TS:** match existing component and store conventions in `web/src/`.
- Avoid drive-by refactors unrelated to your change.

## Questions

Open a GitHub issue for bugs, feature requests, or deployment questions.
