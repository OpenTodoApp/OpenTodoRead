## MODIFIED Requirements

### Requirement: Two quiet columns

The reader SHALL show the list beside the sidebar on a wide screen, and an open article in its place, or beside it when
the person chose so.
Sources, folders, labels, adding a source and the settings SHALL be in the sidebar (see `shell`). On a narrow screen the
list SHALL fill it, and an open article SHALL replace the list until the person goes back.

#### Scenario: Choosing a source

- **WHEN** a person chooses a source in the sidebar
- **THEN** the list shows that source's unread articles

#### Scenario: Reading on a phone

- **WHEN** a person opens an article on a 390 px screen
- **THEN** the article fills the screen with a way back to the list

### Requirement: Arranging the columns

On a wide screen the list and an open article SHALL have the window one at a time, until the person asks for both with a
button at the top of the list or of the article, or `]`. Side by side, they SHALL be able to change how the list and the article share the room by dragging the edge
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
