# Threat model

This page says what an OpenTodo Read server protects, from whom, and how we know. It follows
[OpenTodo's threat model](https://github.com/OpenTodoApp/OpenTodo/blob/main/docs/security/threat-model.md) in shape.
Each attacker profile lists:

- **Defended:** what the attacker cannot do.
- **Mechanism:** the code that stops them.
- **Verified by:** the tests that fail if the mechanism breaks.
- **Not defended:** what remains possible, said plainly.

Where a control has no automated test, the page says so. It describes the code on `main` at the time of writing and is
reviewed by the project's maintainer; an independent review is welcome. [SECURITY.md](../../SECURITY.md) is the summary
for people who run Read and the disclosure policy.

## Assets

| Asset | Where it lives | Why it matters |
| --- | --- | --- |
| What a person follows and reads: sources, folders, read and later states, rules, watchers, the five of today | `<data>/read.db` | Reveals interests, politics, health, work |
| The memory: kept articles with their full text, highlights, notes, categories | `<data>/read.db` (`memory`, `marks`) | A person's long-term notes |
| The galaxy: where each article is on the map and the words that name its themes, taken from titles | `<data>/index/galaxy.json` | What a person follows |
| The atlas: the people, organisations and places in the articles and in what is kept, and what the person said of them | `<data>/read.db` (`names`, `item_names`, `kept_names`) | Who and what a person reads about, gathered |
| The statistics: how many articles arrived, were opened or searched for, by the hour and the source; no titles, no searches, no questions | `<data>/read.db` (`activity`) | When a person reads, and which sources |
| Who the owner is to their provider: issuer, subject, and the address shown; the client secret is only in the server's variables | `settings` (`identity`) in `<data>/read.db` | Whoever changes it signs in as the owner |
| Account credentials | `owner` (argon2id), `sessions`, `tokens` (SHA-256 of random secrets) | Account takeover |
| The AI provider's keys | `<data>/secrets/ai.json` (0600); the address and model in the `ai` setting | Spending the owner's AI account; a pivot to their provider |
| The keys of the services that write and speak | `<data>/secrets/ai.json` (0600), beside the AI's; its address and model in the `sound` setting | Spending the owner's account there |
| Sounds made of articles | `<data>/sounds/` (0600 files in a 0700 folder), and the devices that played them | Say what the articles say; no more secret than the database |
| The key of the search engine for new sites | `<data>/secrets/web.json` (0600); the engine and the address in the `web_search` setting | Spending the owner's searches there |
| Names and passwords of sources that ask for them | `<data>/secrets/sources.json` (0600), by the source's id, each with the one site it is for | Reads what the person pays for or what their company keeps to itself |
| The owner's OpenTodo token | `<data>/secrets/opentodo.json` (0600); the address in `otd_link` | Reads and writes that person's tasks in their OpenTodo |
| The token of the owner's Notion, the password of their folder and the address of their own | `<data>/secrets/services.json` (0600); the addresses in `services` | Acts as that person in their Notion, as far as the token goes; reads and writes their files on that server; sends to their flow |
| The image key, the hook key and the push key | `<data>/secrets/server.json` (0600) | Without the first the image route is an open proxy; with the second anyone can pass for Read to a watcher's address, or to the address what is kept goes to; the third signs notifications |
| Images of articles opened | `<data>/cache/images` (0700, at most 256 MB, least recently used out first; not in backups) | Shows what was read, as the database does |
| Backups | `<data>/backups/read-*.tar.gz` (0600, folder 0700): the database and every secrets file; the originals they need are beside them | Everything above at once |
| A server that several people shared before it became one person's: the copy made at the update | `<data>/read-before-single-user.db` (0600), only when there were others; the operator deletes it | Everyone's reading and password hashes as they were; no keys |
| The originals of books and documents a person brought in | `<data>/originals/` and `<data>/backups/originals/` (0600 files in 0700 folders, named by their SHA-256); with `OTR_S3_URL`, the owner's bucket | What a person reads, and their own documents |
| The server's network position | The machine Read runs on | A reader fetches addresses people type: the classic SSRF target |
| Availability | One process, one SQLite file | The owner's reading; on the demo, every visitor's |

## Trust boundaries and entry points

| Boundary | Entry point | Who is on the other side |
| --- | --- | --- |
| Internet → server | The app's files, `/api/v1/*`, `/mcp`, `/accounts/ClientLogin` and `/reader/api/0/*` (also under `/api/greader.php`), `/healthz`, `/readyz`, `/metrics` | Anyone; the owner signed in; tokens of scripts, the CLI and agents; other RSS apps with their own password |
| Server → the internet | `internal/outbound`: feeds, sites, images, watcher hooks, push services, previews, article pages | Any server a source or a person names, and whoever controls its DNS |
| Server → a person's OpenTodo | `internal/opentodo` through `outbound` | The OpenTodo the person linked, with their token |
| Server → the other services a person connects | `internal/services` through `outbound` | `api.notion.com` with their token, the WebDAV server and the address they wrote |
| Server → a person's mailbox | `internal/mail` through `outbound.Dial`, TLS only, read-only | The IMAP server the person named, with their app password |
| Server → the owner's OpenID Connect provider | `internal/oidc` through `outbound.ForSignIn` | The provider in `OTR_OIDC_ISSUER`, only when someone signs in with it or connects it |
| Browser → the owner's OpenID Connect provider and back | `/api/v1/oidc/start`, `/api/v1/oidc/callback` | Anyone with an account there |
| Server → trace collector | `internal/observe` through `outbound.ForCollector` | The collector in `OTR_OTLP_URL`, only when the owner sets it |
| Server → the owner's S3 storage | `internal/bucket` through `outbound.ForStorage` | The storage in `OTR_S3_URL`, only when the owner sets it: the originals of files, each by its hash, and nothing else |
| Server → the person's own service for the whole text | `fetchFromService` (`internal/server/pages.go`) through `outbound.Client` | The address the person gave a source, only for that source: the addresses of its articles, and nothing else |
| Server → AI provider | `internal/ai`, `internal/embed` through `outbound.ForModel` | The provider the owner configured; the external search model, only when the owner chose one (the built-in model makes no request) |
| Server → search engine | `internal/discover` through `outbound.ForModel` | The engine the owner set up, when somebody searches for new sites and, every 8 hours, for each watcher told to look on the web: the words and the language |
| Server → speech services | `internal/sound` through `outbound.ForSound` | The services the owner configured, only for an episode someone asked to have written or an article to have said |
| Fetched text → browser | Article HTML, letters, titles, summaries | Whoever wrote the feed or the newsletter |
| Fetched text → AI | Questions, summaries, passages, translations, tags, collections, rules on what articles are about, the five, front pages, ordering the memory | Whoever wrote the feed, trying to steer the model |
| Host → data | `/data` volume | The operator, a backup, a stolen disk |
| Page → phone app | The bridge (`web/src/appShell.ts`): today's five, sign-out, notifications on and off | The saved server's own page only: Android's web message listener and iOS's message handler accept the saved origin's main frame; an article's embedded page of another origin is not heard |
| Phone app → server | `/api/v1/widget/today` and `/api/v1/widget/news`, with the widget's own key (`internal/server/widget.go`) | Whoever holds the key reads the titles, sources and reading state of today's five, and the notifications of the last days once the person allowed that phone, and nothing else |
| Phone app → a server that asks for a certificate | `ClientIdentity.swift`, `ClientCert.kt`: the certificate the person chose, offered to the host and port it was chosen for and to no other (`ClientIdentityTests.testOnlyForItsServerAndForgotten`) | The person's own server or its proxy |

## Attacker profiles

### Anonymous internet user

- **Defended:** reading or changing anything without signing in; making the account without the setup code, or a
  second one with it; guessing passwords quickly; making a signed-in browser change something from another
  site (CSRF); framing the app (clickjacking).
- **Mechanism:** every route registered with `s.handle(pattern, policy, handler)` (`internal/server/server.go`), public
  only with a written reason; argon2id passwords and hashed session and token secrets
  (`internal/store/owner.go`, `tokens.go`); an `owner` table of at most one row; 10 attempts a minute per address on setup, sign-in, the demo and fetching
  routes (`internal/server/limit.go`); the `Origin` check for every non-GET request without a token; `/mcp` refuses
  those with 401 whatever their `Origin`, before the cookie is looked at (`TestMCPNeedsAToken`); `SameSite=Lax`
  cookies; `frame-ancestors 'none'`.
- **Public by design:** `GET /api/v1/openapi.json`, the API's description: routes and shapes, no one's data; without a
  session or token it says the API's version (1), not the server's (`TestOpenAPIServed`).
- **Verified by:** `TestEveryRouteHasAPolicy`, `TestSignedOutAndUnknownRoutes`, `TestChangesFromAnotherSiteAreRefused`,
  `TestHealthAndStatus` (`internal/server/server_test.go`), `TestOneOwner` (`internal/store/single_test.go`).
- **Rate limit:** 10 attempts a minute per IPv4 address or IPv6 `/64` on signing in, setup and the demo;
  spraying addresses cannot reset it, because a full table refuses new addresses instead of forgetting the old ones
  (`TestLimiterIsNotResetBySprayingAddresses`, `TestLimitsCountAnIPv6NetworkAsOne`).
- **Without `OTR_PUBLIC_URL`** the `Origin` must be the request's own `Host` (`ownOrigin`,
  `TestWithoutAPublicAddressTheOneInUseCounts`). A page whose name is made to resolve to the server (DNS rebinding) passes
  that check, but holds no cookie, so it can only try the setup code or a password, 10 times a minute. A server the
  internet reaches should set it. `X-Forwarded-Proto` is believed only from a private network, and decides only whether
  the visitor's own cookie is `Secure`.
- **A forgotten password** is replaced only by `opentodoread reset-password`, run where the data folder is
  (`cmd/opentodoread/main.go`): no route, no link and no mail does it. It makes a password of 99 random bits, prints it
  once and ends every sign-in. It takes none as an argument, so none is left in a shell's history; one chosen in
  `OTR_NEW_PASSWORD` is never printed. Verified by `TestResetPassword`.
- **A new email address** (`internal/server/profile.go`) needs the password, 10 tries a minute, from a session and never a token, so
  a browser left open does not give the server away. It ends no sign-in, and `reset-password` prints the address: one
  written wrong locks nobody out. A photo must be a JPEG of 256 by 256 pixels, checked before it is decoded, and is encoded
  again, so its metadata is not kept; it is served signed in, sandboxed. Verified by `TestNameAndEmail`, `TestFace`,
  `TestDemoKeepsItsFace`, `TestResetPassword`.
- **Not defended:** a new address is not checked with a message, because Read sends none; whoever reads the output of that command, such as a log that keeps it, has the password until the owner
  changes it, and so does whoever reads the server's variables while `OTR_NEW_PASSWORD` is there; many networks can still try many passwords; there is no per-account lockout, and no second factor or passkeys but those of the owner's provider. Behind a
  proxy on a private network, the last `X-Forwarded-For` hop is believed from any private address, so a client that can
  reach the server directly from a private network can choose its address for the limit.

### Somebody else at the owner's provider, or whoever meddles with a sign-in there

- **Defended:** coming in as anyone but the identity the owner connected, by being the first or by having the owner's email
  address; connecting an identity from a browser left open, with a token, or by making the owner's browser do it; using an
  answer of the provider twice, in another browser, or meant for another app; a forged identity token; sending the
  provider's answer, or the client secret, elsewhere; locking the owner out.
- **Mechanism:** the identity is an issuer and a subject, kept only when it comes back to the session that asked, after the
  password, and in the place of no other (`oidcConnect`, `oidcBack` in `internal/server/oidc.go`); `humansOnly()` and the `Origin` check on connecting and
  disconnecting; the authorization-code flow with PKCE (S256), a `state` and a `nonce` in an `HttpOnly`, `SameSite=Lax` cookie
  signed with a key of the process, for ten minutes and once (`internal/oidc/state.go`); the token's signature checked with
  the provider's published keys, RS, PS, ES256 and EdDSA only, then issuer, audience, `azp`, times and nonce
  (`internal/oidc/jwt.go`); the way back made from `OTR_PUBLIC_URL`, never from the request; no redirect followed and no
  proxy used for the provider (`outbound.ForSignIn`), https alone; ten attempts a minute per address on every route, the two that a browser opens refusing to be anything but a page, and
  ten seconds between two questions to a provider that fails or for a key it does not have. What went wrong is told as one of
  a few codes, whose words the app has; the rest is in the log.
  `OTR_OIDC_SSO_ONLY` counts only while an identity of that issuer is connected, and `reset-password` disconnects it.
- **Verified by:** `internal/server/oidc_test.go` (`TestTheOwnerSignsInWithTheirProvider`,
  `TestASignInBelongsToWhoStartedIt`, `TestAProviderThatFails`, `TestOnlyTheProvider`, `TestProviderCookiesAndLimits`,
  `TestNoProviderOnTheDemo`), `internal/oidc/oidc_test.go` and `FuzzVerifyIDToken`, `TestSignInFollowsNoRedirect`,
  `TestSettingsProvider`, `TestResetPassword`.
- **From the phone apps:** the system's browser signs in, not the web view, and does not get the session. The app's address,
  `opentodoread://sso`, is one any app can claim, so the code sent there needs the verifier of the app that started (S256),
  counts once, right or wrong, and lasts two minutes; the app takes only an answer with its own state. A page asks the person
  first, naming the server and the account, so another app cannot start a sign-in and get it without a word: its ticket is not
  the code, its form is refused from another site (`Origin`) and it cannot be framed. Only the owner's identity gets that far; three wait at once, in memory
  (`internal/oidc/handoff.go`, `internal/server/oidc_app.go`, `SystemSignIn` in `mobile/`). Verified by
  `internal/server/oidc_app_test.go` and `SystemSignInTest(s)`. Not defended: an app that pretends to be Read, and is
  confirmed by the person.
- **Not defended:** whoever runs the provider, or takes the owner's account there, comes in: the provider's own second factor
  is what protects it. A sign-in in Read outlives the one at the provider, until it is not used for 90 days: closing the account there
  signs no device out; disconnecting does. Signing out of Read does not sign out of the provider: on a shared computer, sign out
  there too, or the next person comes in with one press. Whoever learned the password may have connected an identity of their own,
  and a new password leaves it: the settings show whose it is, and disconnecting removes it. With `OTR_OIDC_SSO_ONLY` the password still confirms changes to the account. Whoever
  can write the database can connect an identity, as they can change the password.

### Whoever reads the metrics, traces or log

- **Defended:** learning what a person reads, searches or follows from them; opening anything else with the metrics
  token; reading them without a token.
- **Mechanism:** `/metrics` answers the owner, or the bearer token `OTR_METRICS_TOKEN` compared in constant time, which no
  other route accepts (`policy.orSecret`); labels, spans and request lines carry the route's pattern, never the address,
  the query or a source; a made-up tool name is counted as `unknown`; a span that failed has no error text.
  `/healthz` and `/readyz` are public and say only which part is not working.
- **Verified by:** `TestMetrics`, `TestReadyAndHealth`, `TestTheRequestLog` (`internal/server/observe_test.go`),
  `TestSpansReachTheCollector` (`internal/observe/observe_test.go`).
- **Not defended:** the counts themselves say when someone reads and how much. The log names the address of a source that
  cannot be fetched, and `GET /api/v1/health`, for whoever is signed in, names failing sources. The collector's address is the
  owner's choice and may be on the local network.

### Backups

- **Defended:** someone signed out or the demo reading a backup; a token downloading one; a crafted or damaged archive
  writing outside the data folder or restoring a changed database.
- **Mechanism:** `/api/v1/backups` routes are signed in and `demoDenied()`, the download also `humansOnly()`; the download
  serves only names that match `read-YYYYMMDD-HHMMSS.tar.gz` in the backups folder (`backup.Path`); restore accepts
  only the database and `secrets/<name>.json` that the manifest names, checks each size and SHA-256, refuses a newer
  database and a database in use, and keeps what it replaces. The originals beside the archives are found only by a hash of 64
  hexadecimal digits (`store.OriginalPath`), so no archive names a path, and one is brought back only if it matches that hash.
- **Verified by:** `TestBackups`, `TestNoBackupsOnTheDemo` (`internal/server/backups_test.go`),
  `TestMakeListPruneAndRestore`, `TestADamagedOrForeignArchiveIsRefused` (`internal/backup/backup_test.go`),
  `TestBackupOriginals`, `TestPruneOriginals`, `TestRestoreOriginals` (`internal/backup/originals_test.go`).
- **Not defended:** backups are not encrypted: whoever can read the data folder or a copy of it reads every secret, as
  with `secrets/` itself. The manifest's checksums catch damage, not an attacker who rewrites both archive and
  manifest. Copies elsewhere are the owner's job. An original beside the backups is a link to the one in use where the disk makes
  links: it survives a deletion, not a program with the server's rights that writes into the file, nor a broken disk.

### Originals in the owner's storage

- **Defended:** a file changed or cut short in the storage or on the way; the key of the storage going elsewhere or into the log; one server
  removing the files of another, or a file that is not an original.
- **Mechanism:** off unless the operator sets `OTR_S3_*`; no route, token or person can set or change it. Each request is signed (Signature Version
  4) with the SHA-256 of what it carries; a redirect to another site is refused (`outbound.ForStorage`), and the secret is in no error or log
  line (`bucket.Config`). What comes back is given to nobody unless it matches its hash (`store.KeepOriginal`). A file leaves the disk
  only when the storage has just listed it with its size. Read writes, lists and deletes only in a folder whose random name is in its
  database, and deletes only names that are a hash, 30 days after the last article that had it went.
- **Verified by:** `TestSign`, `TestBucket`, `TestConfig` (`internal/bucket/bucket_test.go`), `TestOriginalsInTheOwnersStorage`,
  `TestEachServerHasItsPlaceInTheStorage` (`internal/backup/storage_test.go`), `TestMakeRoomKeepsWhatWasOpenedLast`
  (`internal/store/storage_test.go`).
- **Not defended:** whoever runs the storage reads the files, which are not encrypted, and can lose them: most have no other copy. With an `http`
  address, so can whoever is on the way. The key is in the environment of the process, as the other secrets of the operator are. Two servers
  started from the same backup with the same storage share a folder, and each removes what the other alone still has, after 30 days.

### Token holder (script, CLI, agent over MCP)

- **Defended:** changing the account, the AI, or tokens, including making another token; signing out the person;
  sending articles to an address of the token's choosing by making it the external search model.
- **Mechanism:** `humansOnly()` on those routes; a request with a bearer token ignores cookies, so a page cannot ride a
  token; MCP accepts the same tokens and calls the same store functions. `PUT /api/v1/search` lets a token choose only
  the built-in model or words, which send nothing anywhere, or keep the external model as it is (`setSearchModel`);
  trying an external model is `humansOnly()`.
- **Verified by:** `TestTokens`, `TestTokensOnTheDemo`, `TestMCP` (`internal/server/agents_test.go`), `TestSearchModel`
  (`internal/server/searchmodel_test.go`).
- **Not defended:** a token has no scopes: it reads and orders everything its person can (sources, memory, rules,
  watchers, the five). It does not expire; revoke it in Settings → Connected apps.

### The browser extension

- **Defended:** the extension reading pages the person did not save, outside the sites they chose; the token or a page going anywhere but the person's Read; a page
  taking the token.
- **Mechanism:** `extension/manifest.json` asks for the page in front of the person, when they press the button, and for one server,
  the one they name. It runs no script in pages otherwise, except on the sites the person chose for whole articles, each allowed in the browser's own question (`extension/sites.js`): there it takes the pages they open, opens none itself, and Read uses only those of articles it has (`fill`). No cookie or password of a site is read or sent. On the page of a YouTube video it opens the transcript and closes it again. The page is copied in the page's own context, and the token stays in the
  extension's, in this browser's storage and not in the synced one. Its pages load no script but their own.
- **Verified by:** `web/src/extension.test.ts`, `TestFillAnArticle` (`internal/server/save_test.go`).
- **Not defended:** whoever can read the browser's profile has the token, as they have its cookies; it can be removed in Settings ›
  Tokens. With an `http://` address the token and the pages travel in clear. On a site
  chosen for whole articles, every page the person opens reaches their Read, which drops those that are no article of theirs.

### The player of a video

- **Defended:** YouTube learning what a person reads; the player, or a text that poses as one, reading or changing the app; a transcript
  carrying a script.
- **Mechanism:** the still picture comes through the image proxy, and the frame is made only by a press (`web/src/reader/Video.tsx`), at an
  address the server builds from an identifier of eleven letters (`content.VideoID`), for an article and for something kept. It is another site's frame, the only one the
  policy allows (`frame-src https://www.youtube-nocookie.com`, `internal/server/server.go`); no script of YouTube's runs in the app, and
  an article cannot bring a frame of its own (`content.Clean`): a YouTube frame in its page becomes a still picture through the image proxy and a
  link, written from the eleven letters alone (`internal/content/tidy.go`), and a press on it makes the same frame (`playHere`,
  `web/src/rich/dress.ts`). A transcript is read into plain paragraphs and escaped
  (`internal/transcript`), that of a Reader library too. A video added by its address asks YouTube for its title alone, from the server. To follow the video, the app
  hears the messages of that frame alone, from YouTube's address alone, and takes from them a number of seconds and whether it plays; it
  sends the frame one fixed message, that it listens.
- **Verified by:** `TestSaveAVideo` (`internal/server/save_test.go`), `TestImportLibraryVideos` (`internal/server/library_test.go`),
  `TestVideoID` (`internal/content/video_test.go`), `TestTidy` (`internal/content/tidy_test.go`), `web/src/rich/rich.test.ts`, `web/src/reader/Video.test.tsx`, `web/src/memory/KeptView.test.tsx`.
- **Not defended:** once pressed, YouTube sees the person's address, their browser, the video, and the address of this server, without
  which it does not play. It may keep something in the browser from then on.

### Another RSS app, or whoever finds its password

- **Defended:** an app's password opening the account, the AI, tokens, `/api/v1` or `/mcp`; the account's password or a
  token opening the apps' API; guessing a password; another site using the owner's cookie on these routes; keeping access
  after the password is removed; use on the demo.
- **Mechanism:** a policy of its own (`rssApp`, `internal/server/server.go`) whose visitor is read only from
  `Authorization: GoogleLogin auth=` (`appVisitor`, `internal/server/apps.go`). These routes never look at a cookie, so
  they need no `Origin`, and answer without CORS. A password is 100 random bits, stored as SHA-256, shown once; signing in
  allows 10 attempts a minute per address. What signing in answers is the password itself, so removing it ends every
  session of that app. The routes are `demoDenied()`. Bodies are at most 2 MB and lists 10,000 articles or 100,000 ids.
- **Verified by:** `TestAppPasswordOpensOnlyTheReaderAPI`, `TestAppSignInIsSlowedDown`, `TestAppsOnTheDemo`
  (`internal/server/apps_test.go`).
- **Not defended:** the password has no expiry and lets its holder read everything, keep and forget articles, and follow
  or unfollow sources. Some apps (FeedFlow) send it in the address when they sign in, which a proxy in front of Read may
  write in its log; Read's own log has the route only. Apps load images from the sites, which then see the device.

### Malicious or compromised source

A feed, a site, or whoever controls its DNS.

- **Defended:** making the server reach its own machine, the local network or cloud metadata (SSRF), including through
  redirects or a name that answers differently later (DNS rebinding); filling the disk or memory with an endless
  answer; running script in readers' browsers; learning who reads through images; steering the AI with text in an
  article.
- **Mechanism:** `internal/outbound` checks the address at connection time in the dialer's `Control` (private,
  local and special ranges, including NAT64, 6to4, Teredo and IPv4-compatible addresses), refuses
  non-http(s) schemes and user info, follows at most 5 redirects and checks each, ignores the environment's proxies, and limits time and
  size, before and after unpacking gzip (`internal/outbound/gzip.go`: only data that passes its checksum is read, and a broken
  answer is asked for once more, without compression); `internal/content` sanitises with bluemonday's user-content policy and rewrites images to the signed image
  route (as are the picture a feed names beside an article and a podcast's cover); the larger copy of a picture that the viewer asks for is signed the same way (`data-large`), and an image is at most 25 MB; the image route serves only `image/*` and an SVG opened alone runs in a sandbox;
  with `w=640` it draws a large JPEG or PNG again, smaller (`internal/server/covers.go`): one at a time, its size read before
  its pixels and none over 3000 by 3000, by Go's own decoders, only for an address the server signed; the AI gets fetched text only
  inside `<material>`, which it cannot close, each article written by `ai.Article` (every value escaped), with
  `ai.Guard` in every system prompt; an Atom `xml:base` only ever resolves to an http(s) address, and the images it
  points at still go through the signed image route; the Markdown of a summary is drawn without links, images or HTML
  (`web/src/ui/Markdown.tsx`), so an article that steers it cannot send the reader anywhere or load anything.
  An article's own page is read when its feed cuts it: when the person opens it, asks for it or for its summary, and in
  the background for the five, what is put off or kept and the sources they chose (`internal/server/pages.go`). Its link goes
  through the same client (`Client.Check` first, then the dialer's check), 20 seconds, 4 MB, HTML only, at most 60,000
  elements, three tries, never on the demo. The article found in it (`content.Article`) passes through `content.Clean`
  like a feed's HTML: same allow-list, images through the signed route; it reaches the AI as material like any article.
  Formulas that come as MathML keep only the elements of MathML Core and a few attributes of size and spacing: no link, no style, no
  `annotation-xml`, where HTML could hide (`mathElements`). Those written in TeX are drawn in the app by Temml, without its
  commands that make links, pictures or attributes (`trust` off), at most 4000 characters each and 200 expansions; what it draws is MathML alone
  (`web/src/rich/rich.test.ts`). Of the names a page gives its parts only those its own links lead to stay, each renamed `in-1`, `in-2`…, so none can pass for a part of the
  app.
  Tidying a page (`internal/content/tidy.go`) takes time that grows with its size and no faster: of one element at most 100 attributes and
  2,000 characters of classes are read, a formula is looked for only right beside its picture, and a gallery has at most 20,000 elements (`TestTidyHasAnEnd`).
  The same page says who may read the article (`content.Access`: JSON-LD, read by Go's decoder to a depth of five, and two attributes; of it only
  "paid" or "free" is kept, never text). For a rule on that, Read asks for the page of each article that meets its other conditions
  (`internal/server/access.go`): by the same client, one at a time in the background with two seconds between two of one site, or ten when the person tries the rule;
  a source whose pages say nothing is asked for one a week. Never on the demo (`TestASiteThatNeverSaysIsLeftAlone`, `TestTheDemoLooksAtNoPage`). Not defended:
  a site that declares what is not so, which can have such a rule take, or leave, its own articles.
  The page is asked for once more, by the same way, a day after for an article the person chose, or when its feed changes
  (`lookAgain`); one that gives much less than before is not taken. What an article said before an edit is kept as plain
  text, at most ten versions of 200,000 characters, and compared in bounded time (`internal/diff`, `TestLongTexts`); the app
  shows it as text, never as HTML.
  A page without a feed is followed by its links (`internal/feed/page.go`): fetched by the same client, parsed as HTML and
  never run, at most 200,000 nodes, 5,000 links and 200 articles. Only http(s) links without user info become articles, their
  titles and lines are text, escaped, then through `content.Clean`. The part of the page is a path of tags and classes of at
  most 300 characters, without pseudo-classes, also when it comes from an OPML file (`feed.CheckPath`).
  The names of articles there was no room for, and the links seen in a page, are noted so that they do not come back as new: beyond
  4 MB of one source, those no longer in it are forgotten (`leave` in `internal/store/items.go`, `TestAFeedOfNewNamesHasAnEnd`).
  A page watched for what changes in it (`internal/feed/watch.go`, `internal/fetch/watch.go`) is fetched by the same client and never
  run: at most 200,000 nodes, 2,000 lines of 2,000 characters and 200 kB of text are kept, and looking for a
  piece ends after 400,000 nodes, or 40 MB of text, however deep the page (`TestDeepPages`). A page that differs is asked for once more, two seconds
  later. What changed is escaped text between marks Read writes, then through `content.Clean`, so a page cannot put markup in the article; the
  piece watched is a path held to the same check as above, with a number, also from an OPML file (`feed.CheckWatch`). Its price is
  read from JSON-LD of at most 1 MB, to a limited depth. Closed on the demo. Verified by `internal/feed/watch_test.go`,
  `internal/fetch/watch_test.go`, `TestAPrivatePageIsNotWatched` and `TestTheDemoWatchesNoPage`. Not defended: a site that shows a server other words than it shows people.
  A page a browser or an agent sends to be read later (`internal/server/save.go`, at most 5 MB) goes through the same reading and
  cleaning as one Read asks for, and nothing is asked of its site. It may be as only the person sees it, behind a sign-in, so it is
  never in the feed of a shared collection.
  A file a person brings (`internal/document`, `internal/server/documents.go`) is anyone's too: at most 50 MB, one at a time; of a
  book at most 16 MB of text once unpacked and 10 MB a picture, read by name inside the archive and never written to the disk under
  it. What is in it goes through `content.CleanFile`, with the rules of any page; its pictures come through the signed image route,
  from the stored file. The original is a file of the data folder named by its SHA-256 and never by the name it came with
  (`internal/store/files.go`; `TestOriginals`), which is only a label in the database. A link to a place in the same file stays, as `#` and a name Read makes; the names in the file never reach
  the page, so it cannot take the name of something in the app, and the app looks for the place only inside that text. The contents of
  a long text (`web/src/reader/contents.ts`) take only the words of its headings, shown as text: at most 120 characters each, 300 of
  them, three levels; each leads to its own heading and never to an address (`web/src/reader/Contents.test.tsx`). The list of
  chapters a book gives of itself (`internal/document/chapters.go`) is held to the same, on the server and again in the app: names
  as text, the same limits, and only entries that lead to a place in that text, by an id Read makes; one that leads to a site, a
  script or a page the book does not have is left out (`TestCleanFileChapters`, `TestEPUBChapters`). A PDF or a Word document (`internal/document/docx.go`) is read by the server's own program started again (`opentodoread read-pdf`), without the server's
  settings, for at most two minutes and 1 GB, because its reader is a library and a file can be made to keep it busy; where the program
  cannot be started again, both are refused and never read inside the server. The original is
  given back only to who is signed in, sandboxed and as a download, except a PDF, which the browser's own viewer opens. The pages of a
  PDF are also drawn in the app (`web/src/reader/pdf.ts`) by PDF.js, served by Read, in a worker and under the app's own content
  security policy, which it did not loosen: no `eval`, no WebAssembly, nothing asked of another server. Only pictures of the pages are
  made: the scripts, forms and links of a PDF are not run or shown. Closed on the demo. Verified by `TestDocuments` (`internal/server/documents_test.go`),
  `TestCleanFile` (`internal/content/file_test.go`), `TestEPUBTooLong`, `TestDOCX`, `TestWordAndPictures`, `TestApart` and `FuzzPDF`
  (`internal/document/document_test.go`). Not defended: a flaw in the library that runs code would have the rights of the server's
  user; a flaw in the browser's PDF viewer; a flaw in PDF.js that runs code would act as the app, within its
  content security policy.
  A web page kept by its address (`internal/server/keep_page.go`) is read the same way, once each time the person or an
  agent of theirs asks: only http(s), without the name and password an address may carry; one on a private network is
  kept as a link and never asked for.
  The links a person saved in Pocket or Omnivore (`internal/server/imports.go`, `internal/readlater`) come from a file that
  is anyone's: at most 500 MB, on the disk without a name while it is read, 50,000 links, 4 MB unpacked for a page and 2 GB in
  all; nothing in it is written under a name it gives; its pages are sanitised as fetched ones are, and its addresses are
  asked for as a kept page's, one at a time and at most five of a site in a pass. Closed on the demo.
  A Readwise Reader library (`internal/server/library.go`) is two files sent as one form, within the same 500 MB and the same
  limits. The names in its zip only say which row of the list a file is for; its PDFs and EPUBs, 50 MB at most, are read as
  those a person sends are, one at a time, and one that is locked or damaged is passed over. Verified by `TestImportLibrary`
  (`internal/server/library_test.go`) and `TestReaderLibrary` (`internal/readlater/highlights_test.go`).
  A large file may come in parts (`internal/server/uploads.go`), 16 MB at most each and 500 MB together: signed in only, closed on the
  demo, under a random name the server gives. Three are on the disk at most, without a name, for an hour after their last use; a restart
  leaves none. Verified by `TestImportParts` (`internal/server/uploads_test.go`).
  Highlights from a Kindle or Readwise (`internal/readlater/highlights.go`) come the same way, 100,000 at most, 64 MB of
  text; they are words, escaped, never HTML. Verified by `TestImportHighlights` (`internal/server/highlights_import_test.go`).
  Finding a feed asks a site for more than the address typed (`internal/fetch/find.go`): what its page names or links, the
  usual addresses, its blog. Each request goes through the same client, so none reaches a private address whatever a page
  says; at most 24 in 20 seconds, three at a time, 16 MB each, none after a 429. Only a person who is signed in starts it.
  For a podcast on Apple Podcasts, Apple is asked for its feed; for `@name@server`, that server is asked where the account's page is, and only an https
  address is believed. Verified by `TestAccountPage` and `TestFindIsPolite` (`internal/fetch/find_test.go`).
  For an account of Bluesky or Mastodon (`internal/social`, `internal/fetch/social.go`) the posts, and whom it follows, are asked of the
  network without any account or key: of `public.api.bsky.app`, only when a source is on Bluesky, and of the account's own server, which
  a next part of a list cannot leave. The answer becomes HTML that is sanitised like any article; each list of accounts is at most
  thirteen questions, started by the person, closed on the demo, and each address in it is checked as an import's. At most 200 posts of an
  answer are read, and a very long post is quoted by its start above those that reply to it, so many replies to one post cannot fill the memory. Verified by
  `TestBlueskyThreads`, `TestMastodon`, `TestManyRepliesToALongPost` (`internal/social`) and `TestFollows` (`internal/server/follows_test.go`).
  An episode's sound is passed on by `GET /api/v1/items/{id}/audio` (`internal/server/audio.go`), so that its host and the
  counters in front of it see the server and never the listener. The route takes an article's id, not an address; the
  same client checks the address and every redirect; only what says it is sound comes back, with `nosniff` and a policy of
  its own that sandboxes it, without the host's cookies; nothing is kept. It has no limit of size or time, as an episode is
  long, and ends when the listener goes. When a host gives only the whole episode, the server reads up to the part asked for
  and drops what comes before (`audio_part.go`); a size the host does not say is counted by reading once, at most 15 seconds and
  1 GB, and only the number is remembered. Closed on the demo. Verified by `TestAudio`, `TestAudioFromAHostWithoutParts`,
  `TestNoAudioFromPrivateAddressesNorOnTheDemo` (`internal/server/audio_test.go`).
  An episode's transcript (`internal/transcript`, `fetchTranscript` in `internal/server/pages.go`) is a file of anyone's that the
  feed names: asked for as a page is, at most 16 MB, and none of its markup is kept, only its words, escaped, up to 600,000
  bytes. Verified by `TestTranscript`, `TestTranscriptFromPrivateAddresses` (`internal/server/transcript_test.go`).
  An article is said by the voice of the person's device (`web/src/player/speech.ts`): the server sends nothing to anyone, and a
  voice that the browser says is remote (`localService` false), which would send the text to its maker, is never offered
  nor used. Verified by "never uses a voice that sends the text away" (`speech.test.ts`). Not defended: a browser or a
  system that calls local a voice that is not.
- **Defended, too:** a list of feeds that would turn the server into a fetcher of thousands of addresses, or keep
  private addresses as sources: an OPML import checks each address as the fetcher will (`Client.Check`) and skips the
  refused ones, and the server follows at most `store.MaxSources` (2,000) sources, by hand or by import.
  Of a text with many addresses, `POST /api/v1/sources/look` asks at most 50, four at a time and 40 seconds each, through the same
  fetcher, redirects included; the feeds of a file are only listed, not asked. A password in an address is not given back. What
  sites say comes back as titles, shown as text. Closed on the demo. Verified by `TestManySourcesAtOnce`,
  `TestManyReachesNoPrivateAddress`, `TestManyIsClosedOnTheDemo` (`internal/server/many_test.go`).
- **Mending a broken source** (`POST /api/v1/sources/{id}/mend`) asks the address the source has and its own site, through the same fetcher, one
  request of the person for each source. The page of the site may name a feed anywhere: only one on the same host, or on a host below or above
  it, takes the place of the old address, so a domain that changed hands cannot slip another site into what the person reads through
  this. A source with a name and password is only tried again, never looked for elsewhere. Closed on the demo. Verified by `TestMendASource`
  (`internal/server/tidy_test.go`). Not defended: a new owner who serves a feed on the very same host.
- **A source's name and password** (HTTP Basic) go to the site they were given for and nowhere else: same host and port,
  never from https to http; not to a subdomain, a redirect elsewhere, or a feed that moved to another site, which has to be
  given them anew. `outbound.Login` decides it for the first request and every redirect (`signIn`), whatever the caller asks.
  The feed, its articles' pages and sound use them, and an image only when its signed address names that source, so another
  source's article cannot make Read ask for something with them. They are tried before they are kept, live in
  `<data>/secrets/sources.json`, print as their site alone, and go when the source is unfollowed. No answer, log, error or OPML
  export holds them: a source says only `kept`, `wanted` or `refused`. A token can set, replace or forget them, not read them.
  Closed on the demo. Verified by `TestALoginIsForItsOwnSite`, `TestALoginNeverFollowsARedirectElsewhere`,
  `TestALoginIsNeverPrinted` (`internal/outbound/login_test.go`), `TestASourceWithANameAndPassword`,
  `TestTheNameAndPasswordStayInTheSecrets`, `TestSourceLoginsSignedOutAndOnTheDemo` (`internal/server/logins_test.go`).
- **Defended, too:** stopping the server for everyone with one feed or page that Read's own code trips on. Each source, page and job
  runs in `observe.Safely`, which makes a panic an error that names the place in Read and never the content; a transaction it
  interrupts is rolled back. Verified by `TestSafely` (`internal/observe/safely_test.go`), `TestAFaultInOneSource`
  (`internal/fetch/fetch_test.go`), `TestAFaultInATransaction` (`internal/store/store_test.go`). Not defended: running out of memory,
  which the limits on sizes are for.
- **With a proxy** (`OTR_PROXY`, off unless the owner sets it): the dialer sees only the proxy, so `internal/outbound/proxy.go`
  resolves the name of every request and redirect first, and refuses it when any address is private, or when it has none.
  Only the sources the owner chose, a new one or a page being kept that does not answer directly, and images that do not load directly go
  through it; the AI's key, the mailbox, the OpenTodo token, the other services and hooks never do. The
  proxy's password is in no log and no error. Verified by `TestSourcesGoThroughTheProxy`,
  `TestTheProxyIsNeverAskedForAPrivateAddress`, `TestTheOwnersNetworkAndConnectionsDoNotUseTheProxy`,
  `TestAProxyThatDoesNotWorkIsNamed`, `TestParseProxyKeepsThePasswordToItself` (`internal/outbound/proxy_test.go`),
  `TestASourceThroughTheProxy` (`internal/server/proxy_test.go`).
- **Verified by:** `TestPublic`, `TestRefusesLocalAddresses`, `TestLimitsAndConditionalRequests`, `TestCompressedAnswers`,
  `TestRedirectIsChecked`, `TestRedirectsEndAndDialIsChecked` (`internal/outbound/outbound_test.go`),
  `TestImportChecksAddressesAndStopsAtTheLimit` (`internal/server/sources_limits_test.go`), `TestPrivateAddressesAreRefused` (`internal/server/reader_test.go`),
  `TestListsOfAPage`, `TestAPageWithoutArticles` (`internal/feed/page_test.go`),
  `TestClean`, `TestArticle` (`internal/content`), `TestACutArticleIsReadFromItsPage`,
  `TestTheDemoReadsNoPage` (`internal/server/pages_test.go`), `TestSummaryReadsThePageWhenTheFeedHasNoText`,
  `TestSummaryPageKeepsToPublicAddresses` (`internal/server/summary_page_test.go`), `TestKeepAnyPage`, `TestSaveForLater` (`internal/server/save_test.go`),
  `TestKeepPageKeepsToPublicAddresses`, `TestTheDemoKeepsNoPage` (`internal/server/keep_page_test.go`),
  `TestImportOmnivore`, `TestImportOnTheDemoAndPrivateAddresses` (`internal/server/imports_test.go`), `TestLimits`
  (`internal/readlater/readlater_test.go`), `TestReader` (images through the server, only with their
  signature), `TestChat` (`internal/ai/ai_test.go`: the guard and a stray `</material>`), `TestArticleEscapesEverything`,
  `markdown.test.tsx` (`web/src/ui`).
- **Not defended:** a source's name and password for an address without https can be read by anyone on the way, and by the
  owner's proxy when the source goes through it; the app says so where they are written. Given to an agent, they pass
  through its AI provider. Behind `OTR_PROXY`, a name that answers with a public address to Read and a private one to the proxy
  reaches the proxy's network over plain http: the proxy should have none worth reaching. A feed, or a page followed as one, can lie (titles, dates, authors) and flood a person's list. Reading a page tells its site that
  this server reads the article, and roughly when; "never" for the source stops it. Playing an episode tells its
  host which parts the server asks for, and when. Bringing in saved links tells each of their sites the same, and a zip made to
  have millions of entries, sent by the person or a token of theirs, can use up memory while its list is read. An agent with a token that follows
  instructions hidden in what it reads could ask Read to keep or preview an address that carries what it knows: the page
  shows in the memory, but the request has gone. Prompt injection is reduced, not
  removed: a convincing article can still bias a summary, a tag, the collection it is put in (or the name of a new one: at most
  two a day, 40 bytes, temporary, taken off with one button; `placeIn` in `internal/server/collect.go`, `TestPlaceIn`),
  the five of today, the articles of a front page (the model answers with numbers of those it was given, anything else is dropped;
  `chooseFrontByAI` in `internal/server/fronts.go`, `TestFrontPageAboutSomething`), where a kept article goes, or whether a rule on what articles are about takes it: the model answers only with the
  numbers of the articles of its batch, anything else takes none, and what is done to them is the rule the person wrote
  (`about` in `internal/server/rulewords.go`, `TestRulesOnWhatArticlesAreAbout`). Those
  are all things the person sees and can change; no AI action reaches accounts, tokens, settings or the network.
  An answer about words of a text (`internal/server/passages.go`) is shown as plain text. A translation goes back in the article's own
  HTML: the model gets its runs of words with numbers in the place of attributes, and only what the original has comes back with an
  address (`internal/content/segments.go`, `TestSegments`), so an article that steers it can change words and nothing else.
  The person's own instructions for summaries (`internal/server/summaryprompt.go`, `TestSummaryPrompt`) replace Read's
  wording only: the guard and the rule against links and images are added after them, and the app draws neither. An agent
  the person connected over MCP can change them, as it can the prompt for the five: Settings › AI shows what they say.
  The language of a summary is one of a closed list (`summaryLanguages`): what the caller wrote never reaches the prompt, and
  anything else is refused before the model is asked (`TestAI`). Making one again spends the same 20 requests a minute.

### The service a source's whole text comes from

- **Defended:** the service, or whoever answers in its place, running code in the app, reaching the private network through Read or
  getting the login of a source; an error of it replacing a text that was there; an agent pointing it at the server's own network.
- **Mechanism:** the address is asked with the rules of a source (`internal/outbound`: http or https, no private address unless the owner
  allows the local network, 4 MB, 20 seconds), follows no redirect to another site, and gets the address of the article alone: no login, no
  cookie, no `Referer`, not by way of the owner's proxy. Its answer is a page of anyone's: cleaned by `content.Article`. One with an error,
  that is not a page, or that says no more than the feed is not used. Closed on the demo. The log names the host and not the address.
- **Verified by:** `TestTheWholeTextFromAServiceOfMine`, `TestAServiceOnAPrivateNetworkIsRefused`, `TestTheDemoTakesNoService`
  (`internal/server/textservice_test.go`).
- **Not defended:** whoever runs the service learns which articles of that source Read has, and decides what their text says. A page that
  answers 200 with something else, longer than the feed's text, is taken for the article; the person can go back to the feed's. A key in
  the address is in the database and its backups, and the person's tokens read it, as they do the address of a feed. An agent with a token that may write can set an
  address: the tool says only one the person gave.

### Whoever makes a theme or a theme link

- **Defended:** a theme that loads something, runs something or writes any style but its colours; a link that adds a theme
  without the person; an address in a theme or a link that makes a request.
- **Mechanism:** a theme is data. The server (`internal/themes`) and the app (OpenTodo's kit) accept a closed list of keys,
  with colours, whole numbers and typeface names as values, at most 16 KB, and twenty themes. The app writes values it
  formatted itself as single properties through the CSSOM, so a value cannot open a rule, and the policy keeps
  `style-src 'self'`. A link's theme is in the address's fragment, which no browser sends; it is read on the device and
  shown before anything is kept.
- **Verified by:** `TestSharedExamples` (`internal/themes`), `web/src/theme/theme.test.ts`, `internal/server/appearance_test.go`.
- **Not defended:** a theme can be ugly or hard to read; the app says how many of its colours have low contrast.

### Whoever has, or looks for, the address of a shared page

`GET /shared/{secret}` gives the highlights and notes of one kept thing without a sign-in (`internal/server/sharedpage.go`).

- **Defended:** as for a shared collection below: reading what is not shared, or no longer; guessing an address; learning who the
  person is; search engines listing it. Also the text of the article, which is not on the page, and a title, quote or note that tries
  to run in the browser of who reads it.
- **Mechanism:** the same secret, the same limit of requests and the same 404 as a shared collection, in a table of its own: the
  secret of one opens nothing of the other. The page is written by `html/template` from the title, source, author, link, note and
  highlights alone. Its policy is `default-src 'none'` with its own style: no script, image, form or request. A link that is not
  http or https is left out.
- **Verified by:** `TestShareAPage`, `TestTheDemoSharesNoPage`
- **Not defended:** whoever has the address passes it on, and reads what the person adds until it is ended: the app says so beside the
  switch. The address of the article is on the page as it was kept, with whatever is in it. A token can share a page, as it can
  read it.

### A file in the folder of `otr export -into`

- **Defended:** a title or category that would write outside the folder, by the names the server gives (`markdownPath`) and by
  `os.Root` on the device, whatever the server says; losing what the person changed there, known by the sum of each file.
- **Verified by:** `TestExportInto`, `TestMarkdownPathsStayInTheirFolder`

### Whoever has, or looks for, the address of a shared collection

`GET /feed/{secret}` is the one route that gives articles without a sign-in (`internal/server/share.go`).

- **Defended:** reading a collection the person did not share, or shared no longer; guessing or finding an address;
  learning from a feed who the person is, what they read, noted or named, their newsletters, or the keys in the
  addresses of paid feeds and podcasts; search engines listing it.
- **Mechanism:** nothing is shared until the person turns it on for one collection. The secret is 128 random bits and
  128 of their HMAC-SHA256 with `share_key` in `<data>/secrets/server.json`, compared in constant time before the
  database is asked; the database holds only the random half, so a copy of it alone opens nothing. A wrong address
  and one that ended get the same 404; `Cache-Control: private, no-cache` keeps an ended one from being served from a cache;
  60 requests a minute from one network. The log and traces have the route, never the address. The feed is built from its
  own query (`SharedItems`), which reads the article's title, source, author, link, date and text, leaves out
  mail sources, and has no enclosure and no feed address. A collection has what is kept in it and in those inside it: a feed
  shared before that was so (`shared_labels.all_in` = 0) goes on with only the articles put there, so an update shares nothing new.
  Web pages, books and documents kept are never in it. `X-Robots-Tag: noindex`. `demoDenied()` throughout.
  A collection that is renamed keeps its address. Joined to another, its own address ends, so that whoever had it does not get the
  articles of the other; the app says it before one is put inside, or joined to, a shared one, whose readers then have it too.
- **Verified by:** `TestShareACollection`, `TestSharedFeedIsNotGuessed`, `TestTheDemoSharesNothing`, `TestJoinSharedCollections`
  (`internal/server/share_test.go`), `TestShareNeedsTheKey`, `TestShareFromBeforeStaysAsItWas` (`internal/store/share_test.go`).
- **Not defended:** the address is the only lock: whoever gets it, from the person, a reader's export or a proxy's log, reads
  the feed until it is renewed or ended, and keeps what they copied. A rule or the AI adds to a shared collection what it
  adds to any other, so a source can try to get an article in. A token can share a collection, as it can read
  everything. A link to an article is given as its feed gave it, with any key in it.

### Watcher hooks

- **Defended:** using a watcher to call the local network, or any address on the demo; someone who learns a hook's
  address passing for Read.
- **Mechanism:** `checkTells` (`internal/server/watchers.go`) and the same `outbound` rules when it is called; every call
  is signed as Standard Webhooks sign (HMAC-SHA256 of id, timestamp and body) with `hook_key` in
  `<data>/secrets/server.json`, shown and renewed only by a person signed in (`humansOnly`).
- **Verified by:** `TestWatchers` (the signature checks with the shown key; a token cannot read it),
  `TestWatcherHooksArePublic`.
- **Not defended:** a hook can call any public address with a small JSON body when a watcher finds something.

### Notifications on devices

- **Defended:** a push service, or whoever stands between, reading what a notification says; someone else sending
  notifications as this server; using a device's address to reach the local network; an agent or a stolen token sending
  notifications to a device of its own; a device still notified after it signed out.
- **Mechanism:** a message is encrypted for one browser (RFC 8291) and signed with `push_key` in
  `<data>/secrets/server.json` (VAPID), the only key that browser accepts (`internal/push`); its address must be https and
  passes the same `outbound` rules, when it is allowed and when it is used; allowing, removing and trying a device are
  `humansOnly()`; a device is a row tied to its session, which goes with it on sign-out, a password change or 90 days
  unused; the answers never carry a device's address or keys, nor does the log. `demoDenied()` throughout. The phone
  apps have no push service: they ask `/api/v1/widget/news` themselves, over the connection to the saved server alone,
  and get something only while a device of the same sign-in is allowed. What they show is text, and touching it opens an
  address of the saved server. The page can turn the app's notifications on only through the phone's own question.
- **Verified by:** `TestTheExampleOfTheRFC`, `TestWrite` (`internal/push/push_test.go`), `TestWatchersNotifyDevices`,
  `TestDevicesAreAllowedByThePerson`, `TestTheDemoNotifiesNoOne` (`internal/server/push_test.go`),
  `TestTheAppIsToldWhatWatchersFound`, `TestSourcesNotifyEachArticle` (`internal/server/notices_test.go`), `NewsTest.kt`, `ReadTests.testWhatTheServerSaysToNotify`.
- **Not defended:** the push service (Google, Apple, Mozilla, or whoever the browser names) learns which device is
  notified, when, how long the message is and this server's network address. A notification shows an article's title on
  a locked screen, as the phone is set to. A token can turn a watcher's or a source's notifications on or off, for the devices
  the person allowed. Whoever has a copy of the data folder can notify those devices.

### The names found in articles

- **Defended:** an article that puts markup, a link or an instruction in the page of a name; one text that holds up the
  server, or fills the database with names; a name that takes another's place.
- **Mechanism:** `internal/names` reads plain text with rules, no model and no regular expression that can run away: at most
  60,000 characters of an article and 24 names, each at most 60 characters. Names and the sentences that say them leave as plain JSON strings, which
  the app writes as text, never as HTML (`web/src/atlas`); in an article the app only puts a `<span>` around words that are there. To an agent, `atlas` says
  that they are data. Two names become one only when the person says so (`PATCH /api/v1/atlas/{id}`).
- **Verified by:** `TestOf`, `FuzzOf` (`internal/names/names_test.go`), `TestAtlas` (`internal/server/atlas_test.go`), `atlas.test.tsx`.
- **Not defended:** a source can write any name it likes, so that it shows in the atlas beside others; each source counts by the square root of
  its articles, so one alone cannot fill the first page, and the person can take a name out.

### The OpenTodo a person links

- **Defended:** using the link to reach the local network (unless `OTR_ALLOW_PRIVATE`); a token reading or changing
  the link (address, token); the token being shown again; the demo calling any OpenTodo.
- **Mechanism:** `internal/opentodo` sends every request through `outbound` (`Client.Send`, same address rules; a
  redirect is followed only on the same site, never to another host, a subdomain or from https to http, so the token
  stays there); linking, trying and unlinking are `humansOnly()`, and
  linking, trying, sending and syncing are `demoDenied()` (`internal/server/opentodo.go`); the answer about a link
  never carries the token. Read tells that OpenTodo its own address, once a day, for the list of the person's apps
  (`internal/server/yourapps.go`). The addresses it reads back become links only when they are http or https, without
  credentials, a query or a fragment, so never `javascript:`; the server never opens them, and the app opens them without
  a referrer.
- **Verified by:** `TestYourApps`, `TestCleanAppURL` (`internal/server/yourapps_test.go`), `TestOpenTodoBothWays`, `TestOpenTodoClosedOnTheDemo`, `TestTickedLinks`
  (`internal/server/opentodo_test.go`), `TestAKeyNeverFollowsARedirectElsewhere` (`internal/outbound/onsite_test.go`).
- **Not defended:** whoever can read `/data/secrets` can act in that OpenTodo with the token (the file is not
  encrypted). A person should give Read an `agent` or a `full` token of their own
  OpenTodo, never an `admin` one. A compromised OpenTodo can answer with titles and states that Read shows as text, and
  with the address of another site for one of the person's apps.

### The other services a person connects

Notion, a folder on a WebDAV server and an address of their own, which what the person keeps goes to by itself.

- **Defended:** a token, or an agent misled by an article, sending what is kept to an address of its choosing; a token or
  password being shown again, or going to another site; reaching the local network (unless `OTR_ALLOW_PRIVATE`); the demo
  sending anything; text of a source becoming markup in the person's notes; what the person wrote over there being lost.
- **Mechanism:** trying, connecting and disconnecting are `humansOnly()`, and every route but the list is `demoDenied()`
  (`internal/server/services.go`): a token chooses only how much goes to the place the person chose. The answers carry no token or
  password, and of an address of one's own only its site, for the rest is often its only secret. A saved password is used
  again only for the same address (`sameFolder`). Every request goes through `outbound.Send`: the address rules, and
  redirects only on the same site. The text sent is Read's sanitised HTML written as Markdown (`internal/content/markdown.go`; at most eight quotes and lists one inside the other, so nesting cannot make it many times as long, `TestMarkdownOfDeepNesting`),
  in which what would be markup is escaped and links are http or https. What a service answers is shown as text, and Notion's own
  address becomes a link only when it is https. A page or file that is not as Read left it is never written over, and
  nothing is deleted there. Messages to one's own address are signed as watcher hooks are.
- **Verified by:** `TestServicesConnectToNotion`, `TestServicesSendWhatIsKept`, `TestServicesWhenNotionFails`,
  `TestServicesGoOnAfterARefusal`, `TestServicesOnlyWhatIsMarked`, `TestServicesOnTheDemo` (`internal/server/services_test.go`),
  `TestNotion`, `TestFolder`, `TestHook` (`internal/services/services_test.go`), `TestMarkdown`
  (`internal/content/markdown_test.go`), `TestAKeyNeverFollowsARedirectElsewhere` (`internal/outbound/onsite_test.go`).
- **Not defended:** whoever can read `/data/secrets` can act there as the person: a Notion token of their own reaches all they
  reach, so an internal connection, which sees only the pages shared with it, is narrower. What went there is in that service's
  hands, and stays when it is forgotten in Read. A token can ask for everything kept to go, with its text, to the place the
  person chose. An address of one's own over http is readable on the way.

### The mailbox a person connects

- **Defended:** Read changing or deleting mail; the password being shown again, or read or changed by a token; a
  connection without TLS; using the mailbox setting to reach the local network (unless `OTR_ALLOW_PRIVATE`); the demo
  connecting to any mailbox; mail that is not a newsletter being kept.
- **Mechanism:** `internal/mail` speaks only `EXAMINE`, `UID SEARCH` and `UID FETCH BODY.PEEK`, refuses a server
  without TLS (port 993, or `STARTTLS`) and reads at most 10 MB a letter; the connection is dialled by `outbound`
  (`Client.Dial`, same address rules); the password lives in `<data>/secrets/mail.json`, never in the database or in an
  answer; connecting and disconnecting are `humansOnly()` and `demoDenied()`, choosing senders and checking are
  `demoDenied()` (`internal/server/mail.go`); in "senders" mode only letters with `List-Id` or `List-Unsubscribe` from
  senders the person chose are fetched; a letter's HTML goes through `content.Clean` like any article, and its images
  through the image proxy; mail sources (`mail:<address>`) are never fetched as feeds.
  A letter to the address made for newsletters makes a source of its sender: the address has 60 random bits, and making
  another ends it.
- **Verified by:** `TestReadsWithoutChanging`, `TestWrongPassword` (`internal/mail/mail_test.go`),
  `TestNewslettersFromTheMailbox`, `TestMailboxOfAWholeFolder`, `TestAnAddressForNewsletters`,
  `TestMailClosedToTokensAndTheDemo`
  (`internal/server/mail_test.go`), `TestMailboxPasswordIsASecret` (`internal/store/store_test.go`).
- **Not defended:** whoever learns the address for newsletters, such as a newsletter that sells it, can add sources
  until the person changes it. Whoever can read `/data/secrets` can read the whole mailbox with the password (the file is not
  encrypted): a person should give Read an app password, never their main one. Read sees the senders and subjects of
  the last 30 days of the folder it reads, to find newsletters. A newsletter's text is shown and may reach the AI like
  any article (as data, never as an instruction).

### Malicious or compromised AI provider

- **Defended:** reaching anything but the answer to the request it got; passing the key or the text on to another
  address with a redirect.
- **Mechanism:** the provider receives only the request's material (articles a person asked about, or new articles to
  tag when the owner turned that on); answers are parsed as data and checked (ids that exist, categories, at most what
  was asked); what a tried request for the five gets back passes the same checks and changes nothing (`TestToday`).
  `outbound.ForModel` and `ForSound` follow a redirect only on the same site.
  A provider that never answers holds a request for as long as the owner chose, an hour at most (`internal/server/aiwait.go`). An answer
  made apart from its connection (`internal/server/patient.go`) is given only to the same request, signed in the same kind of way: every
  request passes the route's policy again. At most 20 are under way or waiting to be taken, for 10 minutes, in memory only.
- **Verified by:** `TestAKeyNeverFollowsARedirectElsewhere`, `TestOnItsSite` (`internal/outbound/onsite_test.go`), `TestAISlow`,
  `TestPatient` and `TestPatientSurvivesAPanicAndIsBounded` (`internal/server/patient_test.go`).
- **Not defended:** the provider sees the text of those articles and the questions people ask. The owner chooses the
  provider; `ForModel` may reach the local network because the owner may run Ollama at home.

### A search for new sites

The search engine, the pages it names, and an agent with a token.

- **Defended:** a page or an engine that makes the server reach the local network; one that keeps it busy without end; script or
  instructions in what a site says of itself; the engine's key read by a token or an agent, or sent to another host; the owner's
  searches spent in a loop; a site followed without the person.
- **Mechanism:** only the engine's own address, which a signed-in person set (`.humansOnly()`), may be on the local network; every page
  and site it names is opened with the rules of any source (`internal/outbound`). At most 8 pages and 48 sites a search, in 40 seconds, and 6
  searches a minute. The key is in `<data>/secrets/web.json`, never in an answer or a log, and stays on the engine's host through redirects. Names
  and descriptions are plain text, cut short. The routes are closed on the demo.
- **Tested by:** `TestDiscover`, `TestDiscoverKey` (`internal/server/discover_test.go`), `TestRefusals` (`internal/discover/engine_test.go`).
- **Not defended:** the engine learns the words that are searched, and the sites that were found see a visit from the server. An agent that was
  steered by an article, and has a token, can put words of the owner's into a search; the engine reads them, as an AI provider
  would. What an engine proposes is as good as the web is: pages written to recommend a site are believed.

### The whole archive of a source

The site of a source, and whoever writes its feed, its `robots.txt` or its map, when the person asks for its older articles.

- **Defended:** a feed or a map that makes the server reach the local network; one whose pages never end, or that fills memory or the disk; a site
  weighed on; a source's name and password sent elsewhere; script in an old article; a flood of old articles taken for news.
- **Mechanism:** only for a source the person asked it for, off at first and on the demo. Every page goes through `internal/outbound`, as any
  source. One page at a time for the whole server, 5 seconds apart or the `Crawl-delay` of the site up to 5 minutes, `Retry-After` honoured, and
  seven failures in a row stop it (`internal/fetch/archive.go`). At most 3,000 pages of a feed, 60 maps of 16 MB, also once unpacked, with 50,000
  addresses each, 500 rules of 32 kB together in `robots.txt`, 20,000 articles, 4 MB a page, three tries each; it stops with less than 512 MB free on the disk. A map is only a list to
  choose from: an address is asked for when it is on the host most of the source's articles are on, has the shape of theirs, and `robots.txt`
  allows it (`internal/sitemap`). The name and password go to their own site only, as when it is fetched. An article is read as one saved by its
  address, through `internal/content`; it comes in as read and marked, and watchers, notices and the five leave it out.
- **Tested by:** `TestTheWholeArchive`, `TestAnArchiveIsPolite`, `TestAnArchiveByTheMapOfTheSite`, `TestAnArchiveStaysOffThePrivateNetwork`
  (`internal/fetch/archive_test.go`), `TestRead`, `TestRobots`, `TestBounds`, `TestLike` (`internal/sitemap/sitemap_test.go`), `TestWholeArchive`
  (`internal/server/archive_test.go`), `TestTheDemoNotifiesNoOne`.
- **Not defended:** a feed whose articles are all on somebody else's site has that site read, at the same slow pace. An agent with a token can
  ask for the archive of every source, which fills the disk up to the limits above. Old articles reach the owner's AI as any article does.

### A watcher that looks on the web

The search engine, the pages it names, written by anybody, and an agent with a token.

- **Defended:** the owner's searches spent without end; a page that makes the server reach the local network, keeps it busy or fills its
  disk; script in a page; a page that comes in without having the words, or again and again; the pages of a site the owner refused.
- **Mechanism:** one search a watcher every 8 hours, noted before it is made, at most 10 such watchers, and at most 60 searches a day however
  often they are changed or turned off and on (`internal/server/webwatch.go`). Pages are read as those saved by address are: `internal/outbound`, a size
  and a time, `internal/content`. Four at once, at most 10 articles a search, each with the watcher's words in it and a date of the
  last 14 days. Of the engine's answers only hashes of addresses are kept, for 60 days. Off on the demo.
- **Tested by:** `TestWatchingTheWeb`, `TestWatchingTheWebIsBounded` (`internal/server/webwatch_test.go`), `TestLatest`
  (`internal/discover/engine_test.go`).
- **Not defended:** the engine learns what the owner watches. Sites the owner never chose see a visit from the server, and their words are in
  the lists, and reach the owner's AI as any article does: as material, never as instructions. A page written to match common words comes in.

### Writing what is said in an episode

- **Defended:** sound leaving without being asked for; a hostile sound file filling the disk or the memory; the key going elsewhere; what is
  said steering an AI.
- **Mechanism:** a transcript is written only for one episode at a time, when the signed-in person or a token of theirs asks
  (`internal/server/writing.go`). Agents may start and stop one, not choose the service or its key (`.humansOnly()`); the demo has
  none of it (`.demoDenied()`). The sound is fetched like any address of a feed, into a temporary file of at most 1 GB that is removed at
  the end, and goes to the service in pieces. The key is sent only to the address it was given for. The answer is
  kept as text, never as markup, and reaches an AI as material, like any article.
- **Verified by:** `internal/server/writing_test.go`, `internal/sound/sound_test.go`.
- **Not defended:** the service hears the episode and may charge for it; a token of the person's can spend there, an episode at a time.
  What a model writes may be wrong.

### Having an article said by a service

- **Defended:** a text leaving without being asked for; an answer that is not sound reaching the browser; a file outside the folder of the sounds.
- **Mechanism:** the rules are those of writing an episode (`internal/server/speaking.go`): asked for one article at a time, the service and
  its key chosen only by the signed-in person, none of it on the demo. What the service answers is cut into its MP3 frames and only those
  are kept, up to 64 MB a piece, and served as `audio/mpeg` under a policy that runs nothing. Files are named by Read. The page
  may play what it holds in memory (`media-src blob:`), which only its own scripts can make. Signing out deletes the sounds from the device.
- **Verified by:** `internal/server/speaking_test.go`, `internal/sound/speak_test.go`.
- **Not defended:** the service reads the article and may charge for it, and what it says is up to it.

### Someone with the data directory

An operator, a backup, a stolen disk.

- **Defended:** a copy of the database alone (`read.db`, a dump, a table sent along with a bug report) holds no key:
  the AI's keys, OpenTodo tokens, those of the other services, the names and passwords of sources and the image key are in `<data>/secrets/` (0600 files in a 0700 folder), and
  sessions and tokens are stored only as hashes, so they cannot be replayed from a copy.
- **Mechanism:** `internal/secrets`, used by `internal/store`; at start the store moves what 0.1.0 kept in the
  database into the files, and removes the keys of people who no longer have an account.
- **Verified by:** `TestSecretsLeaveTheDatabase` (`internal/store/store_test.go`), `TestTryAndKeys` and `TestAI`
  (`internal/server/ai_test.go`), `TestFile` and `TestValuesAreNeverPrinted` (`internal/secrets/secrets_test.go`).
- **Not defended:** whoever has the whole data folder has everything in it, keys included: the files are not encrypted,
  as in OpenTodo. Copying `/data` whole (a volume backup) copies the keys too.

### Demo visitor

- **Defended:** making the demo fetch addresses of the visitor's choosing; telling a hook; using a real AI; signing in
  as anyone else; making tokens; seeing or changing what another visitor does; filling the disk with sandboxes.
- **Mechanism:** `demoDenied()` routes; only `DemoSources` can be followed (`internal/server/demo.go`); a pretend AI
  (`internal/ai/demo.go`); a visitor's cookie leads only to their own `Server`, on their own copy of the demo's database
  in `<data>/demo/`; at most 40 copies, a day each, removed at every start; the demo's own Read refuses signing in.
- **Verified by:** `TestDemo`, `TestDemoVisitorsAreApart`, `TestDemoIsBounded`, `TestDemoStartsClean`, `TestAIOnTheDemo`, `TestTokensOnTheDemo`.
- **Not defended:** 40 busy visitors keep others out (`demo_full`) until one goes idle for 20 minutes; the limit is 10
  sandboxes a minute per address, so a few addresses can do it.

## Supply chain

- Actions pinned by commit, a 7-day Dependabot cooldown, base images pinned by digest (`Dockerfile`).
- A dependency needs an AGPL-compatible licence and no network calls of its own, and the pull request names it.
- Releases are built in GitHub Actions only from a tag on main, after every check passed, with an SBOM and build
  provenance for the image and each binary (`.github/workflows/release.yml`). The image is not signed with cosign yet.
- CodeQL, gosec and govulncheck on every pull request, on main and weekly (`.github/workflows/security.yml`).
- `npm audit` of the packages that ship (high and critical) and a scan of the image (critical, with a fix) fail CI
  (`.github/workflows/ci.yml`).

### The language asked of the AI

- **Defended:** an interface language value cannot inject instructions into AI prompts.
- **Mechanism:** `lang` looks up the language in a fixed server-side allowlist; what reaches the prompt is a fixed name, never the value sent.
- **Test:** `TestEveryLanguageHasItsWords`.
- **Not defended:** a model may fail to answer in its requested language.

## Accepted risks and what is planned

| Risk | Why accepted now | Plan |
| --- | --- | --- |
| The secrets files are not encrypted | Whoever has `/data` has the articles too; a key for them would sit beside them | Encrypt them if a key can live elsewhere |
| No second factor or passkeys of Read's own, no audit log | One person's server; the owner's OpenID Connect provider brings its own | Follow OpenTodo |
| Tokens have no scopes and no expiry | One person's own scripts and agents | Read-only tokens |
| Rate limit per address only, untested | One account, argon2id | Per-account lockout and a test |
| A copy of the reading data stays on the device for offline, with the articles kept, put off or of sources read whole, and their images (`web/public/sw.js`, `web/src/offline/copy.ts`) | Reading without a network is the point; it is the person's own device | Deleted on signing out, on any 401 and with the switch in the settings; a shared computer should sign out |
| The iPhone app keeps a copy of the last page it showed, to open without a network (`mobile/ios/Read/Snapshot.swift`) | The iPhone app has no service worker (no app-bound domain), and reading on a train is the point | In the app's own caches with complete file protection; shown with its scripts off; removed on signing out and on changing server, also when it was still being made (`ReadTests.testWhatTheAppLastShowedIsKeptAndForgotten`, `testAnArchiveThatEndsAfterSigningOutIsNotKept`) |
| The phone apps keep a key for the widget (`WidgetServer.swift`, `WidgetServer.kt`) | A widget has no session, and a token opens nearly everything | It opens today's five and, on a phone the person allowed to notify, what to notify, as no other key opens its routes (`TestTheWidgetAsksForTheFiveWithItsOwnKey`); 256 random bits, kept on the server as a hash, tied to the phone's sign-in and gone with it. On the iPhone in the keychain that the app and its extensions share, on Android in the app's private storage, out of backups on both; sent only to the saved server, and no redirect is followed. Asking can make the server choose the five of the day, which with a request of the person's own uses their AI at most once a day |
| The iPhone app keeps the key of the certificate a server asks for (`mobile/ios/Read/ClientIdentity.swift`) | iOS lets no app use the certificates installed in Settings | In the app's keychain, on that device only and out of backups, readable once the phone was unlocked after starting; the `.p12` and its password are not kept; removed on changing server. On Android the key stays in Android's store and the app keeps its name. A stolen, unlocked phone can use it: revoke that certificate at the proxy |
| `X-Forwarded-For` believed from any private address | Coolify and Docker proxies are on a private network | A trusted-proxy list, as `OPENTODO_TRUSTED_PROXIES` |
