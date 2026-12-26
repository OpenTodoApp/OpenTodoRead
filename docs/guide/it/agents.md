# App collegate

Un assistente come Claude, un’altra app RSS, il comando `otr` o uno script possono usare il tuo Read. Ognuno ha una chiave sua, che si chiama token, così puoi toglierne uno senza toccare gli altri.

## Collegarne uno

In **Impostazioni › App collegate** scegli che cosa collegare, dagli un nome e scegli **Collega**. Read mostra i passi da seguire, e che cosa copiare a ognuno. Copia subito il token: non viene mostrato di nuovo.

- **Claude**, sul web, sul computer e sul telefono, e **Claude Code**: vedi qui sotto.
- **Un altro assistente**: l’indirizzo e il token, per qualsiasi parli MCP.
- **La riga di comando**: `otr login`, con l’indirizzo e il token.
- **Uno script**: il token, e una prima richiesta da provare.

In cima alla pagina c’è quello che è collegato, con quando l’hai aggiunto e quando è stato usato l’ultima volta. **Rimuovi** lo ferma subito.

## Claude sul web, sul computer e sul telefono

Aggiungi Read una volta sola, sul web o nell’app per computer, e lo trovi anche sul telefono.

1. In **Impostazioni › App collegate** scegli **Claude** e **Collega**, e tieni aperta quella pagina.
2. Apri [i connettori di Claude](https://claude.ai/customize/connectors) e scegli **Add**, poi **Add custom connector**.
3. Incolla l’indirizzo che Read mostra, che finisce con `/mcp`, e continua.
4. Per l’accesso scegli **API key**, incolla il token e mandalo come **Authorization: Bearer**. Se non c’è **API key**, scegli **No sign-in**, apri **Request headers** (può essere in **Advanced**) e aggiungi `authorization` con il valore che Read mostra sotto **Non c’è API key**, che comincia con `Bearer`.
5. Scegli **Add**.

In una chat chiedi «Quali sono i miei 5 di oggi in Read?», o che cosa sai di un argomento. Se Claude non vede Read, accendilo sotto **+**.

Claude chiama il tuo Read dai suoi server, quindi l’indirizzo deve aprirsi da internet, in https. Un Read che raggiungi solo da casa funziona invece con Claude Code. Il piano Free di Claude ha posto per un solo connettore di questo tipo. Con un piano Team o Enterprise il connettore vale per tutta l’organizzazione, e tutti leggerebbero con il tuo token: lì usa Claude Code.

## Claude Code

Scegli **Claude Code** e **Collega**, poi scegli uno dei due modi:

- **Con un comando**: esegui in un terminale quello che Read mostra. In Claude Code, `/mcp` mostra poi `opentodoread` collegato.
- **Con il plugin**: scrivi i due comandi in Claude Code, e dagli l’indirizzo e il token quando li chiede. Aggiunge anche `/opentodo-read:today`, `/opentodo-read:know` e `/opentodo-read:sources`.

## Che cosa può fare un token

Leggere, ordinare, conservare e cercare i tuoi articoli, come fai tu nell’app. Non può cambiare il tuo account o la password, la AI o gli altri token, e non può collegare la tua casella o il tuo OpenTodo.

Se perdi un token, toglilo: smette subito di funzionare.

Per leggere in un’app RSS che hai già, crea una password per lei nella stessa pagina: vedi [Altre app RSS](apps.md).
