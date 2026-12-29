# Altri servizi

Se i tuoi appunti stanno in Notion, in Obsidian o da un’altra parte, quello che [conservi](memory.md) in Read può stare anche lì, da solo. Conservi un articolo, sottolinei un passaggio: pochi minuti dopo è lì, con le tue note e un link per tornare in Read.

## Collegarne uno

In **Impostazioni › Altri servizi** scegli **Collega** accanto a uno di questi. Read lo prova prima di salvare qualcosa, e non mostra più né token né password.

- **Notion.** Crea un tuo token nella [pagina dei token di Notion](https://www.notion.so/developers/tokens) con **New token**, incollalo e scegli dove va il database: tra le tue pagine private, o in una tua pagina. Read crea lì un database, con una pagina per ogni cosa che conservi.
- **Una cartella di file.** L’indirizzo di una cartella su Nextcloud, ownCloud o un NAS che parla WebDAV, con un nome e una password. Ogni cosa che conservi è un file Markdown. Se Obsidian apre quella cartella, lì sono note.
- **Un tuo indirizzo.** Read invia ogni cosa come JSON a un indirizzo che scrivi tu, per un flusso di n8n, Zapier o Make, o per uno script. Ogni messaggio è firmato, come in [Standard Webhooks](https://www.standardwebhooks.com), con la chiave che vedi lì.

I token di Notion durano al massimo un anno. Quando il tuo scade, Read te lo dice lì e te ne chiede uno nuovo, e quello che aspettava va nello stesso database. Nel piano gratuito di Notion può crearne uno solo chi possiede lo spazio di lavoro. Va bene anche il token di una connessione interna, dopo che hai condiviso una pagina con lei.

## Che cosa ci va

Tutto quello che conservi o, con **Solo ciò che ha sottolineature o note**, soltanto quello; con il testo dell’articolo o senza. Puoi cambiare dopo. Quando colleghi dici anche se va pure quello che hai conservato finora.

Quello che cambia in Read, come una nuova sottolineatura o una nota, arriva nella pagina che c’è già. I testi molto lunghi in Notion sono tagliati, con un link a quello intero in Read.

## Quello che scrivi lì è tuo

Se cambi una pagina o un file lì, Read non ci scrive più sopra: aggiunge solo le nuove sottolineature in fondo. Se lo cancelli, non torna. Togliere qualcosa dalla memoria, o scollegare, non cancella niente lì. Da lì in Read non arriva niente.

## Quando qualcosa non va

Il servizio lo dice in **Impostazioni › Altri servizi**, e niente va perso: quello che aspetta va appena si può. Se non accetta una cosa sola, quella è in un elenco con il motivo, e le altre vanno.

Un server in casa, come un NAS, ha un indirizzo sulla tua rete. Read li raggiunge solo se chi gestisce il server lo permette con `OTR_ALLOW_PRIVATE`.

## Da altre parti

`otr services`, l’API e un agente via MCP dicono che cosa è andato e che cosa aspetta, cambiano che cosa va, e inviano subito. Il collegamento si fa solo nell’app.
