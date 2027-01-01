## Context

`Find` starts from the address of a site. A person starts from whatever is on their screen.

## Decisions

- **The address first, then the site.** `feed.InHand` unwraps what was copied (schemes of readers, links of Feedly and Inoreader, Google's
  redirects, `r/name`) with no request. `feed.Embed` names the oEmbed address of a video, which tells its channel in one small answer; the
  page of a video is 1.5 MB.
- **Closed networks by name.** A short list, checked before any request. Saying so at once is better than twenty seconds of guessing and a junk
  list of links from a sign-in page.
- **A feed that does not answer now** (429 or 5xx) and that the page or the platform names is found, without articles. Following it leaves the
  rest to the fetcher, which already tries again with patience.
- **One pass for many.** `POST /api/v1/sources/look` reads any text, then looks at each address, four at a time, and sends a line for each as
  discover does. A file with feeds in it (OPML) needs no look: its entries come at once. Following is `POST /api/v1/sources/many`, which is
  what the import did. 50 addresses at most are looked at; feeds of a file up to 5,000 are only listed.
- **Screen.** Main action: Follow N. At 1280 and 390 px it is the same dialog: one field, and under it a row for each with its tick, its name and
  how much it writes. Nothing else until something is found.
- No new dependency.
