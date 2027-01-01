## ADDED Requirements

### Requirement: Formulas, code and tables

An article SHALL show its formulas drawn, those its page brings as MathML and those it writes in TeX, with what draws them coming from
this server and only when a text has some. A formula that cannot be drawn SHALL stay as it was written. Code SHALL have
colours when its language is known or plain to see, and a way to copy it. A table, a formula or code wider than the page SHALL scroll
sideways by itself, without breaking words and without making the page wider. None of this SHALL change the characters that highlights and the place
where one stopped are counted in.

#### Scenario: A formula written in TeX

- **WHEN** a person opens an article that says "each action $a_t$"
- **THEN** they see the letter a with a small t, and the screen reader reads a formula

#### Scenario: Sums of money

- **WHEN** an article says "from $5 to $10"
- **THEN** it reads so

#### Scenario: A table on a phone

- **WHEN** a person opens a table of six columns on a phone
- **THEN** its words are whole, the table scrolls sideways, and the page does not

### Requirement: A note where its number is

The number of a note SHALL open the note beside it on a computer, also when the pointer stands on it, and at the foot of the screen on a phone. Closing it SHALL leave the
person on the same line. From it they SHALL be able to go to the note in the text, and then back to where they
were. A link to another part of the same article SHALL go there without leaving Read, with the same way back.

#### Scenario: A note read in passing

- **WHEN** a person presses the number of a note, reads it and presses Escape
- **THEN** the text has not moved and the keyboard is on the number

#### Scenario: To the notes and back

- **WHEN** a person goes to the note in the text and then presses "Back to where you were"
- **THEN** they are at the number again

### Requirement: A video inside an article

A YouTube video inside an article SHALL be its still picture, through this server, and SHALL play in its place only once
the person presses it. The player of another site SHALL be a link to it. An article SHALL NOT bring a frame of its own.

#### Scenario: Before pressing

- **WHEN** a person reads past a video without pressing it
- **THEN** their browser sends nothing to YouTube

### Requirement: Texts written from right to left

An article mostly in a script written from right to left SHALL be laid out from the right, with its title, lists, quotes and tables. Its code and
formulas SHALL stay from the left.

#### Scenario: An article in Arabic

- **WHEN** a person opens an Arabic article in an English Read
- **THEN** its title and text start at the right, and the buttons stay where they are
