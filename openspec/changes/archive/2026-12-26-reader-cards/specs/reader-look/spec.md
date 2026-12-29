## ADDED Requirements

### Requirement: A list as cards

Any list SHALL be able to show its articles as cards — the picture cards of Today and Explore, each with its date, in as many columns as the list's own width holds and one on a phone — and back as rows, with a toggle at the top of the list that says whether cards are on. Lists SHALL start as rows, and the choice SHALL be kept on the device. A card SHALL do what a row does: open the article, be marked while it is open, decide (Later, a collection, skip, a thumb) from its sheet or its swipe, fold away, and be moved by the keyboard. More, the pause of the five and an empty list SHALL stay as they are. Today and Explore SHALL not change.

#### Scenario: A folder as cards

- **WHEN** a person presses the cards toggle at the top of a source's list
- **THEN** its articles are cards in a grid, the toggle says cards are on, and pressing it again gives the rows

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
