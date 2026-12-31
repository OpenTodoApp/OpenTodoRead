# reader-look Specification

## Purpose
How the reader looks: the list and the article in large type, as the maintainer chose ("Quiete").

## Requirements

### Requirement: Two quiet columns

The reader SHALL show the list beside the sidebar on a wide screen, and an open article in its place, or beside it when
the person chose so.
The places, what is pinned and the settings SHALL be in the sidebar, and all the others in Explore (see `shell`). On a narrow screen the
list SHALL fill it, and an open article SHALL replace the list until the person goes back.

#### Scenario: Choosing a source

- **WHEN** a person chooses a source pinned in the sidebar
- **THEN** the list shows that source's unread articles

#### Scenario: Reading on a phone

- **WHEN** a person opens an article on a 390 px screen
- **THEN** the article fills the screen with a way back to the list

### Requirement: Pills

On a narrow screen a row of pills above the list SHALL switch between unread, all and later, and list what is
talked about when the AI reads articles for it. On a wide screen the sidebar holds the same places, and the pills SHALL show above
the list of one source or one folder.

#### Scenario: What is talked about

- **WHEN** a person chooses the pill of an organisation
- **THEN** the list shows the articles about it

#### Scenario: What was read of a source, on a computer

- **WHEN** a person opens a source on a computer and chooses "All"
- **THEN** the list shows the source's articles, read and unread

### Requirement: The reader in the workbench

Each piece of the reader SHALL have a story, checked for accessibility and against a visual baseline.

#### Scenario: A changed card

- **WHEN** a pull request changes how an article card looks
- **THEN** the visual check fails until its new baselines are committed

### Requirement: Arranging the columns

On a wide screen the list and an open article SHALL have the window one at a time, until the person asks for both in
the menu at the top of the list, with a button of the article, or with `]`. Side by side, they SHALL be able to change how the list and the article share the room by dragging the edge
between them, with the keyboard or with a click. Neither SHALL get narrower than 22 rem, and in a narrower window the
columns SHALL fit without forgetting the width chosen. The
choice SHALL be kept on the device, and SHALL not change the reader on a narrow screen.

#### Scenario: More room for the list

- **WHEN** a person drags the edge between the list and the article to the right
- **THEN** the list is wider, the article narrower, and both are so when they open Read again on that device

#### Scenario: A smaller window

- **WHEN** a person who chose a wide article makes the window 1024 px wide, and then large again
- **THEN** nothing overflows in the small window, and the article is as wide as chosen in the large one

#### Scenario: Only the article

- **WHEN** a person who chose nothing opens an article from a list
- **THEN** the article has the whole window, and going back shows the list where it was

### Requirement: A list as cards

Any list SHALL be able to show its articles as cards — each with a large picture, or the first words of an article without one, and its date, in as many columns as the list's own width holds and one on a phone — and back as rows, with a choice in the menu at the top of the list that says whether cards are on. Lists SHALL start as rows, and the choice SHALL be kept on the device. A card SHALL do what a row does: open the article, be marked while it is open, decide (Later, a collection, skip, a thumb) from its sheet or its swipe, fold away, and be moved by the keyboard. More, the pause of the five and an empty list SHALL stay as they are. Today and Explore SHALL not change.

#### Scenario: A folder as cards

- **WHEN** a person chooses the cards in the menu at the top of a source's list
- **THEN** its articles are cards in a grid, the menu says cards are on, and choosing it again gives the rows

#### Scenario: An article open beside the cards

- **WHEN** an article is open beside the list and leaves it room for one column
- **THEN** the cards are in one column, and the open one is raised as an open row is

#### Scenario: Kept on the device

- **WHEN** a person who chose cards opens Read again on that device
- **THEN** the lists are cards, and another device still shows rows

#### Scenario: Deciding from a card

- **WHEN** a person opens a card's dots and chooses Skip
- **THEN** the article is marked read without being opened, and its card folds away

#### Scenario: The keys on a card

- **WHEN** a person moves with `j` and `k` in a list of cards
- **THEN** the card the keys are on is outlined, and `Enter` opens it

### Requirement: One line for each article

On a computer a list and the library SHALL be able to show one line for each article: its title, its source, how long it takes, its day when
that does not stand over it, and every decision, always in sight. The menu at the top SHALL turn it on and off, and the device SHALL
remember it, for the lists and for the library apart. The library SHALL start so on a computer, and the lists as rows. A phone SHALL always
show rows or cards.

#### Scenario: Many at a glance

- **WHEN** a person opens the library on a screen of 1280 by 800
- **THEN** at least twelve articles are in sight, each with its decisions

#### Scenario: Beside an open article

- **WHEN** an article is open beside such a list
- **THEN** each row takes two lines, and its title and decisions are whole
