# Osservatori

Un osservatore è una ricerca che continua a cercare. Dagli delle parole, come un prodotto, una legge o una persona, e trova ogni nuovo articolo delle tue fonti che le contiene. La barra laterale conta quelli che non hai ancora visto.

## Crearne uno

Cerca qualcosa e scegli **Osserva**, l’occhio accanto al campo, o scegli **Nuovo osservatore** nella barra laterale. Si scrive come una [ricerca](search.md): nell’articolo devono esserci tutte le parole, le `"parole esatte"` vanno tra virgolette, `-parola` esclude e `fonte:` cerca in una fonte sola. Per esempio, `apple -ricetta fonte:verge`. Aprire l’osservatore mostra che cosa ha trovato e fa ripartire il conto.

## Farti avvisare altrove

Un osservatore può avere un **Indirizzo da avvisare**: un indirizzo https, come un bot in una chat, ntfy o un tuo script, che riceve titoli e link dei nuovi articoli, al massimo ogni 5 minuti. Ogni chiamata è firmata con la chiave mostrata lì, così chi la riceve può verificare che viene dal tuo server.

## Osservatore o regola?

Un osservatore ti mostra gli articoli e basta. Una [regola](rules.md) ci fa qualcosa: li segna letti, li conserva o li mette in una raccolta.

## Da altre parti

`otr watch`, l’API e un agente via MCP aggiungono osservatori e leggono che cosa hanno trovato. Un agente non può impostare l’indirizzo.
