## ADDED Requirements

### Requirement: Finding the feed of a site

From the address a person typed, Read SHALL look for the feed of the site when the page does not name a working one: at the
address a known platform keeps it, behind the links that speak of a feed, at the usual addresses below the page, and in the
site's blog or news. It SHALL pass over feeds of comments and feeds without articles while there is another, and SHALL prefer
the page to a feed that the page does not name and that has been silent for a year. From a page that has articles of its own
it SHALL NOT take the feed of the whole site found by guessing. The search SHALL make at most 24 requests in 20 seconds after
the page itself, each with the rules of every request to a source, and SHALL stop at a site that answers 429. It SHALL NOT
disguise the server as a browser.

#### Scenario: A feed at a usual address

- **WHEN** a person types `example.com`, whose page names no feed and which has one at `/feed/`
- **THEN** the preview shows that feed

#### Scenario: A YouTube channel

- **WHEN** a person types the address of a YouTube channel
- **THEN** the preview shows the channel's videos

#### Scenario: A page refused to this server

- **WHEN** the site answers 403 to its page and 200 to `/feed/`
- **THEN** the preview shows that feed

#### Scenario: A section of a site

- **WHEN** a person types the address of a show, whose page has a list of episodes and no feed, on a site with a feed at `/feed/`
- **THEN** the preview shows the page's episodes, not the feed of the whole site
