# Ricerca per significato

Spesso ricordi che cosa diceva un articolo, non le parole che usava. Read confronta i significati: «auto elettriche» trova un articolo sui veicoli a batteria, anche se è in un’altra lingua. Lo fa nella tua [memoria](memory.md), nelle domande alla AI e per gli articoli simili.

La ricerca degli articoli è più semplice: trova le parole che scrivi, nel titolo o nel testo. Ce n’è una sola, nella [libreria](library.md).

## Trovare proprio quello

In ogni ricerca, e in un [osservatore](watchers.md), puoi dire più che delle parole:

- `"vision pro"`: proprio queste parole, in quest’ordine.
- `apple -ricetta`: con «apple», senza «ricetta». Il trattino vale anche davanti alle virgolette.
- `titolo:apple`: solo nel titolo. `autore:doctorow` e `fonte:verge` guardano solo chi l’ha scritto e da dove viene.

Vanno insieme: `apple -ricetta -"comunicato stampa" fonte:verge`. L’ultima parola può essere solo l’inizio di una, così la lista ti segue mentre scrivi; tra virgolette chiuse è intera. Nella memoria il significato aiuta ancora con le parole semplici, e il resto deve essere come l’hai scritto.

## Filtri

I cursori nel campo di ricerca aprono i filtri. Premerne uno lo scrive nel campo, e puoi scriverli anche tu, con delle parole o da soli:

- `tipo:podcast`, `tipo:newsletter`, `tipo:libro`, `tipo:pdf`, `tipo:video` o `tipo:articolo`. Libri, PDF e video sono anche tra gli articoli.
- `minuti:<15`, `minuti:>20` o `minuti:5-15`: quanto ci vuole a leggere o ad ascoltare. Quello che non ha una durata nota non si trova.
- `stato:nuovo` per quello che è da leggere, `stato:letto`, `stato:dopo`, `stato:tenuto`, `stato:maiaperto` per quello che non hai mai aperto, o `stato:iniziato` per quello che hai lasciato a metà.
- `raccolta:tesi`, o `raccolta:"da citare"` quando il nome ha degli spazi: quello che è in quella raccolta. Scrivi il nome intero.
- `sito:arxiv.org`: quello che ha l’indirizzo su quel sito, da qualunque fonte arrivi.
- `dal:7g` per gli ultimi 7 giorni, o una data: `dal:2026-06`, `prima:2026-12-01`.

Un trattino ne rovescia uno: `-tipo:newsletter`. Le virgole chiedono uno qualsiasi tra alcuni: `tipo:libro,pdf`. Per una lettura breve prova `stato:nuovo minuti:<5`. **Salva vista** tiene una lista così in [Esplora](explore.md), e la puoi fissare.

Nella memoria valgono `sito:`, `minuti:`, `prima:` e `dal:`, e i giorni si contano da quando l’hai tenuto.

## Quale modello

Un modello di embedding trasforma un testo in numeri che si possono confrontare. **Impostazioni › Ricerca ed embedding** dice quale usare:

- **Incorporato**: dentro Read, in 50 lingue. Niente esce dal tuo server e non c’è niente da installare. Comincia da questo.
- **Esterno**: un modello che fai girare o che paghi, come Ollama. Più preciso, e i tuoi articoli gli vengono inviati.
- **Solo parole**: nessun modello. Read confronta le parole, non il significato.

Quando cambi modello, Read rifà i numeri in sottofondo. La ricerca funziona intanto, e migliora.

Il motore che trova [nuovi siti sul web](explore.md) è nella stessa pagina, ed è un’altra cosa: non vede mai i tuoi articoli.

## Da altre parti

`otr search`, l’API e un agente via MCP scelgono tra **Incorporato** e **Solo parole**. Un modello esterno si sceglie solo nell’app.
