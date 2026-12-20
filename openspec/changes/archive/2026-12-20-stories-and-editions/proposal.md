# Stories and the edition

## Why

Stage 4 of the plan, which pixari started ("vai vai"): with about 200 sources the same news arrives many times, and a
reader with no end never lets a person finish. Stories put the same news from different sources together; the
edition is a paper that ends.

## What Changes

- **Stories.** When an article gets its vector, it joins the story of the closest article from another source of the
  last 48 hours that says the same thing (or starts one with it). An article in a story stays there. A story with
  fewer than two articles is forgotten.
- **The edition.** What arrived unread since the person last finished an edition (at most three days back; 24 hours
  the first time), one entry per story, the news most sources cover first, at most 15 entries; the rest is counted.
  Finishing it marks what it showed read, for the sources the person follows, and the next edition starts from there.
- API: `GET /api/v1/edition`, `POST /api/v1/edition/done`, `GET /api/v1/stories/{id}`. MCP: `get_edition`. CLI:
  `otr edition [-done]`.
- The Storybook is published on GitHub Pages, as OpenTodo's is.

## Capabilities

### New Capabilities

- `editions`: stories and the edition.

## Impact

Migration 8: `stories`, `story_items`, `users.edition_at`. No new dependency. The reader's screens for stories and the
edition come next, as proposals in the workbench.
