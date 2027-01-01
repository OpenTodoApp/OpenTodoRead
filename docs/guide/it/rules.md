# Regole

Una regola fa per te la parte noiosa: quando arriva un articolo così, fai questo. Per esempio, segna come letto tutto ciò che ha «sponsorizzato» nel titolo, o [rimanda](deciding.md) i podcast lunghi al weekend.

## A parole tue

Con un’[AI](ai.md) configurata, scrivi la regola come la diresti, in cima a **Impostazioni › Regole**: «rimanda al weekend le interviste lunghe a scienziati». Read la trasforma nei blocchi qui sotto, la prova sui tuoi articoli e aspetta: non si salva niente finché non scegli **Crea la regola**. Se qualcosa non può entrare nella regola, te lo dice.

Una regola così può avere un blocco in più, **Argomento**: di che cosa parla l’articolo, a parole tue, come «gossip sulle celebrità, non il cinema». Nessun elenco di parole lo troverebbe, quindi la tua AI legge il titolo e l’inizio di ogni articolo che rispetta gli altri blocchi, e decide.

- Costa un poco per ogni articolo. Aggiungi una fonte, una cartella o un tipo per fargliene leggere meno. **Impostazioni › Statistiche** mostra quanto ha usato.
- Agisce entro alcuni minuti da quando arriva un articolo. Quando salvi la regola legge anche i tuoi non letti degli ultimi 30 giorni, al massimo i 200 più recenti.
- Può sbagliare. Quando non è sicura lascia stare l’articolo, e quello che fa una regola si può annullare sull’articolo.
- Se l’AI è spenta o non risponde, gli articoli aspettano e non succede loro niente.

Senza AI hai tutto il resto di questa pagina, e niente di quello che resta ne ha bisogno.

## Crearne una

Scegli **Nuova regola** in **Impostazioni › Regole**, o una delle quattro da cui partire. Una regola si legge dall’alto in basso:

1. **Quando arriva un articolo con…** Ogni blocco è una condizione, e devono valere tutte. Dentro un blocco ne basta una: una delle parole, una delle fonti.
2. **Allora** scegli che cosa fare, una cosa o più: metterlo in una [raccolta](collections.md), conservarlo nella [memoria](memory.md), rimandarlo a più tardi, aggiungerlo in fondo alla [coda](listen.md) o segnarlo come letto. Quello che segni letto non si può anche rimandare.

- **Titolo, Testo, Autore, Ovunque**: le parole. Ovunque è i tre insieme.
- **Fonte, Cartella**: da dove arriva.
- **Tipo**: articolo, podcast o newsletter.
- **Durata**: i minuti di lettura o di ascolto.
- **A pagamento**: ciò che il sito dice riservato a chi paga. Più sotto i dettagli.

Accanto a ogni nome puoi rovesciarlo: **non contiene**, **non è**. Almeno un blocco deve dire che cosa prendere.

La durata è quella del testo che dà il feed, o dell’episodio. Quando non si sa, come con un feed che dà solo le prime righe, la regola lascia stare l’articolo.

Mentre la costruisci, la pagina mostra gli articoli degli ultimi 30 giorni che avrebbe preso, con le parole che li hanno scelti. Una regola salvata agisce sui nuovi articoli quando arrivano, e su quelli ancora da leggere.

## Gli articoli a pagamento

Molti giornali mescolano articoli gratuiti e articoli solo per abbonati. Se non sei abbonato, una regola può segnarli come letti: scegli **A pagamento**, aggiungi la fonte o la sua cartella, e poi **Segna come letto**. Girata su **no**, prende gli altri.

I giornali dicono su ogni pagina, per i motori di ricerca, se l’articolo è gratuito. Read guarda la pagina di ogni articolo che rispetta gli altri blocchi, e prende per buono quello che dice il sito. Un articolo che sa essere a pagamento ha un piccolo lucchetto negli elenchi.

- Guarda prima di salvare. La pagina dice quante pagine sono ancora da guardare, e **Prova sui 10 più recenti** guarda quelle. Alcuni siti dicono che è tutto per abbonati, anche quello che ti lasciano leggere: con quelli la regola segnerebbe tutto.
- Agisce entro alcuni minuti da quando arriva un articolo.
- Un sito che non dice niente, come quasi tutti i blog, per Read non è a pagamento. Di uno che non si apre a un server, come alcuni grandi giornali, non si sa: la regola lascia stare i suoi articoli, che tu abbia scelto sì o no.
- Read chiede una pagina per ogni articolo: indica le fonti o la cartella dove ti serve.
- Riconosce soltanto che un articolo è a pagamento. Per leggere per intero quello che paghi, vedi [Gli articoli che paghi](sources.md).

## Cambiarla e sospenderla

Scegli una regola per cambiarla o rimuoverla. Il suo interruttore la sospende: non si perde niente, e quando la riaccendi agisce su quello che arriva da lì in poi. Ciò che una regola ha già fatto resta.

## Parole e parole esatte

Una parola si trova anche dentro quelle più lunghe: «sponsor» prende anche «sponsorizzato». Tra virgolette vale solo scritta così:

- `"AI"` prende «AI» e non «mai».
- `"open source"` prende le due parole insieme, in quest’ordine.
- `"C++"` prende «C++» e non «vitamina C».

Un trattino davanti a una parola, come in una [ricerca](search.md), la mette in un blocco di parole da escludere.

## Regole suggerite

Quando salti molti articoli di una fonte con la stessa parola nel titolo e non ne apri nessuno, Read suggerisce una regola. Conta, senza AI. Se dici di no, non lo chiede più. Per non avere nessun suggerimento, spegni **Proponi regole da ciò che salto** in **Impostazioni › Aspetto** (`otr theme -suggest off`).

## Silenziare un argomento per un po’

A volte un argomento è ovunque: un’elezione, un torneo, un lancio. Cercalo e scegli **Silenzia** sotto il campo, o scegli **Silenzia un argomento** in **Impostazioni › Regole**. Di’ per quanto: **1 giorno**, **7 giorni**, **1 mese** o **Sempre**. Prima di silenziare vedi quali articoli da leggere uscirebbero.

- Si scrive come una [ricerca](search.md): ci devono essere tutte le parole, ovunque nell’articolo. `titolo:elezioni` conta solo i titoli, e `"AI"` tra virgolette non prende «aiuola».
- Gli articoli silenziati escono dalle tue liste e dai tuoi [cinque](five.md), e così quelli nuovi. Niente viene eliminato o segnato letto: una ricerca li trova, e un [osservatore](watchers.md) li conta ancora.
- Quello che hai aperto, conservato, rimandato o messo tu in una raccolta resta dov’è.
- Finito il tempo, i nuovi articoli sull’argomento tornano da soli. I vecchi no, così non te li trovi tutti insieme.
- **Termina**, in **Impostazioni › Regole**, riporta anche quelli nascosti. Lì vedi anche fino a quando è silenziato ogni argomento e quanti articoli nasconde.

## Da altre parti

`otr rules` (anche con `-say "la tua frase"`) e `otr mute`, l’API e un agente via MCP fanno lo stesso.
