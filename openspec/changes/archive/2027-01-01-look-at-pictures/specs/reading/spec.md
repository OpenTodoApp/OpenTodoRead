## ADDED Requirements

### Requirement: Looking at a picture

Pressing a picture of an article, or Enter on it, SHALL show it alone over everything, as large as the window allows, with its caption and, when the page
linked it elsewhere, a way there. From it a person SHALL be able to go to the next and the previous one, bring it closer and move it, with
the keyboard, the mouse and the fingers, and close it with Escape, a button, a swipe up or down, or a press beside it. Closing SHALL go back to the text, at the
picture last seen. Small signs among the words SHALL stay what they are.

#### Scenario: Through the pictures

- **WHEN** a person opens the second of five pictures and presses the right arrow twice
- **THEN** they see the fourth, with its caption and "4 / 5", and closing it the text is at the fourth

#### Scenario: Closer on a phone

- **WHEN** a person taps a picture twice, or spreads two fingers on it
- **THEN** it grows around that point, and one finger moves it without leaving it

### Requirement: The pictures a page offers

Read SHALL take the best size a page offers for a screen, up to 2400 pixels, and the larger copy a picture links to when it is looked at. A group of pictures that its
page calls a gallery SHALL be a grid, each with its caption. A picture that does not come SHALL say its description quietly, or
nothing when it has none.

#### Scenario: A gallery

- **WHEN** an article has a gallery of twelve pictures
- **THEN** they stand side by side, two in a row on a phone, and each opens large

#### Scenario: A picture that does not come

- **WHEN** the site no longer has a picture
- **THEN** its description is in a small quiet box, which is not a link to look at
