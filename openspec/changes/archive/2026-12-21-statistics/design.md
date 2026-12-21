## Decisions

- **A table of hours, not of events.** A row per hour, kind and key keeps years in a few megabytes, answers with two
  scans, and cannot tell which article was read when. Hours, in UTC, so that days follow the person's time zone.
- **What the person's things already tell is not counted again:** what was kept, highlights, corrections and tasks are
  read from their own tables.
- **The archive a new source brings is not "arrived":** only what was published in the 48 hours before it was fetched.
  Otherwise the day two hundred sources are imported would flatten every other day.
- **A search made while typing counts once.** The last words are compared in memory, and never stored.
- **Insights are rules, not a model:** the same numbers always say the same thing, without a key.
- **Prices are written by the person.** Looking them up would be a call to a third party, and a wrong one misleads.
