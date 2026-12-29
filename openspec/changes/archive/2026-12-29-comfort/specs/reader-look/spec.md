## MODIFIED Requirements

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
