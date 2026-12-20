---
name: running-in-production
description: Runs a Going app in a container or behind a reverse proxy — TLS, ports, cgo for SQLite, files read from disk, the data folder, health checks, secrets from the environment, and deploying. Use when writing a Dockerfile, deploying, or changing how the app starts.
---

# Running in production

Going's docs: `.agents/skills/writing-going-apps/scripts/going-docs.sh app`.

- **TLS**: `app.NewApp()` always sets `UseTLS = true` (checked against v0.1.18), and locally the app runs HTTPS with
  `cert.pem`/`key.pem` in the repo root (`art make:cert localhost`, or `mkcert` for a trusted one). Behind a reverse
  proxy that terminates HTTPS (Docker hosts, PaaS), set it from the environment after `NewApp()`:
  `app.UseTLS = os.Getenv("APP_TLS") != "false"`, and map the platform's `PORT` to `APP_PORT`.
- **`.env` must exist** (Going stops without it; an empty one is fine in a container). Read secrets (`APP_KEY`, API
  keys, mail passwords) from the environment; never bake them into the image or commit them. Make `APP_KEY` with
  `openssl rand -hex 32`, and keep it: it signs and encrypts.
- **SQLite needs cgo** (`mattn/go-sqlite3`): build with `CGO_ENABLED=1` on an image with `gcc musl-dev`
  (`golang:<version>-alpine`).
- **Files are read from disk relative to the working directory**: copy `internal/resources` and
  `internal/database/migrations` next to the binary, and start it from that folder.
- Install `tzdata` in the final image if the app uses `time.LoadLocation`.
- Keep the database and uploads in a mounted data folder (e.g. `DATA_DIR=/data`, `DB_PATH`, `UPLOAD_DIR`), with
  SQLite in WAL mode and a busy timeout (`?_journal_mode=WAL&_busy_timeout=5000`).
- Add a `/health` route that answers without login.
- Migrations run at start-up: test a new one on a copy of the production database first.
- Never deploy a local `replace` of going_internal.
- After a deploy, check the health route and a page or two, and the logs for 500s.
