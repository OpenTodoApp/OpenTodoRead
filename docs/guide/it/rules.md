# Regole

Una regola fa per te la parte noiosa: quando un articolo ha una certa parola, fai questo. Per esempio, segna letto tutto ciò che ha «sponsorizzato» nel titolo, o metti tutto quello che parla di «SQLite» nella raccolta Database.

## Crearne una

1. Scrivi una o più parole. Ne basta una; maiuscole e accenti non contano.
2. Se vuoi, scrivi sotto **Ma nessuna di queste** le parole che la fermano: «apple», ma non «ricetta».
3. Di’ dove guardare: nel titolo, nel testo, nell’autore o ovunque, di una fonte o di tutte.
4. Di’ che cosa fare: segnarlo letto, conservarlo nella [memoria](memory.md) o metterlo in una [raccolta](collections.md).

Prima di salvare, la pagina mostra gli articoli degli ultimi 30 giorni che la regola avrebbe preso, così vedi subito se una parola prende troppo. Una regola salvata agisce sui nuovi articoli quando arrivano, e su quelli ancora da leggere.

## Parole e parole esatte

Una parola si trova anche dentro quelle più lunghe: «sponsor» prende anche «sponsorizzato». Tra virgolette vale solo scritta così:

- `"AI"` prende «AI» e non «mai».
- `"open source"` prende le due parole insieme, in quest’ordine.
- `"C++"` prende «C++» e non «vitamina C».

Vale allo stesso modo nei due campi. Un trattino davanti a una parola, come in una [ricerca](search.md), la mette tra quelle da escludere.

## Regole suggerite

Quando salti molti articoli di una fonte con la stessa parola nel titolo e non ne apri nessuno, Read suggerisce una regola. Conta, senza AI. Se dici di no, non lo chiede più.

## Da altre parti

`otr rules`, l’API e un agente via MCP fanno lo stesso.
