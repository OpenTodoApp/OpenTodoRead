## ADDED Requirements

### Requirement: The person's own keys

A person SHALL change the keys of every shortcut but the command bar's, in the settings: add one by pressing it, alone, held with Ctrl, Alt or
Shift, or as `g` and a key after it; take one away; have up to four for one shortcut, or none. A key SHALL mean one thing where it works: given to a shortcut, it SHALL
leave the one that had it, and the app SHALL say so. One button SHALL give the arrows to everything beside the letters, and one SHALL go back to the
first keys. The list of the keys and the names over the buttons SHALL show the person's own. They SHALL be the same on every device.

#### Scenario: A key that was taken

- **WHEN** a person gives `x` to the search, and `x` skipped an article
- **THEN** `x` searches, skipping has no key, and the app says it

#### Scenario: Arrows for everything

- **WHEN** a person who chose the arrows presses the down and then the left arrow in an article
- **THEN** the next article opens, and then the list is back

### Requirement: Marking and going on

A person SHALL mark the article they are on as read, or leave it unread, and go to the next with one key, in a list and in an article. They SHALL be
able to turn off that the end of an article marks it read: then only they SHALL mark it.

#### Scenario: Left unread

- **WHEN** a person in an article that is read presses the key that leaves it unread and goes on
- **THEN** it is unread, and the next article is open

### Requirement: What a list shows is remembered

The list of a source or of a folder SHALL show what is unread, all, or only what is read, as the person chose for it the last time, on every
device; also through the API, over MCP and with `otr`.

#### Scenario: Only what was read

- **WHEN** a person chooses Read above the list of a source, and opens that source another day
- **THEN** the list has the articles they read of it

### Requirement: The whole text at hand

Above an article whose whole text can be read from its page there SHALL be a button for it on a computer, pressed while the whole text is
shown, and the same action in the sheet of the other actions; a key SHALL do the same. Pressed again it SHALL go back to the feed's text.

#### Scenario: There and back

- **WHEN** a person presses `f` in an article its feed cuts, and `f` again
- **THEN** the whole text is shown, and then the feed's
