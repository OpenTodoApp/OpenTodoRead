## Why

A person who pays for a newsletter follows its site in Read and gets the first lines: its feed cuts the articles, and Read is not
signed in there. The browser extension can already save such a page as the person sees it, but only one press at a time, and
puts each among those to read.

## What Changes

- The extension's popup has a switch, off at first: "Whole articles from this site, as I open them". The browser asks the person for
  that site alone.
- When the person opens an article there, the extension gives their Read the page as they see it. Read fills the article it has, and
  saves nothing it does not.
- Back in Read, the open article shows the whole text without being opened again.

## Considered and left out

- **The site's session (a cookie) kept in Read, to fetch the pages by itself.** It would open the person's whole account there, not
  one newsletter; it ends without notice; and it is automated access, which sites such as Substack forbid in their terms.
- **Opening the articles in the background from the extension.** Also automated access: only what the person opens is taken.
- **The letters by mail** stay the way that needs nothing to be opened (Newsletters).

## Impact

- `extension/`: a background script, and a script on the sites chosen; no new permission at installation.
- `POST /api/v1/saved` takes `fill`. No migration.
- The threat model: the extension now runs on the sites the person chose.
