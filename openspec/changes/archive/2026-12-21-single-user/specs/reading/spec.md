## ADDED Requirements

### Requirement: Lists of what is unread, saved or all

A person SHALL list items of everything they follow, of a folder or of one source, newest first, 50 at a time, as
unread, all or saved, and SHALL see only items of sources they follow or items they saved.

#### Scenario: A source not followed

- **WHEN** a person asks for an item that is not saved, of a source they do not follow
- **THEN** the answer is 404

#### Scenario: Unfollowing keeps what was saved

- **WHEN** a person unfollows a source with a saved item
- **THEN** the item is still under Saved


## MODIFIED Requirements

### Requirement: What a person chose is kept

The reader SHALL keep every article a person chose, whatever else arrives and whether or not they still follow its
source: one they saved, put in a collection themselves, put off until later and have not read, have among today's five,
or sent to OpenTodo and have not done there. Each source SHALL keep its newest 500 articles besides those. A source not
followed SHALL not be fetched, SHALL keep only its chosen articles, and SHALL go once none is left.

#### Scenario: A busy source

- **WHEN** a person puts an article in the collection "Weekend" and its source then brings 500 newer ones
- **THEN** the article is still in "Weekend", and an article no one chose from before them is gone

#### Scenario: Unfollowing a source with a saved article

- **WHEN** a person unfollows a source with a saved article and the server's sweep has run
- **THEN** the article is still under Saved, and the source is not fetched again

#### Scenario: Nothing chosen any more

- **WHEN** a source is not followed and no article of it is chosen
- **THEN** the next sweep removes the source and its articles

## REMOVED Requirements

### Requirement: Reading what is unread, saved or all

**Reason**: It spoke of other people on the server.
**Migration**: Replaced by "Lists of what is unread, saved or all".
