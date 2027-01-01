# AGENTS.md

This is the **Going starter template**: a minimal app on the Going framework
(`github.com/nicklasjeppesen/going_internal` **v0.1.33**), a Laravel/Rails-inspired Go web framework. New projects
copy this template and rename the module (`myapp`). It ships with a router (controllers, named routes, groups,
middleware groups, before/after actions), Go templates with a base layout and `{{component}}` partials, an
ActiveRecord-style ORM on SQLite (or PostgreSQL) with SQL migrations, validation from `validate` tags with messages in
`rules.json`, login with database sessions (`AuthMiddleware`) and CSRF, websocket hubs, a job scheduler, Swagger docs and the `art` CLI. Go module: `myapp`,
Go 1.27.

The sample code follows the skills below and is the place to copy from: `usermodel` (a model that saves itself,
with `doc.go`), `forms.RegistrationForm`, `auth.SessionController`/`RegistrationController` (CRUD actions only),
named routes in `web.go`, `{{route}}` in the views, and tests in `internal/tests` (`testdb`, model, every page,
route names, architecture).

## Project layout

```
main.go                                  bootstrap: app, routes, custom rules, jobs, swagger, Start()
cmd/cli/art/                             the art CLI (commands come from Going's super/cli)
internal/routes/                         web.go (pages, groups), api.go (the /api group), socket.go (hubs)
internal/app/providers/                  container (DI), route (routers + middleware groups), rule, view (template funcs)
internal/app/http/controller/            controllers (auth/, admin/, api/); controller_base.go = View, Response, Fail,
                                         Params, Result, NotFoundOr, ServerError
internal/app/http/middleware/            groups.go (WebMiddlewareGroup: CORS, logging, CSRF, AuthMiddleware),
                                         auth.go (login and publicRoutes), csrf.go, handlers.go
internal/app/current/                    the logged-in user in the request context (current.User, current.UserID)
internal/app/http/requests/              request structs that aren't a model's form (create as needed)
internal/app/http/hubs/                  websocket hubs
internal/app/models/db/                  ORM rows and relations (user.go is the reference)
internal/app/models/<area>/              rich models: row + behaviour, save themselves, publish events (user/ is the example)
internal/app/forms/                      <Model>Form: the fields a user may send, every rule as a tag
internal/app/events/                     domain events per area, listeners (create as needed)
internal/app/contracts/, infrastructure/ interfaces the container hands out, and the outside world behind them (Logger)
internal/app/helper/                     presentation helpers (create as needed)
internal/app/jobs/                       base.go: RegisterJobs; one file per job
internal/config/                         optional DB connections, CORS
internal/database/migrations/scripts/    YYYYMMDDHHMMSS_name.sql
internal/resources/                      views (base.tmpl, shared/), assets (css, js), rules/rules.json, templates/errors
internal/tests/                          tests, mirroring internal/app/
docs/                                    Swagger
.agents/skills/                          the skills below (also linked from .claude/skills); going-skills.json beside it
                                         is art skills:update's record of the general ones
```

## Commands

| Task | Command |
| --- | --- |
| Install the CLI | `go install ./cmd/cli/art` |
| Run (HTTPS on `APP_PORT`, default :8443) | `go run main.go` |
| Build | `go build -o myapp .` |
| Everything that must be green: format, vet, tests | `art check` |
| Every route with its middleware, or those with a text in them | `art route:list [text]` |
| Migrations / new migration | `art migrate` / `art make:migration <name>` |
| Undo the last migrations / see what has run | `art migrate:rollback [--step=N]` / `art migrate:status` |
| Generators | `art make:controller`, `make:apicontroller`, `make:model`, `make:middleware`, `make:job`, `make:hub` |
| Update Going, `art` and the general skills / a key for encrypted columns in `.env` | `art update [version]` / `art key:encryption [--rotate]` |
| Only the general skills, of the version in `go.mod` | `art skills:update [--force]` |
| Self-signed certificate | `art make:cert localhost` (or `mkcert -cert-file cert.pem -key-file key.pem localhost`) |
| Going docs for the installed version | `.agents/skills/writing-going-apps/scripts/going-docs.sh [package]` |

Going stops without `.env` or without an `APP_KEY` in it: copy `example.env` to `.env` and set the key (`openssl rand -hex 32`).
The app always runs HTTPS with `cert.pem`/`key.pem` in the repo root. Start it from the repo root: views, assets and
migrations are read relative to it.

## Conventions

- **Check the installed Going docs first.** Never guess a Going API from Laravel, Rails or another Go framework:
  use `going-docs.sh` (the `writing-going-apps` skill) to read the README and `go doc` of the version in `go.mod`.
- **Vanilla Rails is plenty**: no services, repositories, commands or read interfaces. A model is a row plus
  behaviour, saves itself and publishes its domain events in the same transaction; reads are plain functions in the
  model package that return the model. Behaviour belongs in the model, not the controller.
- **Controllers have only CRUD actions** (`Index`, `Create`, `Store`, `Show`, `Edit`, `Update`, `Destroy`) and only
  do HTTP; anything else is a new controller for that resource. Keep actions short.
- **Every address comes from a named route** (`route.MustURL`, `route.To`, `RedirectRoute(…).Param/.Query/.Fragment`,
  `c.Route`, `{{route}}`), never from strings.
- **ORM first; raw SQL only in `internal/app/infrastructure`** behind an interface in `contracts`.
- Things that belong to a parent (a team, a tenant) are looked up inside that parent; who sees what is one model
  function, applied wherever things are read.
- Imports go one way (`models/db`, `current`, `forms` ← models ← `helper` ← listeners ← container ← controllers).
- Descriptive names (`post`, `list`, not `p`, `l`). No types inside functions.
- When a convention becomes a rule, keep it in a test that reads the code (`testing-going-apps`), and change the
  test, this file and `project-rules` together.

## Never

- Commit `.env`, `cert.pem`, `key.pem`, `internal/data/*.db`, uploads or `tmp/`; log secrets.
- Commit or deploy a local `replace` of going_internal, or change going_internal from an app.
- Edit a migration that has run; a change is a new migration. Roll back a real database without asking.
- Rename something that is stored: an `EventName`, a listener's name (pin it with `events.Name`), a permission or an
  activity action.
- Fetch a URL the client supplied, or render outside HTML directly in a page.
- Use Going's `row.Select(query)` with user input.
- Edit a general skill in an app: they are replaced when Going is updated. What is special for the app goes in `project-rules`.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas. **`project-rules` is this app's own**: its
words, roles, stored names, services and exceptions. Read it before changing anything; where it disagrees with a general
skill, it wins.

`websockets` is general too, but not in a released Going yet; once it is, `art update` keeps it up to date and it belongs
in the list below: real-time pages from hub to `socket.js` — login check, rooms, sending from a controller, connecting
again, and a complete example with its test.

The rest are general. They come with Going and follow the version in `go.mod`:

- `building-features` — From a wish to a checked feature: what to ask, a short plan, one part at a time, looking at the
  pages, finding a fault, and what to ask before doing. Start here for anything new.
- `writing-going-apps` — Finding the installed Going docs (`going-docs.sh`), layers, where things live,
  controllers, dependency injection, and the end-to-end recipe for a new feature.
- `database-and-models` — ORM rows, casts, encrypted columns, soft delete, callbacks, rich models that save themselves, reads and
  pagination, transactions, SQL migrations with rollback and the Going ORM gotchas.
- `routes-and-urls` — `web.go` and groups, action parameters by position, and named routes everywhere.
- `validation-and-forms` — `forms.<Model>Form` with every rule as a tag, custom rules and `rules.json` messages.
- `auth-and-security` — Login and database sessions, public routes, CSRF work-arounds, permissions, data that belongs to someone,
  public pages, rate limits, secrets, outside requests and untrusted HTML.
- `events-and-jobs` — Domain events and the outbox, listeners, an activity log, background jobs (at an interval
  or at fixed times, such as every night), websocket hubs, and logging with `slog`.
- `testing-going-apps` — The test layout, model and listener tests, the route-name and smoke tests, architecture
  rules and a separate test instance.
- `templates-and-frontend` — Go templates and components, forms with errors, htmx, `app.js`, themed CSS, rich text
  and accessibility.
- `running-in-production` — TLS behind a proxy, cgo for SQLite, files on disk, the data folder, health, secrets and log
  settings.
- `upgrading-going` — Bumping going_internal (or trying a local `replace`), reading what changed, and verifying.
