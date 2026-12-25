## Why

A book brought to Read is one long article. Nothing shows its chapters, says which one a person is in, or takes them to another: they can
only scroll (issue 229). A long article with headings has the same problem.

## What Changes

- A button above a long text opens its contents: the names of its headings, the minutes each takes, the one being read marked. It is
  proposal A of issue 229, a menu on a computer and a sheet on a phone.
- The tools stay five: where there are contents, Listen moves to the sheet of the three dots.
- The names are plain text, limited in length, number and depth, and lead only inside the text.

Only a text of ten minutes or more has them. Many short articles have three headings, and would lose Listen from the bar for nothing.

Out of scope: the list of chapters an EPUB carries, which is better than its headings where a book does not mark them. It comes next.

## Impact

`web/src/reader/contents.ts`, `ContentsMenu.tsx`, `ArticleView.tsx`. They are read from the text on the page, already sanitised: the
server, the API and the stored text are as they were. No new dependency.
