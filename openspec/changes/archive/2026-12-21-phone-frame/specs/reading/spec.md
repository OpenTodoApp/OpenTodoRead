## MODIFIED Requirements

### Requirement: One layout for a phone and a computer

At 1280 px sources, list and article SHALL be side by side; below 1024 px the list SHALL be shown with the places in
the tab bar and the rest in a drawer the logo opens, and an article SHALL replace the list with a Back button. On a
phone at most two rows of chrome SHALL come before the first article. The article's actions SHALL sit in a bar at the
bottom with their words (Keep, Highlight, Later, Next), a line at the top SHALL say how far the article is read, and
a swipe from the left edge SHALL go back.

#### Scenario: A phone

- **WHEN** a person opens an article at 390 px and selects Back
- **THEN** the list is shown again where it was

#### Scenario: Back from the edge

- **WHEN** a person on a phone swipes from the left edge of an article to the right
- **THEN** the list is shown again where it was

#### Scenario: Next

- **WHEN** a person reading one of the five taps Next
- **THEN** the next of the five that is not read opens

## ADDED Requirements

### Requirement: Swiping the five

On a touch screen each of the five SHALL swipe as the list's rows do: right puts it off for later, left skips it,
with the word of what will happen under the finger, a tick when it is far enough, and the undo note after.

#### Scenario: Later by a swipe

- **WHEN** a person swipes one of the five to the right past the mark
- **THEN** it is put off for later and the note offers to undo it
