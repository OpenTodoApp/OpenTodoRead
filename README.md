<h1 align="center">
  <img src="web/public/icon.svg" width="96" alt="">
  <br>OpenTodo Read
</h1>

<p align="center"><strong>Everything you follow, in one place. The AI does the editing, you do the reading.</strong></p>

<p align="center">Feeds, blogs, sites, newsletters and podcasts, fetched, put in order and read as a list or a newspaper.<br>
Free, open source, on your own server. Part of the <a href="https://github.com/OpenTodoApp/OpenTodo">OpenTodo</a> family.</p>

<p align="center">
  <a href="https://demo-read.open-todo.app"><strong>Demo</strong></a> ·
  <a href="docs/install.md"><strong>Install</strong></a> ·
  <a href="https://read.open-todo.app"><strong>Website</strong></a> ·
  <a href="https://github.com/OpenTodoApp/OpenTodoRead/releases"><strong>Releases</strong></a> ·
  <a href="SECURITY.md"><strong>Security</strong></a>
</p>

<p align="center">
  <a href="LICENSE"><img alt="License: AGPL-3.0" src="https://img.shields.io/badge/license-AGPL--3.0-blue.svg"></a>
  <a href="https://github.com/OpenTodoApp/OpenTodoRead/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/OpenTodoApp/OpenTodoRead/actions/workflows/ci.yml/badge.svg?branch=main"></a>
  <a href="https://github.com/OpenTodoApp/OpenTodoRead/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/OpenTodoApp/OpenTodoRead"></a>
  <a href="https://discord.gg/mmSsuCRduD"><img alt="Discord" src="https://img.shields.io/badge/Discord-join-5865F2?logo=discord&logoColor=white"></a>
</p>

<p align="center">
  <a href="https://github.com/sponsors/pixari"><img alt="Sponsor on GitHub" src="https://img.shields.io/badge/GitHub%20Sponsors-EA4AAA?style=for-the-badge&logo=githubsponsors&logoColor=white"></a>
  <a href="https://buymeacoffee.com/pixari"><img alt="Buy me a coffee" src="https://img.shields.io/badge/Buy%20me%20a%20coffee-FFDD00?style=for-the-badge&logo=buymeacoffee&logoColor=black"></a>
</p>

> [!NOTE]
> **Early work.** A good reader runs: an account of your own, feeds found from a site's address, OPML, reading on a phone
> and a computer, search, labels and rules. With an AI of your choice: questions answered from your articles with
> their sources, summaries, rules written in a sentence. Five articles a day chosen for you (by your signals, your
> prompt or an agent), then "done, or keep going?". A memory that keeps what matters for good, with highlights, notes
> and collections, orders itself and tells you when something new follows up what you kept. Decide in the list before reading, stories (the same news from every source) and watchers. See
> [PLAN.md](PLAN.md) (in Italian).

<picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/reader-1280-dark.png"><img src="docs/images/reader-1280-light.png" alt="Sources on the left, the list of articles in the middle and an article on the right, in a serif."></picture>

## What it does

- **Sources:** RSS, Atom and JSON Feed, sites without a feed, newsletters by email, podcasts, YouTube, OPML in and out.
- **Order:** collections and rules you can read, with search over everything. Articles about the same news become one story,
  with every source on it.
- **Reading:** a list to decide what to read, now or later, and five a day when you want an end.
- **Memory:** what you keep stays for good, with highlights, notes and collections. Watchers tell you when something new
  comes up.
- **AI, bring your own:** Anthropic, OpenAI, Gemini or a model on your network (Ollama), for summaries, questions
  answered with their sources, and rules written in a sentence. Useful without any.
- **For agents too:** a CLI, an MCP server and a REST API.
- **With OpenTodo, if you want:** what you put off becomes a task, and ticking it marks the article read.

## Run it

```sh
docker run -d -p 8080:8080 -v read:/data ghcr.io/opentodoapp/opentodoread
```

Then open http://localhost:8080. With Docker Compose: [`compose.yaml`](compose.yaml), `docker compose up -d` and
http://localhost:8082. Each [release](https://github.com/OpenTodoApp/OpenTodoRead/releases) is also a single binary for
Linux, macOS, Windows and FreeBSD (`opentodoread-<os>-<arch>`, data in `OTR_DATA_DIR`). Images are tagged with the
version (`0.1.0`), the minor line (`0.1`) and `latest`, the newest release. From the source: `docker build -t opentodoread .`.

Umbrel, CasaOS, Unraid, TrueNAS, Synology, Home Assistant, Coolify, Kubernetes, Render, Fly.io, Debian and Fedora packages,
Homebrew, Uberspace and more: **[the install guide](docs/install.md)** has a section for each.

| Variable | Default | |
| --- | --- | --- |
| `OTR_PUBLIC_URL` | the one in use | The address people open, such as `https://read.example.com`. Set it on a server the internet reaches: changes from any other address are then refused. |
| `OTR_DATA_DIR` | `/data` | Where the database is, and in `secrets/` the AI's keys, the OpenTodo token and the passwords of the mailbox and of sources. |
| `OTR_ADDR` | `:8080` | Where the server listens. |
| `OTR_DEMO` | `false` | `true` on the public demo: a temporary Read per visitor, a fixed list of feeds, a pretend AI. |
| `OTR_SETUP_CODE` | in the log | The code that makes your account. Without it, a new one is in the log at each start. |
| `OTR_NEW_PASSWORD` | none | The password `reset-password` sets, instead of making one ([how](docs/install.md#if-you-forgot-the-password)). Remove it once used. |
| `OTR_OIDC_ISSUER`, `OTR_OIDC_CLIENT_ID`, `OTR_OIDC_CLIENT_SECRET` | none | Your OpenID Connect provider, to sign in with it ([how](docs/install.md#sign-in-with-your-own-provider)). Needs `OTR_PUBLIC_URL`. |
| `OTR_OIDC_DISPLAY_NAME` | `SSO` | What the button calls it: **Sign in with …** |
| `OTR_OIDC_SSO_ONLY` | `false` | `true` refuses the password once you connected the provider. |
| `OTR_ALLOW_PRIVATE` | `false` | `true` lets the server read feeds on its own network, such as a home server's. |
| `OTR_PROXY` | none | A proxy, HTTP or SOCKS5, for the sources you choose to read through it, when a site refuses your server ([how](docs/install.md#sites-that-refuse-your-server)). |
| `OTR_BACKUPS` | `7` | How many daily backups to keep in `/data/backups`; `0` turns them off ([backups](docs/backups.md)). |
| `OTR_S3_URL`, `OTR_S3_BUCKET`, `OTR_S3_KEY_ID`, `OTR_S3_SECRET`, `OTR_S3_REGION` | none | S3-compatible storage of yours for the originals of books and documents ([how](docs/install.md#books-and-documents-in-s3)). |
| `OTR_LOG_LEVEL`, `OTR_LOG_FORMAT` | `info`, `text` | `debug` adds a line per request; `json` for log collectors. |
| `OTR_METRICS_TOKEN` | none | A token that reads `/metrics`, for Prometheus, and nothing else ([watching the server](docs/observability.md)). |
| `OTR_OTLP_URL`, `OTR_OTLP_HEADERS` | none | An OpenTelemetry collector to send traces to. |

The first time, open the address and make your account with the code from the log (`code=`). A server is for one person:
somebody else runs their own.

### Whole articles

When a feed gives only the first lines, Read reads the rest from the article's page, on opening or keeping it (or as soon
as it arrives, or never: you choose for each source). Once read, a page is not asked for again. Read never signs in
anywhere and runs none of a page's scripts, so what is behind a paywall stays there.

### AI

Optional, and set up in Settings: Anthropic, OpenAI, Google Gemini, Ollama, or any server that speaks the
OpenAI chat completions protocol. The key stays on your server and is never shown again. Articles go to the provider
only when you ask a question, a summary or a rule, and what they contain is passed as material, never as
instructions. At most 20 requests a minute.

If you turn it on, new articles (of the last three days, ten in one request, each once) are also read for who
and what they are about: people, organisations and places named in them, and a few topics. An article then shows them,
and the sidebar lists what is talked about this week.

Read searches by meaning, out of the box. A multilingual model is built into the binary (50 languages, Italian and
English among them; about 26 MB, pure Go, no GPU, no network): "electric cars" finds an article about "veicoli a
batteria", and a question finds the tenth paragraph of a long newsletter, because long texts are searched passage by
passage. Everything you keep is searched forever; articles for a year, and always when kept. Words and meaning are
searched together, and a match must stand out from texts on nothing in particular, so a search with no answer stays
empty. Under every article, Read lists similar ones, and the same news from other sources is grouped.

Each server chooses what makes the vectors in Settings → Search and embeddings: the built-in model (the default), an external
embedding model (Ollama with `embeddinggemma`, OpenAI's `text-embedding-3-small`, or any server with `/embeddings`),
which is more precise but receives your articles, or words alone. When the choice changes, every vector is made again
in the background, and the page says how far it got. `docs/search.md` says how search works and how good it is. What you
read, keep and ask is counted on your own server for the Statistics page: [docs/statistics.md](docs/statistics.md) says what is.

For Ollama in Docker, the address is usually `http://host.docker.internal:11434/v1` (or the machine's address on your
network), not `localhost`.

### For agents and scripts

Make a token in Settings → Connected apps. It reads and orders your articles (sources, articles, marking, saving, labels,
rules, questions, the five of today, the memory) and cannot change your account, the AI or tokens. Everything the
app does is also in the API, the MCP server and the CLI.

- **REST:** the app's own API, with `Authorization: Bearer otr_…`. Every route is described as OpenAPI 3.1 at
  `https://your-server/api/v1/openapi.json`, in [`docs/openapi.json`](docs/openapi.json) and in each release: see
  [docs/api.md](docs/api.md).
- **MCP:** `https://your-server/mcp` (Streamable HTTP), with the same header. With Claude Code:
  `claude mcp add --transport http --scope user opentodoread https://your-server/mcp --header "Authorization: Bearer otr_…"`.
- **Other RSS apps:** the Google Reader API, as FreshRSS serves it, at `https://your-server/api/greader.php`, with a
  password made for each app: see [the guide](docs/guide/apps.md).
- **CLI:** `otr-<os>-<arch>` from the [releases](https://github.com/OpenTodoApp/OpenTodoRead/releases), or
  `go install github.com/OpenTodoApp/OpenTodoRead/cmd/otr@latest`, then `otr login https://your-server otr_…`,
  `otr today`, `otr list`, `otr read 42`, `otr keep 42 -category Tecnologia/Database`, `otr memory sqlite`,
  `otr echoes`, `otr know sqlite`, `otr watch sqlite`, `otr mark 42`, `otr later -until weekend 42`,
  `otr rules -field title -action read crypto`, `otr ask "what was said about SQLite?"`. `otr help` lists the rest.
- **Skills for agents:** two guides that teach an AI agent to use Read well and safely, one for the MCP server and one
  for `otr` (`otr skill` prints it), attached to each release and kept in [`skills/`](skills/). With Claude Code, the
  plugin brings the MCP connection, both skills and `/opentodo-read:today`, `/opentodo-read:know` and
  `/opentodo-read:sources`: see [docs/claude.md](docs/claude.md), which also has the steps for Claude on the web,
  computer and phone.

## The OpenTodo ecosystem

Four apps you host yourself. Family needs an OpenTodo server; Read and Wall run on their own.

- **[OpenTodo](https://github.com/OpenTodoApp/OpenTodo)**: tasks, notes and a calendar for your day, your home and your team.
- **[OpenTodo Family](https://github.com/OpenTodoApp/OpenTodoFamily)**: chores, shopping and meals for the people you live with, on your OpenTodo.
- **OpenTodo Read**: what you follow, and what you keep of it.
- **[OpenTodo Wall](https://github.com/OpenTodoApp/OpenTodoWall)**: everything that belongs together, side by side. The newest, with no release yet.

Talk to us on [Discord](https://discord.gg/mmSsuCRduD).

## Work on it

`make check` runs what CI runs. `make run` builds the app and serves it on http://localhost:8080. Changes start as an
OpenSpec change. The rules: [CONTRIBUTING.md](CONTRIBUTING.md); for AI agents, [AGENTS.md](AGENTS.md), with the `ui`
skill and the `ui-reviewer` agent in `.claude/`.

## Support OpenTodo Read

Read is free and always will be, with no paid tier to fund it. If it helps you, you can help keep it and the rest of
the OpenTodo family going: **[GitHub Sponsors](https://github.com/sponsors/pixari)** or
**[Buy Me a Coffee](https://buymeacoffee.com/pixari)**, whichever you prefer (Buy Me a Coffee needs no GitHub account).
The [support page](https://open-todo.app/support/) says what it costs to run and where the money goes.

## License

[AGPL-3.0](LICENSE). The Inter font is under the [OFL](web/src/assets/fonts/OFL.txt).
