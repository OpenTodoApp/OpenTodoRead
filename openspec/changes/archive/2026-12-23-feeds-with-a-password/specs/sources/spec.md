## ADDED Requirements

### Requirement: Sources that want a name and a password

When a site answers that it wants a name and a password (HTTP Basic), previewing or following it SHALL be refused with 422
`login_wanted`, naming the address that asks, and the person SHALL be able to give them there. Read SHALL try them before
keeping them; those the site does not accept SHALL be refused with 422 `login_refused` and change nothing. A name and password
written in the address SHALL be taken out of it and treated the same. For a source followed already they SHALL be given,
replaced or forgotten on its own. All of it SHALL be in the app, on the API, the MCP server and the CLI, which never takes a
password as an argument, and SHALL be closed on the public demo.

#### Scenario: Adding a closed feed

- **WHEN** a person adds the address of a feed that wants a name and a password
- **THEN** they read which site asks, write them, see the preview, and follow it

#### Scenario: A wrong password

- **WHEN** the site does not accept the name and password
- **THEN** the person reads so, and nothing is followed or kept

#### Scenario: They stop working

- **WHEN** the site no longer accepts the name and password of a followed source
- **THEN** the source is among those not working and says that its site no longer accepts them, and its card takes new ones

#### Scenario: Signed out

- **WHEN** someone who is not signed in sets or forgets a source's name and password
- **THEN** the answer is 401 and nothing changes

### Requirement: Where a source's name and password go

A source's name and password SHALL be sent only to the site they were given for: the same host and port, and never over http
when that site is https. A redirect to another site, a feed that moved to one, and links, images or sound on other sites
SHALL NOT get them. The feed, its articles' pages, images and sound on that site SHALL. They SHALL be kept in the secrets
files, never in the database, and SHALL NOT appear in an answer, a log, an error or an OPML export, which SHALL say how many
sources have them. Unfollowing a source SHALL forget them.

#### Scenario: A redirect to another site

- **WHEN** a feed read with a name and a password redirects to another host
- **THEN** that host is asked without them

#### Scenario: Another source's article

- **WHEN** an article of one source shows an image on the site of a source with a password
- **THEN** the image is asked for without them

#### Scenario: Export

- **WHEN** a person exports their sources as OPML
- **THEN** the file holds no name or password, and says how many sources have them

## MODIFIED Requirements

### Requirement: Following a page without a feed

When an address is a page that neither names nor links a feed, the preview SHALL show the articles of the list of links that
looks most like its articles, say that the page has no feed, and offer the other lists found on it. A person SHALL follow the
page by the list they choose, and SHALL be able to choose another later. Nothing SHALL be followed before the articles were
offered: following such a page without a list SHALL be refused with 422 `only_page`. A list is named by a path of tags and
classes; one that is not such a path, or selects nothing, SHALL be refused with 422 `no_list`. The page SHALL be reached as a
feed is, never at a private address unless the owner allowed the local network, without filling in a sign-in page and without
running its scripts. The same SHALL be on the API, the MCP server and the CLI, and an OPML export SHALL keep the list.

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
