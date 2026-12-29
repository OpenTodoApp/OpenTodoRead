# Il tuo account

Read appartiene a una persona sola: te. In **Impostazioni › Account** cambi il nome, la tua immagine, e l’indirizzo email e la password con cui entri.

## La tua immagine

Premi **Cambia** accanto alla tua immagine. **Iniziali e disegni** ha le tue iniziali e cinque disegni, nel colore che scegli. **Una foto** prende un’immagine dal tuo dispositivo: trascinala sotto la finestra rotonda, e ingrandiscila con **Zoom**. Parte solo il quadrato che vedi, senza il luogo o la data che il file può contenere. Resta sul tuo server.

## La lingua

Read parla inglese, italiano, ucraino e russo: usa la prima che il tuo dispositivo chiede. **Lingua dell’interfaccia** ne sceglie un’altra, solo per questo dispositivo; **Lingua del dispositivo** torna indietro. Questa guida è in inglese e in italiano.

## Il tuo indirizzo email

È quello con cui entri, quindi per cambiarlo serve la password. Read non manda messaggi per controllare il nuovo indirizzo: rileggilo prima di salvare.

- I dispositivi già dentro restano dentro. Se hai sbagliato a scrivere l’indirizzo, cambialo di nuovo da uno di quelli.
- I tuoi token e le altre app RSS continuano come prima.

## Il tuo provider

Se il tuo server ha un provider OpenID Connect, come Authentik o Keycloak, sotto la password trovi **Accedi con** e il suo nome. Premi **Collega**, scrivi la password e accedi lì. Da allora la pagina di accesso ha lo stesso pulsante, ed entra solo l’account che hai collegato.

- Chi gestisce il server può togliere la password. Finché il provider è collegato, entri solo con quello.
- **Scollega** chiede la password, con cui poi entri, e fa uscire gli altri dispositivi.
- Uscire da Read non ti fa uscire dal provider. Su un computer non tuo, fai entrambe le cose.
- Una nuova password non scollega il provider. Se qualcun altro conosceva la vecchia, guarda chi è collegato, e scollega chi non sei tu.
- Le app per il telefono aprono il provider nel browser, ti chiedono conferma e tornano con l’accesso fatto. Prima collegalo da un browser.

Per dare un provider al tuo server, vedi [Installare Read](https://github.com/OpenTodoApp/OpenTodoRead/blob/main/docs/install.md#sign-in-with-your-own-provider).

## Se non riesci a entrare

Sul computer che fa girare Read, `opentodoread reset-password` stampa il tuo indirizzo email e una nuova password, e scollega il provider. Vedi [Installare Read](https://github.com/OpenTodoApp/OpenTodoRead/blob/main/docs/install.md).
