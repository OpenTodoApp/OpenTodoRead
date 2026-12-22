## Why

Many feeds give only the first lines of an article. Read then shows, searches and keeps those lines: the person has to
leave for the site, and what they keep for good is a stub. pixari chose "the full text of articles" as the next step:
read and keep the whole article in Read, even when the feed cuts it.

## What Changes

- An article whose feed text looks cut (missing, a few lines, or ending in "…" or "Read more") is read whole from its
  own page when the person opens it. The feed's lines show at once and the rest follows in the same place.
- The article's page is read ahead for the five of today and for what is kept, so that they are whole offline and in
  the memory. A kept copy made before gets its text too, while its article is still in Read.
- Each source has a choice: when opened or kept (default), as soon as it arrives, or never.
- The person can read any article from its page, and go back to the feed's text, which is never lost.
- The text read is kept with the article: search, meaning, summaries, questions, routes and the memory use it.
- On the API, MCP (`read_article`, `full_text`, `change_sources`) and the CLI (`otr read`, `otr sources -pages`).

Out of scope: pages behind a sign-in or a paywall, pages that need JavaScript to show their text, articles over several
pages, and running the rules again on the longer text. Advances stage 2 of PLAN.md (what is read and organised).

## Impact

- Migration 25: `item_pages`, `subscriptions.pages`. Nothing to do when updating.
- New dependency: `codeberg.org/readeck/go-readability/v2` (MIT), see design.md. It replaces `content.Page`.
- Outbound: article links of followed sources, through `internal/outbound` with the rules of a source; never on the demo.
