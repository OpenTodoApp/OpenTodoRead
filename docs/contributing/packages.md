# Packages and conventions

The long form of `AGENTS.md`: where things live and how they are written. When a rule is missing here, do what
OpenTodo does (`docs/contributing/packages.md` in its repository).

## Server (Go)

| Package | What it does |
| --- | --- |
| `cmd/opentodoread` | The server: one binary, one SQLite file, the web app embedded. Variables start with `OTR_`; none is required. |
| `skills` | The agent skills (`opentodo-read-cli`, `opentodo-read-mcp`), embedded for `otr skill`, zipped in each release and copied into the Claude Code plugin in `deploy/claude-plugin/opentodo-read`; tests check they name every MCP tool and `otr` command and nothing else. |
| `cmd/otr` | The command line: sources, articles, the edition, marking and saving, with a personal token. |
| `internal/server` | Every route, with its policy (`signedIn`, `public("reason")`, `.demoDenied()`, `.humansOnly()`); the MCP server at `/mcp`; the Google Reader API for other RSS apps, with FreshRSS's answers (`apps.go`); the demo, a `Server` on a copy of the database for each visitor (`demo.go`). |
| `internal/store` | Everything Read knows, in SQLite with FTS5. One database, one person: no function takes a user. Migrations are added after main's last one, never changed once on main (`scripts/check-migrations.sh`). |
| `internal/fetch` | Keeps sources up to date, politely: conditional requests, longer waits after failures; looks for the feed of an address (`find.go`), measured on real sites by `TestFindOnRealSites`; makes an article of what changed in a watched page (`watch.go`). |
| `internal/feed` | RSS, Atom and JSON Feed into one shape; finds the feeds a page names or links and where platforms keep theirs (`discover.go`, `known.go`), and the lists of links of a page that has none (`page.go`); reads a page for what it says, to watch it (`watch.go`). |
| `internal/discover` | New sites about a subject: the search engines the owner may set up (`engine.go`, one function each) and the way from their answers to sites worth following (`discover.go`): pages that recommend, sites that can be followed and still write; and the pages of the last week for a watcher (`Latest`). Measured on the real web by hand with `TestDiscoverOnTheWeb`. |
| `internal/transcript` | What is said in an episode, from the files podcasts publish (WebVTT, SubRip, JSON, HTML, plain text), as paragraphs with who and when. |
| `internal/content` | Makes a source's HTML safe to show (allow-list). |
| `internal/outbound` | The only way out to another server: refuses private and local addresses unless `OTR_ALLOW_PRIVATE`. A source the person chose is read through `OTR_PROXY` (`proxy.go`). |
| `internal/oidc` | Signing in with the owner's OpenID Connect provider: discovery, the code flow with PKCE, the identity token's checks, with the standard library alone. Ported from OpenTodo's package of the same name; a fix there belongs here too. `oidctest` is a provider for tests. |
| `internal/themes` | Checks a theme document as OpenTodo does; its code and examples are copied by `scripts/sync-themes.mjs`. |
| `internal/opml` | OPML in and out. |
| `internal/diff` | What changed between two versions of a text, by paragraph and by word; a short line in which only a number changes counts as the same. |
| `internal/words` | Splits text into the words search, rules and vectors share. |
| `internal/vindex` | Where vectors are searched: the `Index` interface (put, remove, get, compare, search) and `Memory`, which keeps whole texts at 4 bits (HNSW above `GraphFrom` ids, saved in `<data>/index/` by `internal/server/graphs.go`) and every vector as 1 bit, and re-ranks candidates with exact vectors from a `Loader` (the store). Another index implements `Index`. |
| `internal/sound` | Speech to text and text to speech through the services the person set up: cutting an episode at its pauses and joining its words with their times; saying an article a few paragraphs at a time and joining the MP3. |
| `internal/galaxy` | The map of the articles: from their vectors, each star's closest ones, the themes (communities in that graph), the places and the names. `internal/server/galaxy.go` draws it when someone looks and keeps it in `<data>/index/galaxy.json`. `worlds.go` places the sources from it, and `internal/server/worlds.go` says what stands out among them. |
| `internal/tabletop` | Where cards lie on a table: free places for new ones, the groups they make, and everything in order by subject or by links. Arithmetic alone; `internal/server/tables.go` gives it the cards and the vectors. |
| `internal/names` | The names of people, organisations and places in a text, by how they are written and a few lists in several languages; the sentence that says who one is. `internal/server/atlas.go` reads every article once, and again when its text changes. |
| `internal/embed` | Vectors: the built-in multilingual model (`model/`, rebuilt by `scripts/model/build.py`), an external embedding model, or hashed words; passages of long texts, packed int8 vectors. |
| `internal/observe` | How the server is doing: metrics in Prometheus's format, what each background job did last, spans over OTLP. Written by hand, no dependency. A new background job runs through `Observer.Run` and is named in `observeSelf`. |
| `internal/ai` | The model the owner configured (BYOK); the pretend model of the demo. Fetched text is always data. |

## Web app (React, TypeScript)

| Path | What it holds |
| --- | --- |
| `web/src/ui/` | Tokens and primitives, ported from OpenTodo's code (`Button`, `Field`, `Select`, `Switch`, `SettingsSection`, `SidebarItem`…), exported by `index.ts`. A screen never hand-makes one. |
| `web/src/fronts/` | Front pages: the page, the dialog that makes one, what it draws from. |
| `web/src/reader/` | The reader's pieces (sidebar, list header, rows, article, edition). They only draw what they are given. |
| `web/src/galaxy` | The galaxy page: the canvas (`SkyCanvas.tsx`), the arithmetic of its look and its groups (`sky.ts`), each star in its source (`worlds.ts`), what is beside it (`GalaxyPanel.tsx`, `WorldsPanel.tsx` for the sources) and the phone's sheet that holds it (`SkySheet.tsx`). |
| `web/src/tables` | The tables: the free space (`Space.tsx`), the same as a list for a phone (`Column.tsx`), the text with its sources (`Writing.tsx`), the arithmetic (`cards.ts`), and saving, undoing and trying again (`useTable.ts`). |
| `web/src/atlas` | The atlas: where names stand (`arrange.ts`), the map (`NameMap.tsx`), its first page, the page of a name, and the quiet names of an article (`quietNames.ts`). |
| `web/src/time` | What fits in the time one has: the page (`TimePage.tsx`), changing a piece without the server (`choose.ts`), and going through it (`sitting.ts`), which lives on the device, hears the end of a sound before the queue does and needs no screen. `internal/server/sitting.go` chooses. |
| `web/src/stats` | The statistics page and its charts, drawn by hand. |
| `web/src/Reader.tsx` | The reader's state and its calls to the server. |
| `web/src/theme/` | Themes: OpenTodo's documents, catalogue and kit (copied by `scripts/sync-themes.mjs`), the choice, and reading a theme from a file, a paste or a link. |
| `web/src/settings/` | The settings page, one file per section, at `/settings/<section>`. |
| `web/src/proposals/` | Design proposals for the maintainer to choose, on the fixed data of `api-fixtures.ts`. |
| `web/src/i18n/words.ts` | Every word a person reads, in English and Italian; Ukrainian is in `uk.ts` and Russian in `ru.ts`, each fetched only by who reads in it. |
| `web/src/api.ts` | The HTTP API's types and calls. |

## Conventions

- **Go:** errors returned, not logged and returned; context first; time from `Server.Now`; table tests next to the code.
- **TypeScript:** no `any`; a component's props are typed where it is declared; state in the screen, drawing in the
  pieces; tests with Testing Library in what a person sees (roles and names).
- **Design:** tokens only (the token test fails on a raw colour); icons from `web/src/ui/icons.ts` (copied from
  OpenTodo's set), never emoji; every new piece has its story, every story passes axe and has visual baselines.
- **Words:** plain and short, the person's language, no taglines or helper text a layout could make unneeded.
- **Data:** dates are stored in UTC and shown in the person's language and zone.
