# lessweb

Minimal design system, component library, and project template for **Golang + HTMX** web applications.

Follows the design, aesthetics, and functionality of "web suckless" UIs:

- [mox](https://github.com/mjl-/mox) — plain, functional, low-maintenance mail server interfaces. This is the bar.
- [gamja](https://codeberg.org/emersion/gamja) — one line of links, then the work
- [Miniflux](https://github.com/miniflux/v2) — the reading view: measure, title, text
- [sourcehut](https://sourcehut.org/) and [sr.ht](https://sr.ht/) — plain documents, visible links, lists that work without JavaScript
- [Lobsters](https://lobste.rs/) — a dense story list: title, byline, and small tags
- [motherfuckingwebsite.com](https://motherfuckingwebsite.com/) — a page is text, and a link looks like a link. That rule, and not the rest of the joke, is what the guide follows.
- [cowyo](https://github.com/schollz/cowyo), [rwtxt](https://github.com/schollz/rwtxt), and [WriteFreely](https://github.com/writefreely/writefreely) — a note is a page, and writing it looks like reading it. [croc](https://github.com/schollz/croc) is only the last step: one action, then you are done.
- [werc](https://werc.cat-v.org/) — a page's address is its path, and a directory is the list of what is in it. The header is that list. A note is `Library / Title`. Notes stay in PocketBase, and there is no second menu.

## Philosophy

Quality software with a focus on simplicity, clarity, and frugality.

- Every element earns its place. If it can be removed without harming the task, remove it.
- Typography and whitespace create hierarchy. Borders, shadows, and decoration are rare.
- Content first. The interface frames the work rather than competing with it.
- Progressive enhancement. Server-rendered HTML is the foundation. HTMX adds interactivity.
- Keyboard-friendly. Shortcuts and focus are first-class.
- Tool-like, not product-like. Fast, dense where useful, readable where reading.
- Spacing, alignment, and contrast do the work. No brand typeface.

## Stack

- [Laravel for Go](https://laravel.com/go/docs) for routing, views, sessions, and CSRF. The Go module is named `app`, which Laravel requires. Go 1.27 or newer.
- [HTMX](https://htmx.org/) on server-rendered `html/template` views. No Inertia, React, or Tailwind.
- [PocketBase](https://pocketbase.io/) embedded as the database, in the spirit of [pocketbase-htmx](https://github.com/gobeli/pocketbase-htmx). Laravel owns the HTTP server. PocketBase is bootstrapped in-process and stores notes in `storage/pb_data`. Its own HTTP API is not started.
- Custom CSS in `design/`. The system sans for the interface, Georgia for reading. No font files, and no CSS framework.

## Repository Structure

```
lessweb/
├── main.go                 # laravel.Run
├── bootstrap/app.go        # Routes, views, template functions, services
├── routes/web.go
├── handlers/               # Library, gallery, theme
├── notes/                  # PocketBase collection
├── resources/views/        # HTML templates
├── public/static/          # CSS and HTMX served at /static
├── design/                 # Tokens, base CSS, decisions
├── components/             # Text helpers used by the templates
├── examples/               # Static reference pages
├── static/                 # HTMX
├── CONTEXT.md
└── README.md
```

## Run

Requires Go 1.27 or newer.

```sh
cp .env.example .env
go run . key:generate
go run .
```

Open http://127.0.0.1:8000. The library filters, adds a note, and marks it read. `/write` is the same note as a page: a title, the text, save, and you are reading it. A note you own has Edit. `/guide` is the document. `/register` and `/sign-in` create a PocketBase user and keep the id in the session cookie. A note added while signed in belongs to that account. The shelf stays readable without one. Components are at `/components`. Theme is a cookie. Notes and accounts persist in `storage/pb_data` until that directory is removed. `design/NOTES.md` records the design decisions.

```sh
go test ./...
```

`examples/list.html` and `examples/reading.html` are the same markup without the server. Fonts load when the pages are served by the app; opened as files, they fall back to Georgia and system-ui.

## Railway

`railway.json` builds the `Dockerfile` and checks `GET /up`. The container listens on `0.0.0.0` and Railway's `PORT`. In production the server trusts `APP_URL`, `*.up.railway.app`, `*.railway.internal`, and localhost, so the public Railway hostname and the `/up` health check both pass. Notes are PocketBase's SQLite files. Mount a volume at `/data` and set `PB_DATA=/data` so a new deploy keeps them.

Set these variables on the service. Do not commit `APP_KEY`.

```
APP_ENV=production
APP_DEBUG=false
APP_KEY=base64:...
APP_URL=https://<the railway domain>
SESSION_DRIVER=cookie
CACHE_STORE=memory
QUEUE_CONNECTION=sync
FEATURE_STORE=memory
PB_DATA=/data
LOG_CHANNEL=stderr
```

Generate the key with `go run . key:generate --show` and paste it into the service variables. `scripts/railway-start.sh` copies `PORT` into `SERVER_PORT`.

Cloudflare Workers cannot run this process. A Workers build that still runs `npx wrangler deploy` for this repository should be disconnected.

## Inspirations (what to emulate)

- **mox**: Functional admin and webmail interfaces that prioritize tasks over polish. Plain, fast, low visual noise. First.
- **gamja**: Lightweight client UI focused on the conversation. Minimal chrome, clear hierarchy, works as a tool.
- **Miniflux**: Distraction-free reading view, keyboard navigation, light/dark + serif/sans themes, high information density in lists, clean article rendering.
- **sourcehut**: A document, not a dashboard. Links look like links. Indexes are titles plus a short byline. The page works if the script never loads.
- **Lobsters**: The list is the product. A title, then date, state, and a few tags. Dense enough to scan, quiet enough to read.
- **werc**: The site is a tree. The path is the name of the page. The library is the directory, and a note is a child of it. The header stays the only menu.

When something is added to this list, name the one idea and the change it makes in the pages, or the reason the pages stay as they are. mox, gamja, and Miniflux stay first unless that order is the thing being changed. `design/NOTES.md` is where the decision is written.

The interface face is Miniflux's system sans. A note is Miniflux's default serif, Georgia. gamja's monospace stays on tags and code. No typeface file is part of the page.

## What This Is Not

- A polished consumer SaaS design system
- A Tailwind or DaisyUI wrapper
- A React/Vue component library
- Something that needs a build step for CSS

## License

MIT. See `LICENSE`. HTMX is Zero-Clause BSD (`static/js/htmx.LICENSE.txt`).

## Status

Starter is runnable: tokens, base CSS, component gallery, and a small library. Laravel for Go renders the HTML, HTMX swaps the fragments, and PocketBase stores the notes.
