## Where the older articles are

Measured on 60 blogs people follow, of which 55 have a feed Read can use from here: older pages of the feed itself give more
for about a quarter of them. So there are two ways, tried in order:

1. The feed's own pages: the one it names (RFC 5005 `prev-archive` and `next`, JSON Feed `next_url`), or `?paged=N`, as
   WordPress answers, then `?page=N`.
2. The site: the maps named in `robots.txt`, or `/sitemap.xml`; when no map names articles, the page that lists them all
   (the home page, `/archive/`, `/archives/`, `/blog/`, `/posts/`). Which addresses are articles is told from those the
   source already has: the same shape of path. Each article is then read from its own page, with its date.

With both, 39 of the 55 gain older articles; most of the others already have their whole history in the feed.

An article without a date that can be told is left out: it would have no place in the list.

## Politeness

One page at a time for each server of Read, 5 seconds apart, or the `Crawl-delay` the site asks (5 minutes at most).
`robots.txt` is followed for `OpenTodoRead` or `*`. `Retry-After` is honoured. Seven failures in a row, over about two
hours, stop it, and the person can go on from there. A blog of a thousand articles without older pages takes an hour and
a half: it is read once, so there is no hurry.

## Nothing new

The person did not wait for these articles. They come in as read, marked `items.archive`, and what looks for news (watchers,
notices, the edition, the first article of a source, proposals of rules) leaves them out. They are in the source's list, in
the search and for an agent like any other. An article newer than the newest one known is left to the next fetch, which
brings it as new.

## Limits

20,000 articles for a source, 3,000 pages of a feed, and it stops when the disk is nearly full (512 MB free). The limit of
500 is lifted only after the first page of the archive was read: what the feed itself still has beyond 500 would
otherwise come back as new. Turned off, the source goes back to its newest 500 at the next fetch that has something.

Newsletters, pages without a feed, and accounts of Bluesky and Mastodon have no older pages to ask for: from then on Read
keeps all that comes.
