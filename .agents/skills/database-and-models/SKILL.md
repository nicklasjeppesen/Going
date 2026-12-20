---
name: database-and-models
description: Builds ORM rows, rich models that save themselves, reads, transactions, pagination and SQL migrations on Going's ORM (SQLite or PostgreSQL), with the Going ORM pitfalls to avoid. Use when adding or changing a table, a migration, a row under models/db, a model or a read.
---

# Database, models and migrations

Going's docs: `.agents/skills/writing-going-apps/scripts/going-docs.sh db` (and `db/relationship`, `db/schema`).

## Rows

A row follows `internal/app/models/db/user.go` exactly: the struct embeds `ActiveRecord[*Model]`, a
value-receiver `DB(ctx)` sets `Table`, `Columns` and `ParentDB` (`CreateORM(ctx, row)`), and `columns()` maps each
column to a field. Relations use the aliases in `models/db/modelbase.go` (`BelongsTo`, `HasMany`, `HasOne`,
`BelongsToMany`, `BelongsToMorph`, `HasManyMorph`).

- Query: `Post{}.DB(ctx).Where("id", id).First()` (`IsEmpty()` when not found), `.Get()`, `.OrderBy(…)`,
  `.WhereIn(…)`, `.With("Author")`, `.WithCount(…)`, `.Count()`, `.Exists()`.
- Insert: `Post{…}.DB(ctx)` with **every** field set, then `Save()`. Change: load it, change fields, `Update()`.
  Remove: `Delete()`.
- Paginate: `Post{}.DB(ctx).OrderByDesc("id").Paginate(r.PageNumber(), 20)` gives a `db.Page` (`Items`,
  `HasNext`, `NextPage()`); `r.PageURL(n)` and `r.Paginated(page)` build links and JSON. Always order before you
  paginate, with a unique tie-breaker.

## Models save themselves

- A model (`internal/app/models/<area>`) wraps the row and has the behaviour: its methods change it and record
  domain events; one that changes nothing returns false.
- The controller calls the model, which saves itself and publishes in the save: `post.Edit(form)`,
  `post.Save(ctx, events)` = row + `events.PublishAll(ctx, post.ReleaseEvents()...)` in one `db.Transaction`. No
  repository, no command, no service.
- Reads are plain functions in the model package that return the model (`postmodel.Find(ctx, id)`,
  `postmodel.Recent(ctx, 20)`), so templates call the same methods the behaviour uses.
- The model trims text where it saves (controllers never trim).

## Data access

- **ORM first**: rows and relations (`With`, `BelongsToMany` + pivot table, `WithCount`), `WhereIn` on ids,
  `Count`/`Exists`. Prefer relations over hand-written INSERT/UPDATE/DELETE (`HasMany.Save`,
  `BelongsToMany.Attach`/`Detach`).
- **Raw SQL lives only in `internal/app/infrastructure`**, behind a small, named interface in
  `internal/app/contracts` that the container binds (not a general "run this SQL"), and the model takes it as a
  parameter. Models and rows use only the ORM: no SQL text, no `db.Conn`/`Pool`/`Select`, nothing from
  `database/sql` except `sql.ErrNoRows`. Then another database only needs new implementations there. Bind every
  value with `?` placeholders and allow-list any user-chosen sort column.
- Binary content (an image, an upload) goes in a file storage interface, not in a column.
- **Every table with its own data has an `id`** (plus `created_at`, `updated_at`), with its natural key as a
  `UNIQUE`, so the ORM writes it. An upsert is find, then `Update()` or `Save()`, in one `db.Transaction`. Pure
  pivot tables without data have no id and are written with a `BelongsToMany` relation's `Attach`/`Detach`.
- A row field can't be called `Value` (it is the ORM's own method): use `Content` for a `value` column.
- Load many at once: one `WhereIn` per kind of related row, never a query per row.
- Every column `NOT NULL` with `''`/`0` as "none".

## Transactions

- `db.Transaction(ctx, func(ctx context.Context) error {…})` puts the tx in ctx; rows built with `X{}.DB(ctx)`
  inside it, and infrastructure's SQL on `db.Conn(ctx)`, use it. **Load the rows you change inside the
  transaction**, with the transaction's ctx.
- **Never write on `db.Pool()` inside a transaction** (SQLite's one writer would wait on itself).
- What must happen after commit (deleting a file on disk, sending a mail) goes in `db.AfterCommit` or in an event
  listener.

## Migrations

- Plain SQL in `internal/database/migrations/scripts/`, named `YYYYMMDDHHMMSS_<name>.sql` (`art make:migration`),
  run by `art migrate` and at start-up. Going records migrations by **filename**.
- A comment on top saying what the table is; `id INTEGER PRIMARY KEY AUTOINCREMENT` first, `created_at` and
  `updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP` last; indexes and any fixed default rows. Sample data goes
  in a seeder, never in a migration.
- **A migration that has run anywhere shared is never edited**; a change is a new migration. Before the first
  deploy you may squash them into one file per table, written as the table is now.
- SQLite can't change a CHECK or drop a column with a `REFERENCES`: rebuild the table (create `x_new`, copy, drop,
  rename) in a new migration; set `PRAGMA foreign_keys = OFF` first if other tables reference it.
- Try a migration on a copy of the database before it reaches the real one:
  `sqlite3 internal/data/app.db ".backup /tmp/copy.db" && sqlite3 /tmp/copy.db < <new>.sql`.

## Going ORM gotchas (checked against v0.1.18)

- `Save()` always inserts, also on a row loaded with `First()` — use `Update()` for changes, or you get a duplicate.
- `Save()` never writes the `id` column: design so a row never needs a chosen id (save it, then point at its id).
- The ORM writes every column: set all fields (also enum-like ones) before `Save()`/`Update()`, or a `CHECK` fails.
- A row's own columns can only be `string`, `int64` or `float64`: no NULL, `bool` (flags are `int64` 0/1),
  `[]byte`/BLOB or `time.Time`. A column declared `TIMESTAMP` comes back as `time.Time` and breaks the row, so the
  only timestamps are `created_at`/`updated_at` (`Update()` sets `updated_at`), and other times are `TEXT`.
- **A failed read looks like "not found"**: `First()` logs the SQL error and gives the empty row, `Get()` an empty
  list. Writes (`Save`, `Update`, `Delete`) return their error; check it.
- `row.Select(query)` takes no parameters and gives maps: don't use it.
- `WhereIn` with an empty list matches no rows.
- `GetName()` singularizes by stripping `s`/`es` (`files` → `fil`, `notes` → `not`). Morph relations build column
  names from it, so set `SystemFields.Name` in `DB()` when the table name doesn't singularize cleanly.
- `BelongsToMorph` + `With(...)` + `First()` panics on an empty or unknown `*_type`; `Get()` just gives a nil
  `Item()`. Keep morph type columns `NOT NULL` with a `CHECK`, and use `Get()` for lists.
- `With("Name")` calls the model method with exactly that name by reflection.
- `SetRelationshipHolder` appends; `GetCtx` panics on a row built without `DB()` (check `ParentDB != nil`).
