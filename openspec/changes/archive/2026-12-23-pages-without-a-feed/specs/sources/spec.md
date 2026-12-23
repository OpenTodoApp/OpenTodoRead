## MODIFIED Requirements

### Requirement: Adding a source from any address

A person SHALL add a source by the address of a feed or of a page that names or links one, with an optional folder. The feed
SHALL be fetched at once and its items shown.

#### Scenario: A site

- **WHEN** a person adds `https://example.com/` and its page names `/feed.xml`
- **THEN** the source is `https://example.com/feed.xml`, with its title and its items

#### Scenario: No feed

- **WHEN** the address is neither a feed nor a page that names or links one, and it has no list of articles
- **THEN** the answer is 422 `no_feed`, saying so

#### Scenario: A private address

- **WHEN** the address resolves to a private, local or special address and the owner did not allow the local network
- **THEN** the answer is 403 `private_address` and no request reaches it

## ADDED Requirements

### Requirement: Following a page without a feed

When an address is a page that neither names nor links a feed, the preview SHALL show the articles of the list of links that
looks most like its articles, say that the page has no feed, and offer the other lists found on it. A person SHALL follow the
page by the list they choose, and SHALL be able to choose another later. Nothing SHALL be followed before the articles were
offered: following such a page without a list SHALL be refused with 422 `only_page`. A list is named by a path of tags and
classes; one that is not such a path, or selects nothing, SHALL be refused with 422 `no_list`. The page SHALL be reached as a
feed is, never at a private address unless the owner allowed the local network, without signing in and without running its
scripts. The same SHALL be on the API, the MCP server and the CLI, and an OPML export SHALL keep the list.

#### Scenario: A page with a list of news

- **WHEN** a person types the address of a page of news without a feed
- **THEN** they see its latest articles, with their dates when the page has them, and can follow it

#### Scenario: The wrong part

- **WHEN** the articles shown are the site's guides and not its news
- **THEN** the person chooses another part of the page, sees its articles, and follows that one

#### Scenario: A page with nothing to follow

- **WHEN** a page has no feed and no list of links that looks like articles
- **THEN** the answer is 422 `no_feed`, and the person reads what to try instead

#### Scenario: A feed only linked in the text

- **WHEN** a page does not name its feed in its head but links it at its foot
- **THEN** the feed is followed, not the page

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks to preview or follow a page
- **THEN** the answer is 401 and the page is not fetched

### Requirement: What a followed page brings

Each link not seen before in the list SHALL become one article, with the title, date and lines the page gives of it, whose
text is read from its own page like that of a cut feed. An article without a date SHALL have the day it was found, in the
page's order; when a page is first followed, at most ten without a date SHALL come in. A page SHALL be fetched every three
hours, or as often as the person's sources when that is less often, unless they chose for that page. When the page changes
shape, the list SHALL be found again by the articles already seen in it; when it cannot be, the source SHALL be among those
that do not work, with the reason, and SHALL bring nothing else in.

#### Scenario: Two new articles

- **WHEN** a followed page has two links that were not there before
- **THEN** two articles come in, and those already seen are not new again

#### Scenario: An archive of twenty years

- **WHEN** a person follows a page that lists 230 essays without dates
- **THEN** the ten at its top come in, and later only what is added

#### Scenario: The page is redesigned

- **WHEN** the same articles are on the page in another markup
- **THEN** the source goes on, and only what is new comes in

#### Scenario: The list is gone

- **WHEN** nothing on the page is known any more and the list is not where it was
- **THEN** the source says that its articles are no longer on the page, and the person can choose them again
