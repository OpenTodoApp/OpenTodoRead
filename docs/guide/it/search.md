# Ricerca per significato

Spesso ricordi che cosa diceva un articolo, non le parole che usava. Read confronta i significati: «auto elettriche» trova un articolo sui veicoli a batteria, anche se è in un’altra lingua. Lo fa nella tua [memoria](memory.md), nelle domande alla AI e per gli articoli simili.

La ricerca sopra una lista di articoli è più semplice: trova le parole che scrivi, nel titolo o nel testo.

## Trovare proprio quello

In ogni ricerca, e in un [osservatore](watchers.md), puoi dire più che delle parole:

- `"vision pro"`: proprio queste parole, in quest’ordine.
- `apple -ricetta`: con «apple», senza «ricetta». Il trattino vale anche davanti alle virgolette.
- `titolo:apple`: solo nel titolo. `autore:doctorow` e `fonte:verge` guardano solo chi l’ha scritto e da dove viene.

Vanno insieme: `apple -ricetta -"comunicato stampa" fonte:verge`. L’ultima parola può essere solo l’inizio di una, così la lista ti segue mentre scrivi; tra virgolette chiuse è intera. Nella memoria il significato aiuta ancora con le parole semplici, e il resto deve essere come l’hai scritto.

## Quale modello

Un modello di embedding trasforma un testo in numeri che si possono confrontare. **Impostazioni › Ricerca ed embedding** dice quale usare:

- **Incorporato**: dentro Read, in 50 lingue. Niente esce dal tuo server e non c’è niente da installare. Comincia da questo.
- **Esterno**: un modello che fai girare o che paghi, come Ollama. Più preciso, e i tuoi articoli gli vengono inviati.
- **Solo parole**: nessun modello. Read confronta le parole, non il significato.

Quando cambi modello, Read rifà i numeri in sottofondo. La ricerca funziona intanto, e migliora.

## Da altre parti

`otr search`, l’API e un agente via MCP scelgono tra **Incorporato** e **Solo parole**. Un modello esterno si sceglie solo nell’app.
