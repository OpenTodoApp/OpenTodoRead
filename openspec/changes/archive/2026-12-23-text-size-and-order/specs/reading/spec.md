## ADDED Requirements

### Requirement: The size and width of an article's text

Above an article, and above something kept, a person SHALL choose the size of its text among four, from the usual one to
one and a half times, and the width of its column among narrow, normal and wide, and SHALL see each change at once. The
choice SHALL be kept on the device and SHALL NOT change other devices. Until a person chooses, articles SHALL look as they
did. At the largest size no text SHALL be cut or overlap, down to 360 px. Where the screen is no wider than the text, only
the size SHALL be offered.

#### Scenario: Larger text

- **WHEN** a person makes the text of an article larger and opens another article, or Read again later on that device
- **THEN** both have the larger text, and the lists and the sidebar are as before

#### Scenario: Wider text

- **WHEN** a person on a computer chooses the wide column with the list beside the article
- **THEN** the article takes more of the window and its lines are longer

#### Scenario: The largest on a phone

- **WHEN** a person reads at the largest size on a 360 px screen
- **THEN** the page does not scroll sideways and every word can be read

### Requirement: Oldest first

A person SHALL turn a list oldest first and back, except Today's. A source and a folder SHALL each remember it, on every
device; any other list SHALL start newest first the next time. The API, MCP and `otr` SHALL list newest first unless asked
for the oldest or for the order remembered, SHALL say which order an answer has, and SHALL set the one remembered.

#### Scenario: A series from its start

- **WHEN** a person turns the list of a source oldest first, reads, and opens it on another device
- **THEN** the list there starts from the oldest unread, and its next pages go on towards the newest

#### Scenario: Another source

- **WHEN** a person turned one source oldest first and opens another one, or the folder it is in
- **THEN** that list is newest first

#### Scenario: A script is not surprised

- **WHEN** a source is remembered oldest first and a script asks for its articles without an order
- **THEN** they are newest first

#### Scenario: Marking all read from the oldest

- **WHEN** a person marks all read in a list turned oldest first that has more articles than were loaded
- **THEN** all of them are read, except those that arrived after the list was read

## MODIFIED Requirements

### Requirement: Lists of what is unread, put off or all

A person SHALL list items of everything they follow, of a folder or of one source, newest first unless they turned the
list (see "Oldest first"), 50 at a time, as unread, put off or all, and SHALL see only items of sources they follow or
items they kept.

#### Scenario: A source not followed

- **WHEN** a person asks for an item that is not kept, of a source they do not follow
- **THEN** the answer is 404

#### Scenario: Unfollowing leaves what was kept

- **WHEN** a person unfollows a source with a kept item
- **THEN** the item is still there to read, and its copy in the memory
