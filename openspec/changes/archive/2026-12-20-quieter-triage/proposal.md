## Why

pixari on the first triage: "Mi sembra doppio. Molto carina la barra con le iconcine per scegliere. Brutti i mega
pulsanti che appaiono quando ci clicco, tra l'altro cambiano anche la grandezza del blocco. Puoi fare la sezione più
larga così c'entra più testo. Ma se clicco sul titolo è ok che si apre l'articolo sulla destra, magari con dimensioni
più modeste."

## What Changes

- A row keeps its height: no row that opens in place, no big buttons. A click or tap opens the article on the right.
- The decisions live in one small icon bar on the row (read, later, collection, skip): on hover or focus with a
  pointer, on the selected row with the keys, by swipes on a phone. Later and collection open a small menu; later
  shows the real time (tomorrow 08:00, Saturday 09:00).
- Each row says why it is here, to decide without opening: source, time, minutes, when it comes back, how many other
  sources cover the same story, and the rule that put it in a collection.
- The list is wider, the article pane narrower.
- API: items carry `covered` and `byRule`.
