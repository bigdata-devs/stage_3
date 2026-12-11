# Boogle — web front-end (prototype)

A Google-style search page for Boogle Engine. It is a static site, with no build step or
dependencies: it calls the public search API of the gateway (`GET /search`, `GET /search/filters`,
`GET /books/{id}`) from the browser, using the CORS policy the search role already has (any
origin by default, `CORS_ALLOWED_ORIGIN`).

| File | Content |
|---|---|
| `index.html` | Page skeleton, icon sprite, dialogs |
| `styles.css` | Light and dark themes in the palette of the logo (navy `#1D283A`, cyan `#5EF2EE`, blue `#1E96F7`) |
| `app.js` | API client, demo mode, URL routing, suggestions, filters, book panel, pagination |
| `demo-data.js` | Offline data set of the demo mode, built by `build_demo_data.py` |
| `boogle-logo.png` | Favicon and logo of the About dialog |
| `fonts/` | Exo 2 (SIL Open Font License, `fonts/OFL.txt`), used for the wordmark |

## Running it

- **Straight from disk:** open `index.html` in a browser. It calls `http://localhost:7003`.
- **From any static server**, for example `python3 -m http.server 8000` inside `web/`: it calls
  port 7003 of the same host the page came from.
- **Another gateway:** open `index.html?api=http://<infra IP>:7003` once (the address is
  remembered), or set it in *Settings*.
- **Without a cluster:** `index.html?demo=1` answers from `demo-data.js`, the expected results of
  the fixed query set (`corpus/expected/smoke+base.json`) with the metadata of the corpus mirror.
  Queries outside that set fall back to matching titles and authors.

The URL holds the search state (`?q=whale&language=en&year=1851&start=10`), so the browser's back
and forward buttons work and any results page can be shared.

## What it shows

- Home page with a wordmark whose first "o" is the magnifier of the logo, suggestions (history,
  corpus vocabulary, trending queries), an advanced search popover, and "I'm Feeling Lucky" (which
  rolls through themed variants on hover, as Google does).
- Results with exact match count and client-side latency, language tabs and *Tools* filters
  (language, year, author) from `GET /search/filters`, highlighted query words, one-click
  author/year/language chips, a book panel filled from `GET /books/{id}`, "Boooogle" pagination
  and related searches.
- Explicit states for empty results, ignored words (stop words, digits, Roman numerals),
  `400` (invalid query), `503 index_not_loaded` and an unreachable gateway.
- Real Project Gutenberg covers on every result, carousel and book panel, loaded from
  `www.gutenberg.org` when the browser is online; offline, or for a book without a cover, a cover in
  the logo palette is drawn instead.
- Light/dark/automatic theme, English interface by default with a one-click switch to Spanish,
  `/` shortcut to the search box.

## Index version and serving node

When the page is served from the same origin as the gateway, the results line also shows the
`X-Index-Version` (Design A) and `X-Served-By` headers of each answer, which makes routing visible
in a demo. Cross-origin pages cannot read those headers, because the CORS policy does not list
them in `Access-Control-Expose-Headers`; the page then simply omits them.

## Regenerating the demo data

After `corpus/expected/` changes, and with the corpus mirror downloaded, from the repository root:

```bash
python3 web/build_demo_data.py
```
