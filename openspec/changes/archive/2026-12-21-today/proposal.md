## Why

pixari: "Non mi piace che apro un contenitore pieno di roba, mi sento overwhelmed, non so cosa leggere". He wants about
five well-chosen articles a day, the rest recoverable, chosen by "un mix di regole mie e di AI (quindi prompt). E il
triage avviene o automaticamente se il sistema ha la chiave o tramite mcp se gli dico di farlo". Five at a time is
built; now the five are chosen. And: "tutto disponibile su api, mcp, cli".

## What Changes

- Every day the reader chooses five unread articles for the person, each with why. Without a prompt or an AI, by the
  signals: how many other sources cover the news, a rule that collected it, how often the person opens the source,
  how new it is; at most two from one source when there are others.
- With a prompt (Settings › Your five) and the AI set up, the AI chooses among the forty best by the signals; the
  articles are data, never instructions. If the AI fails, the signals choose and the answer says why.
- An agent can read the candidates and the prompt, and set the choice (MCP, API, CLI).
- The choice stands for the day (16 hours); "Choose again" chooses now.
- The plain list to read shows the five first, with why and what chose them; "Five more" continues as before.
- Migration 13: `users.pick_prompt`, `picks`.
- CLI: `otr today`, and the memory: `otr keep`, `otr memory`, `otr kept`, `otr categories`, `otr place`.
