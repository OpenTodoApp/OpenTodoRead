# Links inside books

## Why

A book's contents and the numbers of its notes are links, and in Read they led nowhere: its own links were dropped when it was
cleaned. A book with notes could be read only in a line, and a chapter found only by scrolling.

## What Changes

- **The contents open their chapter**, a note's number goes to its note, and the note's link back returns to the text. The same in
  a Markdown file with footnotes, and in a saved HTML file with links to its own places.
- **Notes a book keeps out of its order** (pages it marks `linear="no"`) are at the end of the text when something in it links to
  them. Before, they were not there at all.
- The article stays the one open: such a link moves the text, and changes neither the address nor what Back does.
- A link to a page the book does not have stays as words.

## Out of scope

A table of contents of Read's own, a way back other than the one the book has, notes shown in a bubble, links to the titles of a
Markdown file, and the links of feeds and web pages, which still open the page. Books already brought in keep the text they were
cleaned to. It advances stage 5 of PLAN.md (beyond articles). No new dependency; no step when updating.
