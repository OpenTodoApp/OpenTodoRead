## Why

pixari, 2027-01-01: reading should be "AAA+". Fifteen real articles that are hard to show were read in Read, from arXiv, Wikipedia, blogs of
engineers and Substack. Formulas vanished or were written twice, the number of a note left Read for the site, code was one grey block, the
columns of a table broke words in two on a phone, videos inside an article were gone, and an Arabic text had its title on the wrong side.

## What Changes

- Formulas are drawn, those that a page brings as MathML and those it writes in TeX.
- A note opens where its number is: beside it on a computer, at the foot of a phone. It has a way to its place in the text, and from there
  a way back.
- Code has colours and a button to copy it. Tables keep their words whole and scroll sideways.
- A YouTube video inside an article is its still picture, and plays in its place once pressed. Players of other sites are a link.
- A text in Arabic, Hebrew or another script written from right to left is laid out so, with its title.
- Quieter links, balanced titles, even lines, full-strength quotes.

## Impact

- `internal/content` (`tidy.go`, the policy), `web/src/rich/`, `Prose`, `index.css`. No new route and no migration. Articles kept
  before show the new look; formulas and videos that were taken out of them come back only if their page is read again.
- Two things are added to the app, each fetched from Read itself only by a text with formulas: Temml 0.14.1 (MIT, 61 kB compressed) for those
  written in TeX, and the typeface STIX Two Math (SIL OFL, 392 kB) when the device has none for formulas.
