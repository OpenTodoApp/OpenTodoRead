# sources Specification

## Purpose
The sources a person follows: adding, fetching, organising in folders, OPML, and managing them.

## Requirements

### Requirement: Adding a source from any address

A person SHALL add a source by the address of a feed or of a page that names one, with an optional folder. The feed
SHALL be fetched at once and its items shown.

#### Scenario: A site

- **WHEN** a person adds `https://example.com/` and its page names `/feed.xml`
- **THEN** the source is `https://example.com/feed.xml`, with its title and its items

#### Scenario: No feed

- **WHEN** the address is neither a feed nor a page that names one
- **THEN** the answer is 422 `no_feed`, saying so

#### Scenario: A private address

- **WHEN** the address resolves to a private, local or special address and the owner did not allow the local network
- **THEN** the answer is 403 `private_address` and no request reaches it

### Requirement: Fetching is polite

Each source SHALL be fetched every 30 minutes with a conditional request. After a failure the wait SHALL double, up to
a day, and the source SHALL show that it could not be fetched, with a button to try now.

#### Scenario: Not modified

- **WHEN** the feed answers 304
- **THEN** nothing changes and the next fetch is in 30 minutes

### Requirement: OPML in and out

A person SHALL export what they follow as OPML, with folders, and import an OPML file of up to 2 MB.

#### Scenario: Import

- **WHEN** a file with 200 feeds in folders is imported
- **THEN** the 200 sources appear in their folders and are fetched in the background; addresses that are not http or
  https are skipped and counted

### Requirement: Content is safe and private

Articles SHALL be shown without scripts, styles, frames or event handlers, with links that send no referrer, and with
images loaded through this server.

#### Scenario: An image

- **WHEN** an article has an image
- **THEN** the browser loads it from this server, which fetches it only with a valid signature

### Requirement: Managing sources

The settings SHALL list every source the person follows with its folder and the outcome of its last fetch, and SHALL let
the person fetch it now, rename it, move it to a folder and unfollow it. Unfollowing SHALL ask for a second click.

#### Scenario: A failing source

- **WHEN** a source could not be fetched
- **THEN** its row says so in one line, with the whole reason on hover, and offers to fetch it now

#### Scenario: Moving a source

- **WHEN** a person edits a source and gives it the folder Languages
- **THEN** the source is listed under Languages in the sidebar
