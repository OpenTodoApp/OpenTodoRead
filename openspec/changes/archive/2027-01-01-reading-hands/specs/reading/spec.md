## ADDED Requirements

### Requirement: Highlighting from the keyboard

In a text that can be highlighted, keys SHALL go to the next and the previous paragraph, highlight the one at hand, and write a note on it. What is at
hand SHALL be marked beside the text and given to what reads the screen, and start from the first paragraph in view. The key that highlights SHALL take the
highlight away when the paragraph has it. With words selected these keys SHALL be for the words. Escape SHALL leave what is open over the text, then the
paragraph, and only then the article.

#### Scenario: A paragraph

- **WHEN** a person presses the key to highlight, and again
- **THEN** the first paragraph in view is marked as at hand, and then it is highlighted, as if it had been selected

#### Scenario: Going to a place

- **WHEN** a person reading an article presses g and then h
- **THEN** the podcasts open, and nothing is highlighted

### Requirement: On to the next article

Where an article offers the next one at its end, pulling the page up past the end with a finger and letting go SHALL open it, and so SHALL the key that reads
on, pressed at the very end and not held. While pulling, a mark SHALL say when letting go opens it. The text of the next SHALL be read ahead, which SHALL
not count as opening it.

#### Scenario: Pulled a little

- **WHEN** a person pulls a little past the end and lets go
- **THEN** the article stays

#### Scenario: Nothing next

- **WHEN** an article offers no other at its end
- **THEN** pulling and the key do nothing

### Requirement: How long a text takes

The minutes of an article SHALL be counted from the words a person reads in it, and not from its markup or the addresses of its links; for Chinese,
Japanese and Korean, from their characters. Lists, filters, rules and statistics SHALL count them in the same way.

#### Scenario: A page full of links

- **WHEN** two articles have the same words, and one of them has hundreds of links
- **THEN** they take the same minutes

## MODIFIED Requirements

### Requirement: The contents of a long text

An article of ten minutes or more with three chapters or more SHALL have its contents among the tools above it: in a menu on a
wide screen, in a sheet on a phone. The chapters SHALL be those an EPUB lists itself, when three or more of them lead to a place in its
text, and the headings of the text otherwise. The contents SHALL show the name of each, those of a part under it, the minutes each takes, and which
one the person is reading. Pressing one SHALL go there. With them, listening SHALL be with the other actions in the sheet. An episode, a
video, and the pages of a PDF SHALL not have them.

Where the article is alone and a margin of the window has room, the contents SHALL be there beside the text in place of the button, taking no room from
it: the first chapters, the parts of the one being read, and the minutes left until the end is in view. After a chapter was gone to, one press
SHALL go back to where the person was.

The names come from a file or a page anyone can write: they SHALL be shown as plain text, at most 120 characters each, 300 of them and
three levels deep, and SHALL lead only to a place in the same text. An entry of a book's list that leads anywhere else SHALL be left out.

#### Scenario: Another chapter

- **WHEN** a person in the second chapter of a book opens the contents and presses the fourth
- **THEN** the second was marked, and the text is at the start of the fourth, below the tools

#### Scenario: A book without headings

- **WHEN** a person opens an EPUB that lists twenty chapters and marks none of them as a heading
- **THEN** its contents are those twenty, and pressing one goes to where the book says it starts

#### Scenario: A book that lists nothing of use

- **WHEN** an EPUB has no list of chapters, or one that leads to pages it does not have, and its text has three headings
- **THEN** its contents are the headings

#### Scenario: A short article

- **WHEN** an article of four minutes has five headings
- **THEN** it has no contents, and listening is above it as before

#### Scenario: A name made to deceive

- **WHEN** a heading of a book holds a link to another site, or thousands of characters
- **THEN** the contents show its words, cut, and pressing them goes to that heading

#### Scenario: A list made to deceive

- **WHEN** the list of a book has an entry that leads to a web site or to a script
- **THEN** that entry is not in the contents

#### Scenario: Beside the text

- **WHEN** a person opens a long article alone in a wide window, and then puts the list beside it
- **THEN** its chapters are in the margin with the one being read marked, and then behind the button

#### Scenario: Back from a chapter

- **WHEN** a person halfway through the second chapter goes to the fifth and then presses the way back
- **THEN** they are at the paragraph they were reading

### Requirement: The person's own keys

A person SHALL change the keys of every shortcut but the command bar's, in the settings: add one by pressing it, alone, held with Ctrl, Alt or
Shift, or as `g` and a key after it; take one away; have up to four for one shortcut, or none. A key SHALL mean one thing where it works: given to a shortcut, it SHALL
leave the one that had it, and the app SHALL say so. One button SHALL give the arrows to everything beside the letters, and one SHALL go back to the
first keys. The list of the keys and the names over the buttons SHALL show the person's own. They SHALL be the same on every device. A key a
person gave to a shortcut SHALL stay with it when the app later has a use of its own for that key.

#### Scenario: A key that was taken

- **WHEN** a person gives `x` to the search, and `x` skipped an article
- **THEN** `x` searches, skipping has no key, and the app says it

#### Scenario: Arrows for everything

- **WHEN** a person who chose the arrows presses the down and then the left arrow in an article
- **THEN** the next article opens, and then the list is back

#### Scenario: A new key of the app

- **WHEN** a person had given `h` to keeping, and a new version uses `h` for highlighting
- **THEN** `h` keeps, and highlighting has no key
