## ADDED Requirements

### Requirement: Arranging the columns

On a wide screen a person SHALL be able to change how the list and the article share the room by dragging the edge
between them, with the keyboard or with a click. Neither SHALL get narrower than 22 rem, and in a narrower window the
columns SHALL fit without forgetting the width chosen. A button at the top of the list and of the article, and `]`,
SHALL switch to one column at a time: the list alone, and an open article in its place until the person goes back. The
choice SHALL be kept on the device, and SHALL not change the reader on a narrow screen.

#### Scenario: More room for the list

- **WHEN** a person drags the edge between the list and the article to the right
- **THEN** the list is wider, the article narrower, and both are so when they open Read again on that device

#### Scenario: A smaller window

- **WHEN** a person who chose a wide article makes the window 1024 px wide, and then large again
- **THEN** nothing overflows in the small window, and the article is as wide as chosen in the large one

#### Scenario: Only the article

- **WHEN** a person hides the list and opens an article
- **THEN** the article has all the room beside the sidebar, and going back shows the list where it was
