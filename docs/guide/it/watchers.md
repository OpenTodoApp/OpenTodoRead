# Osservatori

Un osservatore è una ricerca che continua a cercare. Dagli delle parole, come un prodotto, una legge o una persona, e trova ogni nuovo articolo delle tue fonti che le contiene. Un punto accanto al suo nome dice che c’è qualcosa che non hai ancora visto.

## Crearne uno

Cerca qualcosa e scegli **Osserva**, l’occhio accanto al campo, o scegli **Nuovo osservatore** in [Esplora](explore.md). Si scrive come una [ricerca](search.md): nell’articolo devono esserci tutte le parole, le `"parole esatte"` vanno tra virgolette, `-parola` esclude e `fonte:` cerca in una fonte sola. Per esempio, `apple -ricetta fonte:verge`. Aprire l’osservatore mostra che cosa ha trovato e toglie il punto.

## Su tutto il web

Spunta **Cerca anche su tutto il web** e un osservatore trova anche i nuovi articoli dei siti che non segui. Oppure cerca un argomento in cima a [Esplora](explore.md) e scegli **Segui questo argomento su tutto il web**, sotto i siti.

- Usa il tuo motore di ricerca, quello di [Esplora](explore.md); se non ne hai uno, Read te lo chiede lì.
- Cerca subito, poi tre volte al giorno. Sono circa 90 ricerche al mese per ogni osservatore, e possono farlo al massimo 10 osservatori. Tavily e Brave ne danno circa 1000 al mese gratis, e una ricerca in Esplora ne usa due: con 10 osservatori restano circa 50 ricerche in Esplora.
- Read apre ogni pagina e tiene solo gli articoli delle ultime due settimane che hanno tutte le tue parole, al massimo 10 per ricerca. Un articolo porta il nome del suo sito. I siti che segui restano fuori, perché i loro articoli arrivano comunque, e così quelli che hai scelto di non vedere più.
- Scegli parole che dicono abbastanza: `"James Webb"` trova meglio di `telescopio`. `-parola` e `-sito:example.com` escludono; gli altri filtri sul web non funzionano.
- Se il motore rifiuta la chiave o le ricerche del mese sono finite, la lista lo dice.
- Spegnilo, o togli l’osservatore, e quello che aveva trovato lì se ne va, tranne ciò che hai aperto o conservato.

Tutto quello che arriva dal web è anche in **Dal web**, tra le tue fonti.

## Una vista

Una ricerca di soli [filtri](search.md), come i podcast sotto i 15 minuti, è una vista: una lista a cui tornare. Non ha il punto, perché non cerca niente di preciso. Cerca con i filtri, poi scegli **Salva vista**; è in Esplora con gli osservatori, e la puoi fissare.

## Notifiche

Spunta **Avvisa i miei dispositivi** su un osservatore e, quando trova qualcosa, il telefono o il computer te lo dice, anche con Read chiuso. Anche una [fonte](sources.md) può avvisarti di ogni nuovo articolo. È tutto spento finché non lo accendi.

- Ogni dispositivo si autorizza per conto suo: spuntare la casella lo chiede al browser o all’app che stai usando. In **Impostazioni › Notifiche** ci sono tutti, con un interruttore per ogni osservatore e per le fonti che avvisano, e una prova.
- Più articoli trovati vicini fanno una notifica sola, al massimo ogni 5 minuti, e una nuova prende il posto dell’ultima. Toccarla apre quello che l’osservatore ha trovato.
- Se la prova non arriva, la pagina dice dove si è fermata. Se è arrivata e non hai visto niente, la nasconde il computer o il telefono: su un Mac guarda in **Impostazioni di Sistema › Notifiche** il tuo browser, e controlla che non ci sia una Full immersion attiva.
- Nel browser di un iPhone o iPad aggiungi prima Read alla schermata Home (**Condividi**, poi **Aggiungi alla schermata Home**) e aprilo da lì. Read deve essere a un indirizzo https.
- Nelle [app per il telefono](phone.md) le notifiche arrivano più tardi che in un browser: non c’è un nostro server nel mezzo, quindi è l’app a chiedere al tuo di tanto in tanto.
- Uscire su un dispositivo, o cambiare la password da un altro, ferma le sue notifiche. Lo stesso se lì non apri Read per 90 giorni.

In un browser, una notifica va dal tuo server al dispositivo passando per il servizio di chi fa il browser: Google per Chrome, Apple per Safari, Mozilla per Firefox. È cifrata per il tuo browser. Quel servizio sa quale dispositivo ne riceve una, quando, da quale server e quanto è lunga, mai che cosa dice. Le app per il telefono chiedono direttamente al tuo server, e nessun altro lo sa.

## Farti avvisare altrove

Un osservatore può avere un **Indirizzo da avvisare**: un indirizzo https, come un bot in una chat, ntfy o un tuo script, che riceve titoli e link dei nuovi articoli, al massimo ogni 5 minuti. Ogni chiamata è firmata con la chiave mostrata lì, così chi la riceve può verificare che viene dal tuo server.

## Osservatore o regola?

Un osservatore ti mostra gli articoli e basta. Una [regola](rules.md) ci fa qualcosa: li segna letti, li conserva o li mette in una raccolta.

## Da altre parti

`otr watch`, l’API e un agente via MCP aggiungono osservatori, ne accendono o spengono le notifiche (`otr watch ID -notify on`), li fanno cercare sul web (`otr watch ID -web on`) e leggono che cosa hanno trovato. Un agente non può impostare l’indirizzo, né autorizzare un dispositivo.
