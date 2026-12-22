## RENAMED Requirements

- FROM: `### Requirement: Lists of what is unread, saved or all`
- TO: `### Requirement: Lists of what is unread, put off or all`

## MODIFIED Requirements

### Requirement: Marking

Opening an item SHALL mark it read. A person SHALL mark it unread, keep it, and mark all read what the list shows up
to its newest item, so that an item that arrives meanwhile stays unread. "Mark all read" SHALL ask first, saying how
many articles it marks, that it reaches beyond those in view, and that it cannot be undone.

#### Scenario: Keyboard

- **WHEN** a person presses j, k, m, s or v
- **THEN** the next or previous item opens, the open one is marked read or unread, kept, or opened at its source

#### Scenario: Mark all read asks first

- **WHEN** a person looking at five of 42 unread articles chooses "Mark all read"
- **THEN** a dialog says that 42 articles will be marked, and nothing is marked unless they say yes

### Requirement: What a person chose is kept

The reader SHALL keep every article a person chose, whatever else arrives and whether or not they still follow its
source: one they kept, put in a collection themselves (not a rule or the AI), put off until later and have not read, have among today's five,
or sent to OpenTodo and have not done there. Each source SHALL keep its newest 500 articles besides those. A source not
followed SHALL not be fetched, SHALL keep only its chosen articles, and SHALL go once none is left.

#### Scenario: A busy source

- **WHEN** a person puts an article in the collection "Weekend" and its source then brings 500 newer ones
- **THEN** the article is still in "Weekend", and an article no one chose from before them is gone

#### Scenario: Unfollowing a source with a saved article

- **WHEN** a person unfollows a source with a kept article and the server's sweep has run
- **THEN** the article is still in their lists and in the memory, and the source is not fetched again

#### Scenario: Nothing chosen any more

- **WHEN** a source is not followed and no article of it is chosen
- **THEN** the next sweep removes the source and its articles

### Requirement: Lists of what is unread, put off or all

A person SHALL list items of everything they follow, of a folder or of one source, newest first, 50 at a time, as
unread, put off or all, and SHALL see only items of sources they follow or items they kept.

#### Scenario: A source not followed

- **WHEN** a person asks for an item that is not kept, of a source they do not follow
- **THEN** the answer is 404

#### Scenario: Unfollowing keeps what was saved

- **WHEN** a person unfollows a source with a kept item
- **THEN** the item is still there to read, and its copy in the memory
