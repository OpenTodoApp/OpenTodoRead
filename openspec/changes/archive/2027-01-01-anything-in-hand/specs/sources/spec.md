## ADDED Requirements

### Requirement: Whatever a person has in hand

Read SHALL take an address for what it means. The address of a video SHALL lead to the channel that published it; that of an article to the
feed of its site, never to the comments on it; that of a subscription in another reader to the feed inside it; that of any page of a project on
GitHub to its releases, and of a post on Reddit to its community. Addresses that begin with `feed:`, `podcast:` and their like, and `r/name`, SHALL work. Where a page
names several feeds, the one for that part of the site SHALL be preferred.

When an address is of a network that gives no feed to other apps, Read SHALL say so at once, 422 `closed_site` with the network's name, without asking the
site. When a feed that a page or a platform names answers that it cannot now (429 or a server error), the preview SHALL show the source and say so, and a person SHALL
be able to follow it: Read asks again later.

#### Scenario: A video

- **WHEN** a person pastes the address of a YouTube video, also a short one or `youtu.be`
- **THEN** the preview shows the channel's videos

#### Scenario: A link of another reader

- **WHEN** a person pastes `https://feedly.com/i/subscription/feed%2Fhttps%3A%2F%2Fexample.com%2Ffeed`
- **THEN** the preview shows the feed at example.com, and Feedly is not asked

#### Scenario: The comments on an article

- **WHEN** the page of an article names only the feed of its comments, and the site has a feed at `/feed/`
- **THEN** the preview shows the site's feed

#### Scenario: A closed network

- **WHEN** a person types the address of a profile on Instagram
- **THEN** they read that Instagram gives no feed to other apps, and no request reaches it

#### Scenario: A feed that does not answer now

- **WHEN** a page names a feed whose server answers 503
- **THEN** the preview names the source and says that its articles come later, and following it makes it a source

### Requirement: Many sources at once

A person SHALL paste several addresses, a text with links in it, or choose or drop a file, where one address goes: OPML, the lists of accounts of Mastodon and
YouTube, the bookmarks of a browser, or any text. Read SHALL look at up to 50 addresses, a few at a time, and show each as soon as it is known with
its name and how much it writes, or why it cannot be followed; the feeds of an OPML file SHALL be listed with their folders without asking the
sites. What is followed already SHALL be said and not ticked. Nothing SHALL be followed until the person says so, and then all that is ticked SHALL be followed
together. Only addresses a source may have SHALL be reached. The same SHALL be on the API, over MCP and in `otr`. On the public demo it SHALL
be closed.

#### Scenario: A list from a friend

- **WHEN** a person pastes a message with seven links, one of which is broken
- **THEN** six are shown ticked as they are found, the seventh says why not, and one press follows the six

#### Scenario: The file of another reader

- **WHEN** a person drops an OPML file with 200 feeds in folders on the field
- **THEN** the 200 are listed at once by folder, and those left ticked are followed in their folders

#### Scenario: Nothing in it

- **WHEN** the text has no address in it
- **THEN** the answer is 400 `no_addresses`

#### Scenario: Signed out

- **WHEN** a request without a sign-in looks at many addresses or follows them
- **THEN** the answer is 401 and no site is asked

### Requirement: A selection to start from

Where a source is added, and on the first screen, Read SHALL offer a few subjects, each with a selection of sources chosen by hand whose feeds work: those in the
person's language first, then those in English. Choosing a subject SHALL show its sources to tick, a few of them ticked, and one press SHALL follow them in a folder
with the subject's name, which the person can change. The selections SHALL be in the program: no site is asked before a source is followed. The same SHALL be on
the API, over MCP and in `otr`.

#### Scenario: Starting from nothing

- **WHEN** a person who follows nothing presses Science and then Follow
- **THEN** the ticked sources are followed in the folder Science

#### Scenario: Followed already

- **WHEN** a selection has a source the person follows
- **THEN** it says so and cannot be ticked
