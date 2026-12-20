# OpenTodo Read: piano

20 dicembre 2026. Il brainstorming completo è nel documento di progetto; qui le decisioni.

**Tutto quello che segui, in un posto solo. L'AI fa la redazione, tu leggi.**

## 1. Cosa abbiamo deciso

| Tema | Decisione |
| --- | --- |
| Prodotto | App della famiglia OpenTodo, a sé stante. All'inizio non collegata a OpenTodo |
| Persone | Come OpenTodo: da soli o con persone invitate. Fonti condivisibili, stato di lettura personale |
| Scala | Circa 200 fonti all'inizio |
| Modello | Una redazione, non un lettore: fonti, storie, redattori AI, edizioni che finiscono, osservatori |
| AI | BYOK: Anthropic, OpenAI, Gemini, endpoint compatibile. Ollama vale come provider. Utile anche senza modello |
| Porte | App, CLI, MCP, API REST, webhook |
| Stack | Go, SQLite (modernc), React, TypeScript, Vite, Tailwind, Dexie; un container |
| Demo | demo-read.open-todo.app, pubblicata con Coolify |
| Licenza | AGPL-3.0 |
| Lingue | Codice, commit e documentazione in inglese. App in inglese e italiano |

## 2. Principi

1. **Le fonti sono tue.** OPML dentro e fuori, export completo.
2. **Finisce.** Edizioni con una fine, nessun contatore rosso, nessun algoritmo di engagement.
3. **L'AI agisce, tu puoi sempre tornare indietro.** Ogni modifica ha un motivo e un Annulla.
4. **Il contenuto è dato, mai istruzione.**
5. **Privacy come OpenTodo.** Nessuna telemetria, immagini via proxy, rete solo verso fonti e provider scelti.
6. **Utile senza AI.**

## 3. Idee che lo rendono unico

- **Il registro delle previsioni:** previsioni delle fonti, collegate poi a conferme e smentite; lo storico di ogni fonte.
- **Il punto cieco:** quando le fonti su un tema vengono tutte dallo stesso luogo o dalla stessa posizione.
- **Le regole si scrivono da sole:** l'AI osserva cosa fai e propone regole leggibili.
- Forse più avanti: **solo il nuovo**, le parti già lette ripiegate.

## 4. Tappe

| | Tappa | È fatta quando |
| --- | --- | --- |
| 0 | Ossatura: repo, OpenSpec, CI, container, demo vuota | `make check` verde, demo-read.open-todo.app risponde |
| 1 | Un ottimo lettore: feed, OPML, fetch, elenco e lettura, letto e salvato, offline, account | sostituisce il lettore attuale per una settimana |
| 2 | Ordine: etichette, regole, ricerca FTS, regole proposte da ciò che salti (senza AI). Viste salvate: dopo | 200 fonti in ordine |
| 3 | AI: BYOK (Anthropic, OpenAI, Gemini, Ollama, compatibili), domande con citazioni, riassunti, regole a parole. Token, MCP, CLI `otr`. Persone, organizzazioni, luoghi e temi degli articoli. Articoli simili con embedding, senza chiave o con un modello (anche Ollama) | "cosa si è detto di X?" con citazioni |
| 4 | Redazione: storie e edizione (server, API, MCP, CLI: fatte), redattori, giornale, osservatori, punto cieco | la mattina si apre l'edizione |
| 5 | Oltre il testo: podcast, newsletter via email, siti senza feed, video, registro delle previsioni | |
| 6 | App native, "Da leggere" in OpenTodo in due direzioni | |

## 5. Ancora aperto

- Quanta AI per elemento (due livelli proposti: piccolo per tutto, forte su richiesta).
- Nome del comando: `otr` o `ot read`.
- Paywall: proposto di non aggirarli mai.
