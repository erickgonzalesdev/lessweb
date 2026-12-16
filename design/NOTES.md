# lessweb

Decisions for the design system. The runnable pages are the check: if a rule makes the library or the reader worse, the rule loses.

## Color

Light and dark share one structure. The ground is white or `#111`, the text is near-black or near-white, and the muted color is only for metadata. The accent is the same pair, swapped, and it is reserved for the primary action.

Links inside writing use sourcehut’s link blue (`#0242f2`, `#9ec1ff` in the dark theme). Chrome stays the text color. A link is a destination; a filled button is an action.

`color-scheme` follows the tokens so native controls match. A `theme` cookie sets `data-theme` on `<html>` to `light` or `dark`. With no cookie, or with `system`, the page follows `prefers-color-scheme`.

## Type

No typeface file is shipped. mox does not set one.

The interface is the system sans, Miniflux's UI stack: system-ui, Segoe UI, Roboto, Helvetica Neue, Arial, Noto Sans. Lobsters' list is Helvetica Neue and Arial. Navigation, the library, and forms use that face. A note, its title, and `/write` use Miniflux's default reading stack: Georgia, Times New Roman, Times, serif.

Tags and code use ui-monospace, then Consolas. gamja is monospace from top to bottom because it is an IRC transcript. This library is not one, so monospace stays on tokens and the header stays the system sans.

Unread titles and the current place are weight 600. Read titles are regular. These faces have no 560 cut, and the type is not tightened with negative letter-spacing.

The reading measure is `66ch`. The page column is `46rem`, wide enough for an index and still an edge the article can sit inside.

## Space

The scale is 4, 8, 12, 16, 24, 32, 48, 64. Related things sit closer than unrelated things. Rows in the library are separated by padding, not rules. Tables keep a hairline because columns need an edge the eye can track.

A library row is a Lobsters story and a sourcehut index entry: the title is the link, and the line under it is the date, the length, unread, and tags. Tags are monospace, bordered, and not colored by category. A tag link uses `?tag=` and matches that tag only. The filter field stays a text search.

## Document

A running sentence uses a real link: underlined, in the link blue. Chrome stays the text color. The guide is a document on purpose. The plain-document sites (motherfuckingwebsite.com and the quieter pages after it) supply that rule, and only that rule. The rest of the interface stays a tool.

mox comes first: do the task, then stop. gamja is the chrome, one line of links and then the work. Miniflux is the reading. Sourcehut and Lobsters are the list.

## Writing

`/write` is the page you will read. The title and the text use the reading face and the reading measure. A border appears only as a line under the field while it is focused. Tags stay a small labeled field. Save returns the reader.

That page borrows a little from cowyo and rwtxt, where a note is a page you open and change, and from WriteFreely, where writing looks like reading. croc contributes the ending only: one action, then you are done. Edit is on a note you own. The shelf form on the library stays for a quick add.

## Accounts

An account is a PocketBase `users` record. The session cookie stores its id. Register and sign in are ordinary forms. No mail is sent.

A note with an empty owner is on the shared shelf. A note written while signed in keeps that account's id and is listed for them alone. `/` shows the shelf plus yours. `/?mine=1` is only yours.

## Interaction

Server-rendered HTML works without JavaScript.

- Filter is `GET /?q=`. HTMX requests `GET /items` and swaps the list.
- New notes are `POST /items`. HTMX swaps the list and clears the form. `/write` posts the same note and redirects to the reader. `POST /items/{id}` saves an edit.
- Mark read is `POST /items/{id}/read`. HTMX swaps the status. The form still posts on its own.
- Theme is a normal form. It sets a cookie and redirects back.

Responses that HTMX swaps are HTML fragments. There is no JSON for the same data.

`/` focuses the filter when a field is not already focused. Pages without the filter field ignore the key.

Focus is a 2px ring in the text color, offset so it is not clipped. The skip link is the first tab stop.

## What is left out

No CSS framework, no client framework, no icon set, no shadows, no radius above 2px. Notes are PocketBase records. Laravel adds the CSRF field on each form. Accounts are PocketBase users, not a second user system.
