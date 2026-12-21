## MODIFIED Requirements

### Requirement: OPML in and out

A person SHALL export what they follow as OPML, with folders, and import an OPML file of up to 2 MB. An import SHALL
skip, and count, every address the fetcher would refuse, and SHALL stop at the most sources a server follows.

#### Scenario: Import

- **WHEN** a file with 200 feeds in folders is imported
- **THEN** the 200 sources appear in their folders and are fetched in the background; addresses that are not http or
  https are skipped and counted

#### Scenario: Private addresses in a list

- **WHEN** a list names a feed at a private or local address and the local network is not allowed
- **THEN** that feed is skipped and counted, not kept as a source that fails for ever

## ADDED Requirements

### Requirement: At most 2,000 sources

A server SHALL follow at most 2,000 sources, ten times what Read is made for. Following one more SHALL be refused with
a message that says to unfollow some first; an import SHALL add what fits and say that the rest were not added.

#### Scenario: A list past the limit

- **WHEN** a list is imported while the server follows 1,999 sources
- **THEN** the first new feed is added, the rest are skipped, and the answer says why
