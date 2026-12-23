## Decisions

- **A kept page is a row of `memory` without an article (`item_id` 0).** The memory already holds copies that outlive
  their articles, and everything built on it reads the copy. A hidden source with invented articles would put pages in
  lists, counts and the five, and need an exception in each.
- **One page, one kept thing.** Addresses are kept without tracking parameters (`utm_*`, `fbclid` and the like), without
  the place in the page and without a name and password; `http`/`https` and a last slash do not tell two apart. The other
  parameters do, as many sites name their pages by them. An address that leads to another page is kept as that page,
  when its text was read: one that was not may have led to a sign-in.
- **An article wins over its page.** If the person's sources have an article at that address, the article is kept. If the
  page was kept first and the article arrives later, keeping the article links the two instead of making a copy. The
  article is not news about its own page.
- **Trying again is keeping again.** The same request for a page without its text reads it once more. No background
  tries: most of these pages (sign-in, script, file) would give the same answer.
- **Where it is in the app.** A "+" beside the memory's title, as the sources have, and the first choice of the sheet a
  shared link opens. No new screen.
