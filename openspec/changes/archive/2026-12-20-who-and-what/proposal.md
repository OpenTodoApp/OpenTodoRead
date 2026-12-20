# Who and what articles are about

## Why

PLAN.md stage 3 ends with tags and entities: knowing that forty articles this week are about the same person or
company is what turns a list into a picture of what is being talked about, and it is the base for stories later.

## What Changes

- The owner turns on, in Settings, reading new articles for who and what they are about. The server then sends the
  articles of the last three days that someone follows to the configured model, ten at a time, at most 200 every 15
  minutes, each once.
- The model names people, organisations and places, at most five each, and up to three topics. A name that is not
  written in the article is dropped, so a model cannot make one up.
- An article shows what it is about; choosing one lists the articles about it. The menu lists what most articles of
  the last week are about ("Talked about").
- Agents: `list_entities` and `about` in `list_articles`; `read_article` says what an article is about.

## Capabilities

### New Capabilities

- `entities`: who and what articles are about.

## Impact

Migration 6: `entities`, `item_entities`, `tagged`. `tag` in the AI setting. Routes `GET /api/v1/entities`,
`GET /api/v1/entities/{id}`, `entity` on `GET /api/v1/items`. No new dependency.
