## Decisions

- **The site's word, and nothing else.** A button to subscribe is on free pages too, and a short text may be a short article. Some sites
  declare paid also what they let one read (The Verge, Der Spiegel): the preview shows it before a rule is saved, and the guide says it.
- **Metered is not paid.** `article:content_tier` `metered` alone is not taken; `isAccessibleForFree: false` beside it is, as it is the site's own yes or no.
- **Only when a rule asks.** Looking at every page of every source would be many requests for who has no such rule. Articles wait in
  `rule_waiting`, as they do for the AI; with both conditions the page comes first, as it costs nothing.
- **Not known is neither.** A page that does not open meets neither "paid" nor "not paid", as a length that is not known meets neither more nor less.
- **Quiet sources.** After ten pages in a row that say nothing or do not open, the next are taken to be the same, and one is looked at each week.
- **On the demo** no page is read, so such a rule is refused there.

## The screen

One block in the builder, with yes or no and a line that says where it comes from. Its main action is still to save the rule. At 390 px the
block takes the width as the others do. In lists an article that is paid has a lock beside its source.
