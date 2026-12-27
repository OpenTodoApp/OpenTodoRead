# Architecture and code review, 2026-12-21

An independent, deliberately harsh review of OpenTodo Read at `8385ef4` (main after #50), written as a demanding
senior engineer would review it before a public launch. It compares Read with OpenTodo, whose standards Read promises
to follow. Retrieval quality, mobile, mail and skills are reviewed elsewhere and only reported here.

Severity: **High** loses data, breaks a promise the specs make, or will be the first thing a strict reader finds.
**Medium** costs reliability, performance or trust at scale. **Low** is polish.

Each finding has the evidence (file:line at `8385ef4`), the fix, and its state.

## Verdict

The foundations are better than most self-hosted apps of this size: one outbound package that checks the address
at connect time (DNS rebinding included), a route table where a route without a policy panics, sanitised content
with an image proxy and a sandboxing CSP, prompts that fence fetched text as escaped data, secrets kept outside the
database, an OpenAPI description recorded from the tests, and an honest threat model. `go test -race` passes, and the
Go tests cover 80 % of `internal/` across packages.

What a strict reader would attack first is **data lifetime**: Read sells itself as long-term memory, yet the
background sweep deletes what the spec promises to keep, the retention of a busy source ignores what a person put in a
collection or off until later, there is no backup and no export of the memory. Next come **the database being one
connection for everything**, a handful of **fetcher behaviours every mature reader has** (permanent redirects, 410,
`Retry-After`, jitter), and a **JSON Feed bug that overwrites articles**. The frontend works but `Reader.tsx` is a
1,022-line component with 35 `useState`s.

## Findings

### High

| # | Finding | Evidence | Fix | State |
|---|---|---|---|---|
| H1 | **Unfollowing deletes saved articles within 10 minutes**, against the spec scenario "Unfollowing keeps what was saved". The test passes only because the sweep does not run in tests. | `internal/store/users.go:308` deletes every source without a subscription, and its items cascade; `openspec/specs/reading/spec.md:18`; `internal/server/reader_test.go:174` | Keep a source no one follows while it holds an article someone chose; drop only its other articles; never fetch it. | Fixed in #55 |
| H2 | **Retention of a busy source deletes articles in a collection, put off until later, or chosen for today.** Only `saved_at` is protected; `item_labels`, `later_at` and `picks` cascade away. A Hacker News feed passes 500 items in days, so "read this weekend" can vanish before the weekend. | `internal/store/items.go:95-99`; cascades in `store.go` migrations 3, 11, 13 | One rule for what a person chose (saved, labelled, later and unread, picked, sent to OpenTodo and open), used by both deletions, with tests. | Fixed in #55 |
| H3 | **JSON Feed items with numeric ids overwrite each other.** `TrimRight("0")` turns 10 and 100 into "1", so item 10 is treated as an edit of item 1 and replaces its text. | `internal/feed/feed.go:217` (reproduced: ids 1, 10, 100 all give GUID "1") | `strconv.FormatFloat(id, 'f', -1, 64)` and a test. | Fixed in #58 |
| H4 | **No backup.** Years of memory live in one SQLite file with no snapshot, no `VACUUM INTO`, no restore path and no guidance. OpenTodo has `internal/backup` (archive and restore). | `grep -r "VACUUM INTO\|backup" internal cmd` finds nothing; `docs/coolify.md` says nothing about backups | A consistent daily snapshot in `/data/backups` (`VACUUM INTO`, keep N), `opentodoread backup` for an on-demand copy, a restore section in the docs. Needs an OpenSpec change. | Fixed in #62 |
| H5 | **No export of the memory**, against the project's own principle "full export, no lock-in" (`openspec/config.yaml`). OPML covers sources only. | only `GET /api/v1/opml` exports anything (`internal/server/sources.go:29`) | Export everything kept (Markdown files with front matter plus highlights and notes, and JSON), on API, MCP and CLI. Needs an OpenSpec change. | Fixed in #64 |
| H6 | **One database connection serves every read and write**, background work included. A 250 ms search over 100,000 articles (measured: 200 sources × 500 items) blocks the fetcher, the vectorizer and every other request behind it. The comment promises a reader pool that does not exist. OpenTodo has one (`ReaderConns = 4`, `query_only`). | `internal/store/store.go:337`; OpenTodo `internal/store/store.go:80-140` | A query-only reader pool for pure reads, as in OpenTodo; `synchronous(NORMAL)` and `temp_store(MEMORY)` as OpenTodo sets them. | Fixed in #59 |

### Medium

| # | Finding | Evidence | Fix | State |
|---|---|---|---|---|
| M1 | Permanent redirects (301, 308) are followed on every fetch and never remembered; when the old domain dies, the source dies. | `internal/fetch/fetch.go:132-160`; `outbound.Answer.URL` is read but `src.URL` never changes | Remember the new address when every hop was permanent, unless another source already has it. | Fixed in #58 |
| M2 | `410 Gone` is retried for ever (backoff capped at a day); `429`/`503` ignore `Retry-After`. | `internal/fetch/fetch.go:120,140` | 410 waits the longest; `Retry-After` (seconds or date) sets the next fetch, capped at a day. | Fixed in #58 |
| M3 | No jitter: after a restart or an OPML import every source is due in the same second, and stays in lockstep. | `fetch.go:127` sets `next = now + every` | Up to 10 % of `every` of random spread. | Fixed in #58 |
| M4 | A fetch stopped by shutdown or by the person closing the page counts as a failure and doubles the source's wait; "Refresh" and the background round can fetch the same source at once and overwrite each other's counters. | `fetch.go:117-123`; `internal/server/sources.go:216` calls `One` with the request's context | A cancelled fetch records nothing; one fetch of a source at a time. | Fixed in #58 |
| M5 | The rate limiter forgets **everyone** once it has seen 10,000 keys, and keys IPv6 by /128: one /64 is 2^64 fresh budgets, and spraying 10,000 addresses resets the limit on sign-in and setup. The threat model already admits the /64 part. | `internal/server/limit.go:31`, `docs/security/threat-model.md:58` | Key IPv6 by /64; drop only expired windows; when still full, refuse new keys rather than reset. | Fixed in #61 |
| M6 | Shutdown waits 10 s for HTTP only; the fetcher, tagger, vectorizer, notifier, linker and mail reader are not waited for, and the store is closed under them. | `cmd/opentodoread/main.go:96-108`, `internal/server/accounts.go:349-355` | `Run` returns when its workers have; `main` waits for both before closing the store. | Fixed in #61 |
| M7 | No limit on sources per person: a 2 MB OPML is about 20,000 feeds, each a transaction, and then 20,000 scheduled fetches. A member can turn the server into a fetch amplifier. | `internal/server/sources.go:242-274` | A per-person ceiling (say 2,000), one transaction per import, and a clear refusal. | Fixed in #75: at most 2,000 sources, by hand or by import |
| M8 | Observability is a text log. No request log, no log level setting, no metrics (fetch durations, failures, queue depth, DB wait). `/healthz` pings the database only. OpenTodo has `internal/perf`. | `cmd/opentodoread/main.go:56`; no `metrics` anywhere | `OTR_LOG_LEVEL`, JSON logs, a request log line with route, status and duration; an owner-only `/api/v1/health/details` with the fetcher's numbers. | Fixed (`internal/observe`, `docs/observability.md`) |
| M9 | REST, MCP and CLI implement the same features three times. `mcpCall` is one 700-line switch over 61 tools that re-parses arguments the REST handlers also parse (e.g. `show`), and nothing checks that a REST capability has its MCP tool and CLI command, although "every feature on API, MCP and CLI" is a standing rule. | `internal/server/mcp.go:392`; `cmd/otr/main.go` (1,638 lines, one file) | Shared request types and one function per capability used by both transports; a test that maps every route to a tool and a command (or to an explicit "app only" list). | Partly fixed in #81: a test maps every route to its MCP tools and otr command, or to why only the app does it; it lists 14 gaps and their number may only go down. Shared request types for REST and MCP are not done |
| M10 | `Reader.tsx` is a 1,022-line component with 35 `useState` and 11 `useEffect`, and hand-written routing with `pushState`. It is where every new feature lands. | `web/src/Reader.tsx` | Split by place (list, article, memory, sources) with a small reducer or store per place, and one routing module. | Fixed in #82: Reader.tsx is 713 lines with 10 useState; the list is in useList, the open article in useArticle, the sidebar's data in useFollowed, a question in useAsk, the addresses in reader/route.ts (no pushState left in Reader) |
| M11 | Watcher hooks are unsigned: a receiver cannot tell Read from anyone else who learns the address. | `internal/server/watchers.go:180` | An HMAC header with a per-watcher secret, as webhooks usually do. | Fixed in #78: Standard Webhooks signatures, key in the watcher dialog |
| M12 | Counting unread scans every followed article: the sidebar's per-source counts and `CountItems` take ~60 ms at 100,000 articles, on the single connection. | `internal/store/sources.go:194-197`, `internal/store/items.go` `CountItems` | Partial indexes once the reader pool is in, or counters kept as items arrive. | Fixed by the reader pool (#59) and by one person (#65): counts no longer wait for the writer, and with no `user_id` the per-source count is one indexed pass. Measured on plan `ci` (13,000 articles): the per-source count 3 ms in SQLite, the sources list with counts 29 ms through the server. |

### Low

| # | Finding | Evidence | Fix | State |
|---|---|---|---|---|
| L1 | Atom `type="text"` content is treated as HTML; `xml:base` and `content src` are ignored; zone names such as EST parse as UTC. | `internal/feed/feed.go:60-66,322-333` | Escape text content; honour `xml:base`; a table of common zone names. | Fixed in #76: Atom `text` escaped, `xml:base` and `content src` honoured, a table of zone names; tested |
| L2 | Teredo (`2001::/32`) and the deprecated IPv4-compatible range (`::/96`) are not in the refused list. Linux does not route either by default, so this is defence in depth. | `internal/outbound/outbound.go:99-113` | Add both prefixes. | Fixed in #58 |
| L3 | `Fetched` writes the whole source row from the snapshot taken at the start of the round (lost updates under concurrency). | `internal/store/sources.go:252` | Update only what the fetch learned. Covered by M4's one-fetch-at-a-time. | Fixed in #58 |
| L4 | OPML import accepts literal private addresses that the fetcher will refuse later. | `internal/server/sources.go:258` uses `CheckURL`, not `Client.Check` | Use `Client.Check`. | Fixed in #75: the import uses `Client.Check` |
| L5 | The fenced-data prompt is written three times by hand. | `internal/server/ask.go:275`, `today.go:450`, `tagger.go:97` | One helper in `internal/ai`. | Fixed in #76: `ai.Article` writes every article the AI reads |
| L6 | The image proxy has no server cache: each article view fetches its images again from the origin. | `internal/server/items.go:305-329` | A small disk cache by signed URL, bounded in size. | Fixed in #80: `<data>/cache/images`, 256 MB, least recently used out first |
| L7 | The fetch loop and its scheduler have no test (`Run`, `round` at 0 %); `outbound` alone is 40 % covered and its redirect check is untested. | `go test -coverpkg=./internal/...` | Tests for the round, redirect refusal and limits. | Fixed in #73: `Run` tested (a slow feed holds one worker, is asked once), redirect loops and `Dial` tested |
| L8 | `setupCode` has a small modulo bias (256 % 31). | `cmd/opentodoread/main.go:113` | `rand.Int` or rejection sampling. | Fixed in #75: rejection sampling, tested |

### Reported to other threads

- **Retrieval:** memory search orders by id, not relevance (`internal/store/memory.go:211`); the in-memory index is
  30 days of items and the memory's vectors are scanned per pass.
- **Mobile/offline:** PLAN.md promises Dexie and an op-log like OpenTodo; the app has neither yet, so nothing works
  offline beyond what the shell caches.
- **Mail:** not reviewed beyond the threat model; it goes through `outbound.Dial`.

## Scale, measured

The first version of this review measured scale with a throwaway test: 200 sources × 500 articles, no full text, one
query at a time, the vectors left out as another thread's work. That missed the worst problem (searching by meaning
was a scan of every vector, 300 ms and 435 MB at 200,000 articles, fixed by the vector index thread). Scale is now
measured, not estimated, by a test that stays:

- `internal/scale` makes a realistic database through the store's own code: sources from a few that publish 20 to 60
  articles a day to many that publish a few a week, full texts of about 4,000 characters (up to 30,000), Zipf-shaped
  words in English and Italian, a person who reads what is older than ten days, saves some and keeps some with
  highlights. Plan `ci`: 60 sources for 120 days. Plan `full`: 200 sources for a year, three years of memory.
- `internal/server/scale_test.go` (`OTR_SCALE=ci|full`) measures through the API what a person and the server do, with
  a target each: vectors made, size on disk, start until search is ready, memory, lists and pagination, search, the
  memory, your five, fetching 200 feeds (new and unchanged, some slow), backup and restore. A target missed fails the
  test unless the line names the finding below that tracks it.
- `scripts/scale-upgrade.sh` makes a database with the last release's own store (v0.1.0 had accounts:
  `internal/scale/compat/`), then opens it with this code: the upgrade, migrations included, on a large database.
- `.github/workflows/scale.yml`: plan `ci` on every pull request that touches the server, the store, fetching,
  embedding or backups; every week and by hand, plan `full` in a container of a small server (1 GB of memory, no
  swap, 1 CPU) and the upgrade. Each run writes its table to the run's summary.

### What does not hold

| # | Finding | Measured | Fix | State |
|---|---|---|---|---|
| S1 | **Searching a common word or a phrase takes most of a second, and grows with the database.** `Items` computes every column of every match (labels, stories, memory, echoes: five subqueries a row) before sorting, then keeps 50. The generator itself slows from 17 s to 70 s a simulated week as the database grows, for the same reason (it lists unread articles). | plan `ci` (13,000 stored articles): a common word 914 ms, a phrase 673 ms (p95), a rare word 0.5 ms; the same query without the columns: 28 ms | Sort and page on the ids first, then read the columns of those 50 (a `WITH page AS (...)`), as for any list. | Fixed in #71: 49 ms and 61 ms at plan `ci` |
| S2 | **A fetch round waits for its slowest feed.** The fetcher takes 16 due sources, 4 at a time, waits for all of them, then sleeps until the next 30 s tick. One feed that answers slowly holds the other 15; one that hangs until the 45 s timeout holds the round for 45 s. The ceiling is 32 sources a minute: past about 480 sources at the default of every 15 minutes, sources fall behind for ever. | 200 feeds, 1 in 20 answering in 1.5 s: 15.7 s with new articles, **15.0 s unchanged** (the slow ones are the whole time; the rest takes about 1 s) | A pool that takes the next due source as soon as a worker is free (no rounds), and a per-host limit instead of a per-round one. | Fixed in #73: workers take the next due source when free; 200 feeds, 10 slow, in 4.5 s (was 15 s), no ceiling of 32 a minute |
| S3 | **Each article costs about 14 KB on disk.** Most of it is the cleaned HTML in `items.content`; `items_fts` is already contentless (`content=''`, `contentless_delete=1`), so its size is the index itself, with the positions phrase search needs. `secure_delete` also writes zeros over every page retention frees. (The first version of this row said the text was kept twice: wrong, corrected after reading the schema.) | plan `ci`: 180 MB for 13,000 articles and 400 kept; `items` 75 MB, `items_fts` 41 MB | Nothing to change in the schema: retention bounds it (about 2.5 GB at 200 sources and a year). Keep `secure_delete` (a privacy choice) and say so in the docs. | Accepted, measured |
| S4 | **Backups are full copies every day.** Seven daily archives are seven times the compressed database. | plan `ci`: a 90 MB archive in 9.3 s, restore in 1.7 s | Fine at this size; document the space needed (`docs/backups.md`); later, keep fewer old ones (7 daily, 4 weekly). | Open; the originals of books and documents are out of the archives, each once beside them (#219) |
| S5 | **At a year of 200 sources, lists, search, your five and the sources page miss 150 ms.** Three causes, found by profiling the `full` database: each list row looked up whether its article is kept with `memory.item_id = i.id`, which cannot use the partial index `memory_item` (`WHERE item_id > 0`), so it read every kept text for every row; stories grew article by article into topics of the year (one held 2,204 articles), and every row counts the sources of its story; a search looked up and sorted every match before keeping 50. The sources page read eight weeks of articles row by row. | plan `full` (74,000 stored articles, 4 CPU): unread 176 ms, a folder 209 ms, page 21 252 ms, a common word 483 ms, a phrase 452 ms, your five 543 ms, sources 241 ms | `AND m.item_id > 0` so the index is used; a story spans at most 72 hours (`store.StorySpan`, migration 22 breaks up longer ones; OpenSpec `bounded-stories`); a search walks `items_published` newest first and stops at the page; source stats counted in SQLite on the covering index `items_source_published`. | Fixed in #84: unread 7 ms, a folder 7 ms, a common word 20 ms, a phrase 23 ms, your five 31 ms, sources 88 ms (same database, after the graph is built) |
| S6 | **The scale test measured reads while the search graph was still being built.** After the vectors, the first start builds the graph of 74,000 × 8 vectors (44 s on 4 cores, about 85 s of processor) and every read shared the processor with it; RSS after start counted the build's garbage. A running server saves the graph and later starts read it (`internal/server/graphs.go`). | start 10.3 s, RSS after start 592 MB, peak while reading 594 MB | The test builds and saves the graph once, as a server does, then starts again and measures; the build is its own line. | Fixed in #84: start 3.9 s, RSS after start 154 MB |
### What holds

Plan `ci` on a 4-core machine (the weekly `full` run in 1 GB and 1 CPU writes its table to the workflow's summary):

| Measure | Got | Target |
|---|---:|---:|
| Vectors made a second, built-in model | 508 | ≥ 50 |
| Start until search is ready | 293 ms | ≤ 5 s |
| Memory after start (RSS, model included) | 196 MB | ≤ 400 MB |
| Peak memory while reading, fetching, backing up | 272 MB | ≤ 500 MB |
| First page of unread; page 21 of everything; a folder | 8 ms; 32 ms; 20 ms | ≤ 150 ms |
| Sources with unread counts (M12) | 29 ms | ≤ 150 ms |
| Memory: first page, search, categories | 3 ms, 4 ms, 4 ms | ≤ 150 ms |
| Your five of today | 64 ms | ≤ 150 ms |
| Upgrade from v0.1.0 (a 137 MB database, accounts to one person included): open and migrate | 94 ms | ≤ 30 s |
| Upgrade from v0.1.0: vectors for every article again | 26 s | ≤ 30 min |

Retention keeps 500 articles a source, so 200 sources hold about 100,000 articles however much they publish (the
`full` plan publishes about 390,000 in a year); what a person kept or chose is kept as well, without limit.

## How this was checked

- Read every Go package and the main web modules; compared the store, outbound and server with OpenTodo's.
- `go test -race ./...` and `go test -coverpkg=./internal/... ./internal/...` (80.1 % of statements).
- A first, throwaway scale test (replaced by "Scale, measured" above): 200 sources × 500 articles (100,000). Listing 50 unread: ~1 ms. Counting
  unread: ~60 ms. Searching a word every article has: ~250 ms. Refetching an unchanged 500-item feed: ~12 ms.
- Reproduced H3 with a three-item JSON Feed.
