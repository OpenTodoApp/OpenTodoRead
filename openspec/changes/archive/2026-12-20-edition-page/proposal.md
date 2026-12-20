# The edition page

## Why

pixari chose B · Rassegna among the proposals in the workbench (`Proposals/edition`): the edition as a page of its own,
in one quiet column, that ends.

## What Changes

- On a wide screen, the edition is the page beside the list whenever no article is open; an article opened from
  either has a way back to it. On a phone, an "Edition" pill before Unread opens it in place of the list.
- The page: the date and since when, the number of stories and articles, then the stories numbered, the one most
  sources cover first and large with its summary. Each shows its sources as dots in their hues and "and N other
  sources", which unfolds every source's headline; the first is unfolded.
- It ends with "End of the edition", how many articles stay in Unread, and "Done", which finishes it.
- When the server starts (or the embedding model changes), the articles of the last 48 hours that are in no story
  are put in stories, so articles fetched before stories existed are grouped too.

## Capabilities

### Modified Capabilities

- `reader-look`: the edition page.

## Impact

`web/src/reader/EditionView.tsx`, stories `Reader/Quiete/Edition` and `EditionFinished`. No new dependency.
