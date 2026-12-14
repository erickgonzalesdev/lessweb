# lessweb

Decisions for the design system. The runnable pages are the check: if a rule makes the library or the reader worse, the rule loses.

## Color

Light and dark share one structure. The ground is white or `#111`, the text is near-black or near-white, and the muted color is only for metadata. The accent is the same pair, swapped, and it is reserved for the primary action.

Links inside writing use sourcehut’s link blue (`#0242f2`, `#9ec1ff` in the dark theme). Chrome stays the text color. A link is a destination; a filled button is an action.

`color-scheme` follows the tokens so native controls match. A `theme` cookie sets `data-theme` on `<html>` to `light` or `dark`. With no cookie, or with `system`, the page follows `prefers-color-scheme`.

## Type

Geist is the interface: navigation, lists, forms, and metadata. Instrument Serif is for reading, including the article title. Hierarchy comes from size and weight. Unread titles are medium (560). Read titles are regular.

The reading measure is `66ch`. The page column is `46rem`, wide enough for an index and still an edge the article can sit inside.

Fonts are Latin subset WOFF2 files under `static/fonts/`, licensed under the SIL Open Font License. See `Geist-OFL.txt` and `InstrumentSerif-OFL.txt`.

## Space

The scale is 4, 8, 12, 16, 24, 32, 48, 64. Related things sit closer than unrelated things. Rows in the library are separated by padding, not rules. Tables keep a hairline because columns need an edge the eye can track.

A library row is a Lobsters story and a sourcehut index entry: the title is the link, and the line under it is the date, the length, unread, and tags. Tags are monospace, bordered, and not colored by category. A tag link uses `?tag=` and matches that tag only. The filter field stays a text search.

## Interaction

Server-rendered HTML works without JavaScript.

- Filter is `GET /?q=`. HTMX requests `GET /items` and swaps the list.
- New notes are `POST /items`. HTMX swaps the list and clears the form.
- Mark read is `POST /items/{id}/read`. HTMX swaps the status. The form still posts on its own.
- Theme is a normal form. It sets a cookie and redirects back.

Responses that HTMX swaps are HTML fragments. There is no JSON for the same data.

`/` focuses the filter when a field is not already focused.

Focus is a 2px ring in the text color, offset so it is not clipped. The skip link is the first tab stop.

## What is left out

No CSS framework, no client framework, no icon set, no shadows, no radius above 2px. The starter keeps notes in memory so the template has no database and no accounts. A deployed app would add a store, a CSRF token, and authentication. This one does not pretend to.
