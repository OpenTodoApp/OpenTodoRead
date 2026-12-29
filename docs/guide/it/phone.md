# Read sul telefono

L'app Read per Android e iPhone apre il tuo server, con ciò che solo un'app può aggiungere: Read nel menu Condividi, un widget con i tuoi cinque, e Indietro che chiude un articolo. Per esempio, condividi un link dal browser con Read per seguire il suo sito.

## Collegarsi

- Nella prima schermata scrivi l'indirizzo del tuo server, come lo apri nel browser, e scegli **Collega**. L'app controlla che lì risponda Read.
- **Prova la demo** apre la demo pubblica, con fonti di esempio e senza account.
- **Contattaci** dice come raggiungere chi fa Read. È anche nella pagina di accesso e in **Impostazioni › Informazioni**.
- Per usare un altro server, scegli **Cambia server** quando il server non risponde, o su Android tieni premuta l'icona dell'app.

## Un server che chiede un certificato

C'è chi mette davanti al server un proxy che lascia entrare solo i dispositivi con un certificato (mutual TLS). Quando il tuo lo chiede, l'app per Android lo dice e mostra **Scegli certificato**.

- **Su Android** installa prima il certificato nelle impostazioni del telefono: cerca lì "certificato", e scegli quello per VPN e app. Poi sceglilo nell'elenco che mostra Android. Read ne tiene solo il nome.
- **Su iPhone** arriva con una prossima versione dell'app, dove sceglierai il tuo file `.p12`. Fino ad allora installa il certificato nelle Impostazioni dell'iPhone e apri Read in Safari.
- Quando il certificato scade, l'app dice che il server non l'ha accettato, e lì scegli quello nuovo.
- **Cambia server** lo dimentica.

## Condividere con Read

- In qualsiasi app scegli **Condividi**, poi **Read**. Il [foglio di condivisione](sources.md) propone di seguire il sito, di chiedere cosa sai già della pagina, o di cercare.

## Il widget

- Aggiungi **I tuoi 5** dai widget del telefono. Mostra [i tuoi cinque](five.md), quelli letti in un colore più tenue, e quanti ne restano. Se lo allunghi, dice anche da dove viene ciascuno.
- Chiede al tuo server circa ogni ora, dalle 5 del mattino, così i cinque del giorno ci sono prima che tu apra Read. Sul quando decide il telefono. Se il server non risponde, tiene i cinque che ha, con il loro giorno.
- Su iPhone, se il tuo server chiede un certificato, il widget cambia solo quando apri Read.
- Un titolo apre il suo articolo nell'app. Uscire dall'account svuota il widget.

## Notifiche

- Accendi **Permetti le notifiche** in **Impostazioni › Notifiche**, o su un [osservatore](watchers.md) o una [fonte](sources.md). Il telefono te lo chiede una volta.
- È l'app a chiedere al tuo server, senza nessuno nel mezzo, quindi una notifica può tardare. **Su Android** chiede ogni 15 minuti circa, e meno spesso mentre il telefono è a riposo. **Su iPhone** decide iOS, da quanto spesso apri Read: possono passare ore. Aprire Read chiede subito.
- Per saperlo in pochi minuti, consenti le notifiche nel browser del telefono: le porta chi fa il browser, cifrate.
- Se su Android non arriva niente, alcuni telefoni fermano le app che non apri da un po': nelle impostazioni del telefono lascia che Read lavori in background.

## Zoom

- Nell'app, e con Read nella schermata Home, due dita non ingrandiscono la pagina. Se lo vuoi, attiva **Zoom con due dita** in **Impostazioni › Aspetto**, su quel telefono. In un browser è attivo finché non lo spegni.
- Per leggere con un testo più grande, scegli **Aa** in un articolo. Lì c’è anche **Pagine**, che lo gira una pagina alla volta, con il dito di lato o con un tocco.

## Cosa tiene l'app

Solo l'indirizzo del server, i cinque del widget, il certificato che hai scelto, e una chiave con cui l'app chiede i cinque e che cosa notificare: non apre altro, e smette di funzionare quando esci dall'account. Sta tutto sul telefono. Niente va a nessuno se non al tuo server.
