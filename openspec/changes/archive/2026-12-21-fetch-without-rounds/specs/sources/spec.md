## MODIFIED Requirements

### Requirement: Fetching is polite

Each source SHALL be fetched with a conditional request, as often as the follower who wants it most often: by default
every 30 minutes, plus up to a tenth of that at random so that sources do not all ask at once. After a failure the wait
SHALL double, up to a day, and the source SHALL show that it could not be fetched, with a button to try now. When the
server asks to wait (`Retry-After` with 429 or 503), the wait SHALL be at least that, up to a day; when it says the
feed is gone (410), a day. A feed that moved for good (301 or 308) SHALL be fetched at its new address from then on. A
fetch stopped before it ends SHALL not count as a failure, and a source SHALL never be fetched twice at once.

#### Scenario: Not modified

- **WHEN** the feed answers 304
- **THEN** nothing changes and the next fetch is at the source's usual interval

#### Scenario: Moved for good

- **WHEN** the feed answers 301 to a new address
- **THEN** the source is fetched at the new address from then on, and a 302 changes nothing

#### Scenario: Asked to wait

- **WHEN** the feed answers 429 with `Retry-After: 7200`
- **THEN** the next fetch is two hours later

#### Scenario: Numeric ids

- **WHEN** a JSON Feed has articles with the ids 1, 10 and 100
- **THEN** they are three articles

#### Scenario: A slow feed does not hold the others

- **WHEN** one feed takes long to answer while other sources are due
- **THEN** the others are fetched meanwhile by the free workers, and the slow one is not asked again until it answers
