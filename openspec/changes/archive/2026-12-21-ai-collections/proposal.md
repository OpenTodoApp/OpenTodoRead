## Why

pixari: "usa la AI per assegnare collection. In casi rari crea una collection. Se la collection è stata creata da AI
segnala in modo sottile come temporanea e prevedi un tasto che tolga tutte le collection generate da ai di un articolo".
Collections were filled only by hand or by rules of words. The standing rule holds: everything also on the API, MCP and
the CLI.

## What Changes

- With the AI set up and "Put new articles in your collections" on (off at first: it costs tokens), new articles in no
  collection are read twenty at a time and put in the person's collections they clearly belong in.
- Rarely the AI makes a collection: two articles of a batch must ask for it, at most two a day, never one the person
  emptied. It is temporary, shown with a dashed outline, until the person keeps it, puts an article in it or names it in
  a rule; it is gone once empty.
- One button on an article takes off every collection the AI put it in, those it made and those it chose; the AI does
  not put them back on its own.
- API `POST` and `DELETE /api/v1/items/{id}/ai-labels`, `POST /api/v1/labels/{label}/keep`; MCP `collect_articles`,
  `keep_label`; CLI `otr collect`, `otr labels`.
- Migration 23: `item_labels.by_ai`, `ai_labels`, `collected`.
