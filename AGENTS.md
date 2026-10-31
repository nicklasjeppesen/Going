# AGENTS.md

Guidance for AI coding agents working in this repository.

## Project overview

This is the **Going starter template**: a minimal app built on the Going framework
(`github.com/nicklasjeppesen/going_internal`), a Laravel/Rails-inspired Go web framework. New projects
are created by copying this template and renaming the module (`myapp`). It ships with:

- Router with controllers, route names, groups, middleware groups and before/after actions
- Go templates (`.tmpl`) with a base layout and `{{component}}` partials
- ActiveRecord-style ORM on SQLite (default) or PostgreSQL, with timestamped SQL migrations
- Validation through `RequestBody[T]` + `validate` tags, messages in `rules.json`
- JWT auth (`r.Auth()`, `middleware.JWTMiddleware`) and CSRF middleware
- Websocket hubs, a background job scheduler, optional Swagger docs
- The `art` CLI (cobra) for generators and migrations

Go module: `myapp`, Go 1.27, Going **v0.1.5** (see "Going versions" below).

## Commands

| Task | Command |
| --- | --- |
| Install the CLI | `go install ./cmd/cli/art` |
| Run the app (HTTPS on `APP_PORT`, default :8443) | `go run main.go` |
| Build | `go build -o myapp .` |
| Run migrations | `art migrate` |
| New migration | `art make:migration <name>` |
| Generators | `art make:controller`, `make:apicontroller`, `make:model`, `make:middleware`, `make:job`, `make:hub` |
| Self-signed certificate | `art make:cert localhost` (or `mkcert -cert-file cert.pem -key-file key.pem localhost`) |
| Tests | `go test ./...` |

Notes:

- The app **always runs HTTPS** with `cert.pem`/`key.pem` in the repo root. Browsers warn about a
  self-signed cert; use `mkcert` for a locally trusted one.
- Going loads `.env` at startup and stops if it is missing. Copy `example.env` to `.env` and set `APP_KEY`
  (e.g. `openssl rand -hex 32`).
- Start the app from the repo root: views, assets and migrations are found relative to it.
- Static files are served from `internal/resources/assets` at `/assets/` (with `Service-Worker-Allowed: /`,
  so a service worker in `/assets/js/` can use root scope).

## Project structure

```
main.go                                  bootstrap: app, routes, custom rules, jobs, swagger, Start()
cmd/cli/art/                             `art` CLI (commands come from Going's super/cli)
internal/routes/                         web.go (web routes), api.go, sample.go (prefixed group), socket.go (hubs)
internal/app/providers/route/            routeservice.go: builds routers, adds middleware groups, registers routes
internal/app/providers/container/        DI container; Loader(...) arguments are resolved from here
internal/app/providers/view/             custom template functions
internal/app/providers/rule/             custom validation rules (registered in main.go)
internal/app/http/controller/            controllers; controller_base.go has View, Response, Fail, Params, Result
internal/app/http/controller/auth/       login/register/password controllers
internal/app/http/middleware/            groups.go (WebMiddlewareGroup: CORS, logging, CSRF), handlers.go
internal/app/http/requests/              request structs with validate tags
internal/app/http/hubs/                  websocket hubs
internal/app/models/db/                  ORM models (user.go is the reference)
internal/app/service/                    services (queries the ORM can't express, business logic)
internal/app/jobs/                       base.go: RegisterJobs; one file per job
internal/config/                         optional custom DB connections
internal/database/migrations/scripts/    YYYYMMDDHHMMSS_name.sql
internal/resources/views/                base.tmpl, pages, shared/ partials
internal/resources/assets/               css/js
internal/resources/rules/rules.json      validation messages (default + per request struct)
internal/resources/templates/errors/     500.html
internal/tests/                          tests
```

## Conventions

- **Controllers** embed `ControllerBase` and return `Result` (`func(http.ResponseWriter, *http.Request)`).
  Render with `View("folder.name", Params{...})` (the name is the `{{ define }}` name, e.g. `auth.login`),
  JSON with `Response.PrintJson(v, status)`, redirects with `Response.Redirect(url)` / `.Back()`, errors
  with `Fail.StatusNotFound(...)` etc.
- **Action signatures** are injected by the router: `(r Request)`, `(r RequestBody[T])`, route parameters
  by position (`func (c *X) Show(r Request, id int)` for `/{id}`), or nothing. A controller registered as
  `new(X), "Action"` gets a fresh instance per request and its `Loader(deps...)` is called with
  dependencies from the container; per-request fields are only safe there. A method value
  (`x.Action`) shares one instance — never keep request state in its fields.
- **Before/after actions**: in `Loader`, `c.AddBeforeAction(fn).Only(...)/.Except(...)` and
  `c.AddAfterAction(fn)` (see `home_controller.go`). A before action returns `false` to stop.
- **Routes**: `webrouter.Get/Post(path, controller, "Action").Name("area.action")`, groups with
  `webrouter.Group("/prefix")`, per-route middleware with `.AddMiddleware(...)`. Go 1.22 mux patterns:
  `/{$}` is the exact root. Plain HTML forms only GET/POST, so a form-driven delete is `POST …/delete`.
- **Request input**: decode bodies with `RequestBody[T]` and check `r.Validate()`
  (`result.HasError`, `result.Errors`). Form fields need `form:"name"` tags, JSON needs `json` tags.
  Messages live in `internal/resources/rules/rules.json` (`default_messages` + `field_messages` keyed by
  struct name). Custom rules go in `providers/rule`. Read query values with `r.R.URL.Query()` on v0.1.5.
- **Models** follow `models/db/user.go` exactly: struct embeds `ActiveRecord[*Model]`, a value-receiver
  `DB(ctx)` that sets `Table`, `Columns` and `ParentDB`, and a `columns()` map. Query with
  `Model{}.DB(ctx).Where("id", id).First()` (`IsEmpty()` when not found), `.Get()`, `.OrderBy(...)`.
- **Migrations** are plain SQL in `internal/database/migrations/scripts/`, one file per change, never
  edited after they have run. Every ORM table has `id`, `created_at`, `updated_at`.
- **Templates** run with `missingkey=error`: every key a template or `{{component "x" "Key" val}}` reads
  must be passed, also `false`/empty ones. Custom functions go in `providers/view/view.go`.
- **CSRF** is in the web middleware group. Forms include `{{csrf_token .}}`; JS `fetch` POSTs send
  `csrf_token` in the body (form-encoded or JSON).
- **Jobs**: return a `jobs.Job{Title, Interval, Runner, TerminateAfter}` and register it in
  `RegisterJobs`. Use `job.Ctx()` for cancellation.

## Going v0.1.5 gotchas (IMPORTANT)

Found while building apps on this template. Work around them as described:

- **`Save()` always inserts**, also on a record loaded with `First()`. Use `Update()` to change an
  existing row, and look up by natural key before inserting to upsert.
- **The ORM writes every column and cannot write NULL.** Make optional columns `NOT NULL` with `''` or
  `0` meaning "none", and set every field (including enum-like ones) before `Save()`, or a `CHECK` fails.
- **SQL errors in the ORM stop the whole server** (`log.Fatal`). Validate input before writing.
- **`Select(query)` takes no parameters.** Never build SQL from user input with it; put joins, counts,
  search and upserts in a service using `database/sql` with `?` placeholders.
- **The shared `Response` remembers `With`/`WithErrors` between requests.** Create a new one per call:
  `response.NewResponse().WithErrors(errs).Back()`.
- **The CSRF cookie is set without `Path`**, so it only applies under the path where it was created and
  POSTs to other paths fail with 401. Set it again on `Path=/` in a small middleware.
- **The scheduler runs a job only after its first interval.** Run it once yourself at startup if the data
  is needed right away.

## Going versions

The template pins v0.1.5. Newer versions (v0.1.11 is used in g-connect) add, among others:
`request.Param/ParamInt/ParamInt64`, `request.PageNumber()` + `query.Paginate(page, perPage)`,
`middleware.RateLimit`, security headers and a `Response` that returns a copy from `With`/`WithErrors`.
When upgrading, run `go get github.com/nicklasjeppesen/going_internal@<version>`, build, run the tests
and remove workarounds above that the new version makes unnecessary.

## Security

- Never commit `.env`, `cert.pem`, `key.pem` or `internal/data/*.db`; never log secrets.
- Routes that touch personal data use `JWTMiddleware`.
- Never send requests to URLs supplied by the client (SSRF); validate against an allow list.
- Escape everything in templates; only use `template.HTML` for markup you built from escaped parts.

## Verify your work

```bash
go build ./... && go vet ./... && go test ./...
go run main.go   # then open https://localhost:8443
```
