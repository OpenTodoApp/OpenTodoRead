# Find the feed from a plain address

## Why

A person types the address of a site and expects Read to do the rest. Measured on 443 real sites
(`internal/fetch/testdata`), Read ended at a feed for 223, 50%: many sites have one and do not name it where Read looked.

## What changes

After the feed the page names, now read wherever it is on the page, Read looks in this order and stops at the first feed that
has articles:

- the address a well-known platform or newspaper keeps its feed at (`internal/feed/known.go`), and Apple's directory for the
  address of a podcast on Apple Podcasts;
- links that speak of a feed, and the page that lists a site's feeds, taking the one of the whole site;
- the usual addresses (`/feed/`, `/rss.xml` and so on), below the page typed, and at the root when the page has no articles;
- the site's "Blog" or "News", from its home page;
- the page itself, as before.

It passes over feeds of comments, feeds without articles and feeds nobody wrote in for a year that a page does not name. It
follows a page that only sends on to another, tries the address with or without "www." when one does not answer, and asks for
the feed also when the page is refused. When the address, or the feed its page names, asks for a name and a password, it stops
and the person is asked for them. It reads feeds up to 16 MB, as podcasts with a thousand episodes need.

At most 24 requests in 20 seconds after the page, three at a time; a site that says "too many" is not asked again.

Result: 345 of 443, 78%; with pages followed as sources, 387, 87%. On the 180 sites chosen after the work and not looked at
before, 125 (69%) against 87 (48%); 128 after what they taught. A later run gave 339 (77%): some sites refuse or time out on
one day and not on another.

## Out of scope

Getting past a site's check for robots, signing in, running scripts, and searching with a third party. Sites that have no
feed (Instagram, X, TikTok, Twitch) stay without.

## Impact

`Fetcher.Find` moves to `internal/fetch/find.go`. No new route, setting, migration or dependency.
