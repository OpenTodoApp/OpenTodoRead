## ADDED Requirements

### Requirement: Muting a subject

A person SHALL mute a subject, written as a search, for a day, a week, a month or until they end it. The unread articles
it finds, and those that arrive while it lasts, SHALL leave the lists, the unread counts and today's five, and SHALL NOT
be deleted nor marked read. Another RSS app SHALL NOT list them either. A search, a watcher and the page of a person or
subject SHALL still show them. An article the person opened, listened to, kept, put off or put in a collection
themselves SHALL NOT be hidden. When its time passes a mute SHALL end by itself, and the articles it hid SHALL NOT come
back among the unread. When the person ends it, they SHALL come back, unless another mute hides them. Muting the same
words again SHALL set the new end.

A person SHALL see what is muted, until when and how many articles each mute hides, and before muting how many
unread articles would leave the lists. The API, MCP and `otr` SHALL do the same. Only the person signed in or a token
of theirs SHALL reach it.

#### Scenario: An election for a week

- **WHEN** a person mutes "election" for a week and an article on the election arrives the next day
- **THEN** it is in no list and no count, and a search for "election" finds it, unread

#### Scenario: Among today's five

- **WHEN** one of today's five is on the subject just muted and the reader's signals chose them
- **THEN** it leaves the five and the next best takes its place

#### Scenario: Kept or put off

- **WHEN** an article put off until tomorrow is on a muted subject
- **THEN** it is in the list of what was put off, and among the unread tomorrow

#### Scenario: Named only in the page

- **WHEN** an article arrives as a title, and its page, read later, is on a muted subject
- **THEN** it leaves the lists then, unless it is among today's five already

#### Scenario: It ends by itself

- **WHEN** the week has passed
- **THEN** new articles on the election are shown, the mute is not listed any more, and those it hid are still only
  found by searching

#### Scenario: Ended by hand

- **WHEN** a person ends a mute that hides 14 articles
- **THEN** the 14 are unread in the lists again

#### Scenario: Nothing to look for

- **WHEN** a person mutes only words to leave out, or no words
- **THEN** the answer is 400 and nothing is muted

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks for what is muted or mutes a subject
- **THEN** the answer is 401
