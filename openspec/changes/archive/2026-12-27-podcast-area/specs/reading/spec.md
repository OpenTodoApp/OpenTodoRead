## MODIFIED Requirements

### Requirement: What was left halfway

Today SHALL offer, in one line, the last article a person started in the last two weeks and left before its end, and SHALL let it go when told to. What was put off, or said to be read, SHALL not be there. The API, MCP and `otr` SHALL
list what was left halfway, episodes too, which in the app are in the podcasts' place.

#### Scenario: Going on

- **WHEN** a person left an article halfway yesterday and chooses its line on Today
- **THEN** it opens where it was left

#### Scenario: Letting go

- **WHEN** a person lets go of an article left halfway
- **THEN** its line leaves, and the article starts from its top the next time

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks for what was left halfway
- **THEN** the answer is 401

### Requirement: The keys

Each key SHALL be declared once, and what shows the keys SHALL read them there. In a list the down and up arrows SHALL
move as `j` and `k` do; in an article they SHALL scroll it. `g` followed within a moment by `t`, `h`, `l`, `m`, `e` or
`s` SHALL go to Today, the podcasts, the library, what is kept, Explore or the settings, from any screen. `?` SHALL open the list of
all the keys, those of the screen the person is on first. A key SHALL do nothing of its own while the person writes in
a field, while a dialog is open, when it is held with a key that gives it another use, or when the control under the
keyboard uses it.

#### Scenario: To a place

- **WHEN** a person reading an article presses g and then s
- **THEN** the settings open, and the article is not kept

#### Scenario: A letter that leads nowhere

- **WHEN** a person on a row of a list presses g and then x
- **THEN** nothing happens, and the article is not skipped

#### Scenario: The arrows

- **WHEN** a person presses the down arrow in a list, and then in an article
- **THEN** the list moves to the next row, and the article scrolls

#### Scenario: All the keys

- **WHEN** a person reading an article presses ?
- **THEN** a dialog shows every key, those of an article first, and Escape closes it
