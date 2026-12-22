# Ricerca per significato

Spesso ricordi che cosa diceva un articolo, non le parole che usava. Read confronta i significati: «auto elettriche» trova un articolo sui veicoli a batteria, anche se è in un’altra lingua. Lo fa nella tua [memoria](memory.md), nelle domande alla AI e per gli articoli simili.

La ricerca sopra una lista di articoli è più semplice: trova le parole che scrivi, nel titolo o nel testo.

## Quale modello

Un modello di embedding trasforma un testo in numeri che si possono confrontare. **Impostazioni › Ricerca ed embedding** dice quale usare:

- **Incorporato**: dentro Read, in 50 lingue. Niente esce dal tuo server e non c’è niente da installare. Comincia da questo.
- **Esterno**: un modello che fai girare o che paghi, come Ollama. Più preciso, e i tuoi articoli gli vengono inviati.
- **Solo parole**: nessun modello. Read confronta le parole, non il significato.

Quando cambi modello, Read rifà i numeri in sottofondo. La ricerca funziona intanto, e migliora.

## Da altre parti

`otr search`, l’API e un agente via MCP scelgono tra **Incorporato** e **Solo parole**. Un modello esterno si sceglie solo nell’app.
