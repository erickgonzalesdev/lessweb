# lessweb

Minimal design system, component library, and project template for **Golang + HTMX** web applications.

Follows the design, aesthetics, and functionality of "web suckless" UIs:

- [mox](https://github.com/mjl-/mox) — plain, functional, low-maintenance mail server interfaces
- [Miniflux](https://github.com/miniflux/v2) — minimalist, opinionated, distraction-free feed reader
- [gamja](https://codeberg.org/emersion/gamja) — simple, lightweight IRC web client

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
├── README.md
├── CONTEXT.md          # Project context for Grok Build / AI-assisted development
├── design/             # Design tokens, principles, examples
├── components/         # Reusable HTML fragments and Go template helpers
├── template/           # Starter application
└── examples/           # Small reference implementations
```

## Getting Started with Grok Build

1. Create a new Grok Build session.
2. Provide `CONTEXT.md` as the project context / system prompt.
3. Ask it to generate the design system, component library, and starter template according to the principles in that file.

The context file is written so an AI can produce consistent, high-quality output that matches this aesthetic without further hand-holding.

## Inspirations (what to emulate)

- **Miniflux**: Distraction-free reading view, keyboard navigation, light/dark + serif/sans themes, high information density in lists, clean article rendering.
- **mox**: Functional admin and webmail interfaces that prioritize tasks over polish. Plain, fast, low visual noise.
- **gamja**: Lightweight client UI focused on the conversation. Minimal chrome, clear hierarchy, works as a tool.

## What This Is Not

- A polished consumer SaaS design system
- A Tailwind or DaisyUI wrapper
- A React/Vue component library
- Something that needs a build step for CSS

## License

MIT (to be added)

## Status

Initial repository. Design system and template to be developed in Grok Build using `CONTEXT.md`.
