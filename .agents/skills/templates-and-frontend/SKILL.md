---
name: templates-and-frontend
description: Builds server-rendered pages in a Going app — Go html/template views with the base layout and {{component}} partials, forms with errors and old input, custom template functions, progressive-enhancement JS, themed CSS, htmx, rich text and accessibility. Use when creating or editing files under internal/resources/ (views, assets) or presentation helpers.
---

# Templates and frontend

Going's docs: `.agents/skills/writing-going-apps/scripts/going-docs.sh view/template`.

## Templates

- A page is `internal/resources/views/<area>/<page>.tmpl` with `{{ define "area.page" }}…{{ end }}`, rendered with
  `View("area.page", Params{…})`; the layout is `base.tmpl`. `Params` holds only the page's own data.
- Partials are `{{ define "shared.x" }}` in `views/shared/` and used with `{{component "shared.x" "Key" value …}}`.
- Templates run with `missingkey=error`: every key a template or component reads must be passed, also
  `false`/empty ones. A missing key is a 500 on that page; the route smoke test catches it.
- Templates call model methods like fields (`{{.PublishedOn}}`); formatting (dates, sizes, durations) is a template
  function in `internal/app/providers/view/view.go` or a helper in `internal/app/helper`, never in the model.
- Links come from named routes: `{{route "posts.edit" .Post}}`, `(query "page" 2)`, an anchor as plain text after
  it (see `routes-and-urls`). Never `{{.URL}}/…` or `printf "/…"`.
- Forms: `method="post"`, `{{csrf_token .}}`, errors from `.errors` (a map of field → messages) when `.haserrors`,
  and the submitted values again with `{{old "field" .}}`. Forms work without JS.
- Prefer markup in templates: let JS fetch server-rendered HTML (htmx) rather than build markup.
- Going/Go template gotchas: templates don't accept `{{else with …}}` (the view fails to parse and every page using
  it answers 500): write `{{else}}{{with …}}…{{end}}{{end}}`. `html/template` rewrites non-http links such as
  `webcal://` to `#ZgotmplZ`: pass them as `template.URL` only when you built them yourself.

## CSS

- One stylesheet with colour tokens (`--surface`, `--ink`, `--muted`, `--accent`, …) so themes (light, dark, …) are
  a block of tokens each; a new token goes in every theme block.
- Pitfalls: a fixed-height card squeezes a horizontally scrolling row (`overflow-x: auto` lets it shrink): give
  flex children `flex-shrink: 0` or let the card grow. Percentage heights in flex items differ in Safari: size images
  by width + `aspect-ratio`. Browsers cache CSS; add a `?v=` when checking a change.

## JavaScript

- Progressive enhancement in one `app.js` (in `internal/resources/assets/js/`), inside an IIFE, each feature guarded
  by an element check.
- Create elements with `textContent`, never `innerHTML` with data.
- With htmx, code that binds handlers runs in an `init…(root)` guarded by a once-per-element check and is called
  from the `htmx:load` listener, so it also runs on swapped content.
- Calls from your own JS send `X-Requested-With: fetch` and get JSON with a status (204, or 422 with errors), and
  send `csrf_token`.
- Vendor libraries as files with a pinned version noted next to them; a bundled library is rebuilt from its own
  folder, never edited by hand.
- Static files are served from `internal/resources/assets` at `/assets/` (with `Service-Worker-Allowed: /`, so a
  service worker in `/assets/js/` can use root scope).

## Rich text

- Text from a rich-text editor is HTML: sanitize it when the model saves it (an allow-list policy, e.g. bluemonday)
  and again when it is shown; show a plain-text version (excerpts, titles, feeds, diffs) through one function that
  strips the markup. Keep telling old plain-text values apart from HTML rather than converting them.
- Allow only your own uploaded images in such text.

## Accessibility

- Real `<button>`/`<a>`, labels on inputs, `aria-label` on icon buttons, `sr-only` text for icons.
- `sr-only` text inside a scroll box needs a positioned ancestor (`position: relative` on the box); otherwise it
  escapes and can widen a dialog.
