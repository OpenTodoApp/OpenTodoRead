## Why

What a person keeps in Read stays in Read. Those who gather their notes in Notion, or in a folder of Markdown files on their own
Nextcloud, export it by hand again and again. `ways-out` left sending by itself out; the maintainer has now asked for it.

## What Changes

- **Settings › Other services.** A person connects one or more of three: **Notion**, a **folder** on a WebDAV server (Nextcloud,
  ownCloud, a NAS: also how Obsidian reads it), and **an address of their own** (n8n, Zapier, Make, a script). From then on what
  they keep, with its highlights and notes, arrives there by itself, and again when it changes.
- They choose whether everything kept goes or only what has a highlight or a note, whether the text goes too, and whether what
  they kept until now goes as well.
- Read never writes over what the person changed over there, and deletes nothing there.
- What was chosen and what went is on the API, MCP and `otr`; connecting is done in the app only.

Everyone connects their own account, with a token they make there. Read ships no key and no registered app of its own.

Out of scope: services that let in only an app registered by its maker (Google Docs, OneNote, Evernote), which an open source
server cannot carry; anything coming back from those services; articles that are not kept (OpenTodo has those). Advances the
"doors" (Porte) of PLAN.md.

## Impact

One migration (`services`, `service_things`). A new secrets file, `services.json`. Six routes, none public. New outbound targets, only
once a person connects them: `api.notion.com`, and the address they write. No new dependency.
