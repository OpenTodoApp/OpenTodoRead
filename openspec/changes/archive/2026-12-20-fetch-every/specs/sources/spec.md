## MODIFIED Requirements

### Requirement: Fetching is polite

Each source SHALL be fetched with a conditional request, as often as the follower who wants it most often: by default
every 30 minutes. After a failure the wait SHALL double, up to a day, and the source SHALL show that it could not be
fetched, with a button to try now.

#### Scenario: Not modified

- **WHEN** the feed answers 304
- **THEN** nothing changes and the next fetch is at the source's usual interval

## ADDED Requirements

### Requirement: Choosing how often

A person SHALL choose how often their sources are fetched, from 15 minutes to once a day, and MAY choose differently
for one source. A change SHALL bring a source's next fetch forward when it is now due sooner. A person SHALL be able to
ask for all their sources at once; a source fetched in the last minute SHALL NOT be fetched again for it. On the
public demo the intervals SHALL NOT be changed.

#### Scenario: One source more often

- **WHEN** a person who fetches every hour chooses every 15 minutes for one source
- **THEN** that source is fetched every 15 minutes and the others every hour

#### Scenario: Everything now

- **WHEN** a person asks to fetch all now, and one of their sources was fetched seconds ago
- **THEN** the others are fetched in the next pass and that one is not
