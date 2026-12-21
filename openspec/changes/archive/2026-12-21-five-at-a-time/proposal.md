## Why

pixari on the list: "Brutto ma funziona. L'elenco degli articoli così mi sembra un po' illeggibile e overwhelming".
Earlier: "Non mi piace che apro un contenitore pieno di roba, mi sento overwhelmed, non so cosa leggere", and he wants
an explicit end: "hai finito o vuoi continuare?". Of three proposals (A Titoli, B Per fonte, C Cinque alla volta, in
`web/src/proposals/list.stories.tsx`) he chose C.

## What Changes

- The list to read shows five articles at a time, with room: the source with its colour, time and minutes, the title
  in larger type, two lines of text. No initial in a circle.
- After the five: "Hai finito o vuoi continuare?" with "Altri 5" and "Basta per oggi"; the rest stays, and its count
  is said. The header says "5 di 42".
- "Basta per oggi" holds for the person's day on that device; "Riprendi" brings the list back.
- Other lists (search, watchers, later, saved, everything, collections, topics) stay whole.
- Later the five are chosen by rules and the person's prompt ("i tuoi 5 di oggi"); today they are the next five.
