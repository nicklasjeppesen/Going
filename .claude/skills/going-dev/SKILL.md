---
name: going-dev
description: Use when building or changing features in an app made from the Going template (Go + github.com/nicklasjeppesen/going_internal) — new pages, controllers, routes, forms with validation, ORM models, SQL migrations, background jobs or websocket hubs. Gives the step-by-step recipe and the Going v0.1.5 pitfalls to avoid.
---

# Going development

Recipe for adding a feature to a Going app. Read `AGENTS.md` at the repo root first for the project
overview, conventions and the full list of framework gotchas.

## Verify your work

```bash
go build ./... && go vet ./... && go test ./...
go run main.go          # https://localhost:8443, needs .env and cert.pem/key.pem
```

Templates and Go code are loaded at startup: restart the app to see changes. CSS/JS under
`/assets/` are served from disk.

## Adding a feature (end-to-end)

### 1. Migration + model

1. `art make:migration <name>` (or create `internal/database/migrations/scripts/YYYYMMDDHHMMSS_<name>.sql`).
   Columns are `NOT NULL` with defaults (`''`/`0` = none); include `id INTEGER PRIMARY KEY AUTOINCREMENT`,
   `created_at` and `updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP`. SQLite can't drop a `CHECK`
   or change a column: rebuild the table (create `x_new`, copy, drop, rename) in a new migration.
2. `art make:model <Name>` or copy `internal/app/models/db/user.go`: embed `ActiveRecord[*Name]`,
   value-receiver `DB(ctx)` setting `Table`, `Columns`, `ParentDB`, and `columns()`. Don't change that pattern.
3. `art migrate` (the app also runs migrations at startup if `main.go` calls the driver's `Migrate`).

Writing: `new(Name).DB(ctx)` + set **every** field + `Save()` to insert; `Name{}.DB(ctx).Where("id", id).First()`,
change fields, `Update()` to update (`Save()` would insert a copy); `Delete()` to remove.
Queries with joins, counts, `LIKE` search or upserts go in `internal/app/service` with `database/sql` and
`?` placeholders — never string-built SQL.

### 2. Request struct + validation

```go
type ThingRequest struct {
	Name  string `form:"name" validate:"required,max=200"`
	Color string `form:"color" validate:"omitempty,oneof=red blue"`
}
```

Add messages to `internal/resources/rules/rules.json` under `field_messages.ThingRequest`
(`"Name.required": "…"`). Trim strings before `r.Validate()` when blank should fail.

### 3. Controller + route

```go
func (c *ThingController) Store(r RequestBody[requests.ThingRequest]) Result {
	if result := r.Validate(); result.HasError {
		return response.NewResponse().WithErrors(result.Errors).Back() // new Response: v0.1.5 shares state
	}
	// load/authorize, call the model or service, map errors to HTTP
	return Response.Redirect("/things/" + strconv.FormatInt(id, 10))
}
```

- Register in `internal/routes/web.go`: `webrouter.Post("/things", new(ThingController), "Store").Name("things.store")`.
  Use `new(X), "Action"` when the controller has a `Loader(deps...)` or per-request fields.
- Not found → `Fail.StatusNotFound("…")`; fetch calls → JSON with a status (422 for validation errors).
- Keep actions short (about 30 lines); logic lives on models, in services or in named helper functions.
- One controller per resource with only `Index`, `Create`, `Store`, `Show`, `Edit`, `Update`, `Destroy`;
  anything else gets its own controller (e.g. `ThingArchiveController.Store`).
- Declare structs at package level, never inside a function (also not anonymous structs for JSON).

### 4. Template

1. Add `internal/resources/views/<area>/<page>.tmpl` with `{{ define "area.page" }}…{{ end }}`; render
   with `View("area.page", Params{...})`. The layout is `base.tmpl`.
2. Forms: `method="post"`, `{{csrf_token .}}`, show errors from `.errors` when `.haserrors`.
3. Partials: `{{ define "shared.x" }}` and `{{component "shared.x" "Key" value …}}` — pass **every**
   key the partial reads (templates use `missingkey=error`).
4. Template functions go in `internal/app/providers/view/view.go`.
5. Prefer markup in templates; let JS fetch server-rendered HTML and toggle classes instead of building markup.

### 5. Background job

`art make:job <Name>`, return `jobs.Job{Title, Interval, Runner, TerminateAfter}`, register it in
`internal/app/jobs/base.go`. The scheduler first runs it after one interval; run it once at startup if
the data is needed immediately. Use `job.Ctx()` for HTTP calls and give clients a timeout.

### 6. Websocket hub

`art make:hub <Name>`, register in `internal/routes/socket.go` with `socketRouter.MapHub("/ws/x", &hubs.X{})`.

## Pitfalls checklist

- [ ] Updates use `Update()`, not `Save()`
- [ ] All fields set before `Save()` (no NULLs, CHECK constraints satisfied)
- [ ] Input validated before it reaches the ORM (SQL errors stop the server)
- [ ] No user input in `Select(query)`; parameterized SQL in services
- [ ] `With`/`WithErrors` on a new `response.NewResponse()`
- [ ] Every template/component key passed
- [ ] `{{csrf_token .}}` in forms, `csrf_token` in fetch bodies; pages rendered from a POST need the
      CSRF token copied into the context (Going only does it on GET)
- [ ] Actions short; only the seven resource actions per controller; no structs inside functions
- [ ] Never commit `.env`, `cert.pem`, `key.pem`, `internal/data/*.db`
