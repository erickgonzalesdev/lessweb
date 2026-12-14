# lessweb

Minimal design system, component library, and project template for **Golang + HTMX** web applications.

Follows the design, aesthetics, and functionality of "web suckless" UIs:

- [mox](https://github.com/mjl-/mox) — plain, functional, low-maintenance mail server interfaces
- [Miniflux](https://github.com/miniflux/v2) — minimalist, opinionated, distraction-free feed reader
- [gamja](https://codeberg.org/emersion/gamja) — simple, lightweight IRC web client
- [sourcehut](https://sourcehut.org/) and [sr.ht](https://sr.ht/) — plain documents, visible links, lists that work without JavaScript
- [Lobsters](https://lobste.rs/) — a dense story list: title, byline, and small tags

## Philosophy

Quality software with a focus on simplicity, clarity, and frugality.

- Every element earns its place. If it can be removed without harming the task, remove it.
- Typography and whitespace create hierarchy. Borders, shadows, and decoration are rare.
- Content first. The interface frames the work rather than competing with it.
- Progressive enhancement. Server-rendered HTML is the foundation. HTMX adds interactivity.
- Keyboard-friendly. Shortcuts and focus are first-class.
- Tool-like, not product-like. Fast, dense where useful, readable where reading.
- Swiss precision: consistent spacing, clear alignment, high contrast, restrained palette.

Fonts: **Geist** (sans) primary, **Instrument Serif** for long-form reading where it improves comfort.

## Stack

- Go (stdlib preferred, minimal external dependencies)
- HTMX
- Server-side templates (`html/template` or `templ`)
- Custom minimal CSS (no Tailwind, no component frameworks)
- Single binary deployment

## Repository Structure

```
lessweb/
├── cmd/server/         # Starter application
├── components/         # HTML fragments and text helpers
├── design/             # Tokens, base CSS, decisions
├── examples/           # Static reference pages
├── internal/           # In-memory store and HTTP handlers
├── static/             # Geist, Instrument Serif, HTMX
├── templates/          # Page templates
├── scripts/            # Cloudflare build
├── worker/             # Wasm build of the same server
├── CONTEXT.md          # Project context for further work
└── README.md
```

## Run

Requires Go 1.22 or newer.

```sh
go run ./cmd/server
```

Open http://127.0.0.1:8080. The library filters, adds a note, and marks it read. Components are at `/components`. Theme is a cookie. `design/NOTES.md` records the decisions.

```sh
go test ./...
```

`examples/list.html` and `examples/reading.html` are the same markup without the server. Fonts load when the pages are served by the app; opened as files, they fall back to Georgia and system-ui.

## Cloudflare

The connected build runs `npx wrangler deploy` from the repository root and publishes a Worker named `lessweb`. The root `wrangler.jsonc` is that Worker. A `pages_build_output_dir` setting makes `wrangler deploy` look for a static site instead, which is the failure when no `index.html` is present.

`scripts/cf-build.sh` installs Go 1.24 or newer when the build image does not have it, then compiles the same handlers to WebAssembly. Notes are stored in Workers KV. The local `cmd/server` process still keeps them in memory.

```sh
cd worker
npm ci
npm run build
npm run dev
```

Open http://127.0.0.1:8787. From the repository root, `npx wrangler deploy` publishes the Worker. The current deployment is https://lessweb.erickgpersonalacct1.workers.dev.

## Inspirations (what to emulate)

- **Miniflux**: Distraction-free reading view, keyboard navigation, light/dark + serif/sans themes, high information density in lists, clean article rendering.
- **mox**: Functional admin and webmail interfaces that prioritize tasks over polish. Plain, fast, low visual noise.
- **gamja**: Lightweight client UI focused on the conversation. Minimal chrome, clear hierarchy, works as a tool.
- **sourcehut**: A document, not a dashboard. Links look like links. Indexes are titles plus a short byline. The page works if the script never loads.
- **Lobsters**: The list is the product. A title, then date, state, and a few tags. Dense enough to scan, quiet enough to read.

## What This Is Not

- A polished consumer SaaS design system
- A Tailwind or DaisyUI wrapper
- A React/Vue component library
- Something that needs a build step for CSS

## License

MIT. See `LICENSE`. Fonts are SIL Open Font License (`static/fonts/*OFL.txt`). HTMX is Zero-Clause BSD (`static/js/htmx.LICENSE.txt`).

## Status

Starter is runnable: tokens, base CSS, component gallery, and a small library with HTMX on top of plain HTML forms.
