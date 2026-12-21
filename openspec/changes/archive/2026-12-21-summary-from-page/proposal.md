## Why

pixari: "quando usi la AI per fare il riassunto, se il body dell'articolo manca, apri il link dell'articolo ed estrai le
info da lì". Many feeds give only a title and "Read more…", or the first lines: the summary then says nothing.

## What Changes

- When the text a feed gave for an article is missing or shorter than 500 characters, the summary reads the article's
  page at its link: through `internal/outbound` like a source (public addresses only unless the owner allows the local
  network, 20 seconds, 4 MB, HTML only), and takes the text of the element whose paragraphs say the most, without
  menus, headers, footers, forms, hidden parts and scripts (`content.Page`).
- The page's text is used only when it says more than the feed; a page that cannot be read leaves the feed's text.
- The page's text reaches the AI as material, like any fetched text. The demo never reads a page.
- The summary is kept as before, so a page is read at most once per language.

## Impact

- `internal/content/page.go` (new), `internal/server/ai.go` (`articleText`, `pageText`).
- No new dependency: `golang.org/x/net/html/charset` is in `golang.org/x/net`, already used.
- Threat model: a source can now also make the server fetch an article link when a summary is asked for; same rules.
