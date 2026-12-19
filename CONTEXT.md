# lessweb — Project Context

You are building a **minimal design system, component library, and project template** for Golang + HTMX web applications.

The aesthetic and philosophy are "web suckless": simple, clear, frugal, functional. Inspired by:

- mox (mail server web UIs), first
- gamja (IRC web client)
- Miniflux (feed reader)
- sourcehut (https://sourcehut.org/, https://sr.ht/)
- Lobsters (https://lobste.rs/)
- werc (https://werc.cat-v.org/) — a page's address is its path, and a directory is the list of what is in it

When an inspiration is added, name the one idea it contributes and what in the pages changes because of it. If the pages stay as they are, say why. mox, gamja, and Miniflux stay first unless the request changes that order. A name on the list with no decision is unfinished.

## Core Principles

1. **Justification** — Every pixel must have a reason. If an element is there "just because," remove it.
2. **Typographic dominance** — Hierarchy comes from size, weight, and spacing, not from boxes, shadows, or icons.
3. **Material honesty** — No fake depth. Avoid drop shadows, heavy gradients, and 3D effects.
4. **Silent grid** — Alignment creates order. Use consistent spacing instead of borders to group related items.
5. **Proximity and void** — Whitespace is structural. Use it to group, separate, and guide.
6. **Content first** — The interface frames the work. Do not compete with the user's content.
7. **Progressive enhancement** — Semantic HTML works without JavaScript. HTMX adds interactivity on top.
8. **Keyboard first** — Focus states are clear. Common actions have shortcuts where appropriate.
9. **Density where useful, space where reading** — Lists and tables can be dense. Long-form content gets comfortable measure and line height.
10. **Restraint** — Limited palette. One accent color at most. Prefer near-monochrome.
11. **A page is a document** — Running text uses a real link. The guide states what the software is in sentences. The library stays a tool. Take that rule from the plain-document sites, not their tone.
12. **Writing looks like reading** — `/write` uses the reading face and measure. A small borrowing from cowyo, rwtxt, and WriteFreely. croc only means: one save, then the reader. Do not let this outrank mox, gamja, or Miniflux.
13. **A page's address is its path** — From werc. The header is the short tree, and the current item is marked there. A note is a child of the library, so the reader says `Library / Title` and edit says `Library / Title / Edit`. Do not add a second menu. Notes stay in PocketBase.

## Visual Language

### Colors (CSS custom properties)

Light theme (default):
```css
--bg: #ffffff;
--bg-subtle: #f8f8f8;
--fg: #111111;
--fg-muted: #666666;
--border: #e5e5e5;
--accent: #111111;          /* or a single restrained accent */
--accent-fg: #ffffff;
--selection: #e0e0e0;
```

Dark theme (`prefers-color-scheme: dark` or `.dark` class):
```css
--bg: #111111;
--bg-subtle: #1a1a1a;
--fg: #eeeeee;
--fg-muted: #999999;
--border: #2a2a2a;
--accent: #eeeeee;
--accent-fg: #111111;
--selection: #333333;
```

Use a single accent only when it carries meaning (links, primary action, current selection). Prefer black/white contrast.

### Typography

Ship no font files. mox does not set a brand face, and neither does this.

The interface is Miniflux's UI stack: `system-ui`, then Segoe UI, Roboto, Helvetica Neue, Arial, Noto Sans, sans-serif. Lobsters' list is Helvetica Neue and Arial, which sit in that stack.

A note and `/write` use Miniflux's default reading theme: `Georgia`, Times New Roman, Times, serif.

Tags and code use `ui-monospace`, Consolas, monospace. gamja sets its whole client in monospace because the work is an IRC transcript. Here that face stays on tokens, and the header stays the system sans.

Current and unread text uses weight 600. Do not invent a weight these faces do not have.

Scale (example):
- Body: 16px / 1.5
- Small: 14px / 1.45
- Heading 1: 2rem / 1.2
- Heading 2: 1.5rem / 1.3
- Heading 3: 1.25rem / 1.4

Line length for reading: ~65–75 characters.

### Spacing

Use a simple scale: 4, 8, 12, 16, 24, 32, 48, 64 px.

Prefer margin for separation, padding for internal breathing room.

### Components (minimal set)

Build these as reusable HTML fragments / Go template partials that work with HTMX:

- **Layout**: header (minimal), main content area, optional sidebar
- **Navigation**: simple list of links, current item marked by weight or subtle background
- **Buttons**: text or borderless by default. Primary action may have filled background. No rounded corners beyond 2–4px if any.
- **Forms**: labeled inputs, native controls. Clear focus rings. Submit on Enter.
- **Tables / lists**: dense, readable. Hover or selection state via background only.
- **Messages / status**: plain text or minimal indicator. No colorful badges unless they convey state.
- **Dialogs**: native `<dialog>` when needed.
- **Loading**: HTMX indicators (e.g. `htmx-indicator` class or simple text).

All interactive elements must have visible focus states.

### HTMX Patterns

- Prefer `hx-get` / `hx-post` with `hx-target` and `hx-swap="innerHTML"` or `outerHTML`.
- Use `hx-indicator` for feedback.
- Keep responses as HTML fragments, not JSON.
- Support progressive enhancement: forms work without HTMX.
- Keyboard shortcuts can be added via small Alpine-like behavior or pure HTMX + tiny JS only when necessary. Prefer none.

### Application structure

Laravel for Go owns HTTP, views, sessions, and CSRF. HTMX swaps HTML fragments. PocketBase is embedded as the SQLite store (see `notes/`) and is not a second HTTP server. The default Laravel frontend (Inertia, React, Tailwind, Vite) is not part of this app.

```
main.go
bootstrap/app.go
routes/web.go
handlers/
notes/                 # PocketBase collection
resources/views/       # html/template, including HTMX fragments
public/static/         # design CSS and HTMX
design/
```

- Go 1.27 or newer. The module name is `app`.
- Views are `html/template` files rendered with `web.View`.
- One process, one port. Notes persist in `storage/pb_data`.

## What to Avoid

- Tailwind, DaisyUI, Pico, or any large CSS framework
- React, Vue, Svelte, or client-side component frameworks
- Heavy animations (>150ms)
- Drop shadows, borders on every element, icons for decoration
- Purple/neon/gold accents
- Generic "SaaS dashboard" aesthetics
- Client-side state management beyond what HTMX provides

## Deliverables Expected

When asked to implement the system, produce:

1. **Design tokens** — CSS custom properties file
2. **Base stylesheet** — typography, layout, forms, tables, focus, dark mode
3. **Component examples** — HTML + Go template snippets for common patterns
4. **Starter template** — Minimal Go + HTMX application with base layout, one example page, and HTMX interaction
5. **Documentation** — Short notes in `design/` explaining decisions

## Tone

Write code and comments that are clear and concise. Prefer readability over cleverness. The resulting UIs should feel like tools: fast, quiet, and trustworthy.

When generating UI, always ask: "Would this feel at home next to Miniflux or mox?"
