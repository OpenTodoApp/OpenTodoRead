# The pages of a PDF

## Why

A PDF becomes text that fits the screen. Its figures, formulas and tables are lost there, and a PDF of scanned pages has nothing to
read at all: the only way to see them is to leave Read for the browser's viewer or a download (#222).

## What Changes

- **Text / Pages** above a PDF. It opens as text, as today; **Pages** shows its original pages in the same place, with the page's
  number, a way to go to one, and a zoom. Going back to the text goes back to where one was.
- **A PDF without text opens on its pages**, with nothing to choose.
- The end of the last page marks an article put off as read, as the end of the text does.

## Out of scope

Selecting, highlighting and following links on the pages, remembering the page between two openings, and pages without a connection.
It advances the reading of files in PLAN.md. One new dependency, `pdfjs-dist` 6.5.438 (Apache-2.0, no network calls of its own):
500 KB of script and a 1.3 MB worker, loaded only when pages are shown, and 2.9 MB of fonts, character maps and decoders in the
binary, asked for one by one when a PDF needs them. No step when updating.
