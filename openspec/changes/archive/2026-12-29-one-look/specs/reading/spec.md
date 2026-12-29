## MODIFIED Requirements

### Requirement: The size and width of an article's text

Above an article, and above something kept, a person SHALL choose the size of its text among four, from the usual one to
one and a half times, the space between its lines among tight,
normal and airy, the width of its column among narrow, normal and wide, and its typeface among the device's own, Literata, Inter
and Atkinson Hyperlegible, and SHALL see each change at once. The
choice SHALL be kept on the device and SHALL NOT change other devices. Until a person chooses, articles SHALL look as they
did. At the largest size no text SHALL be cut or overlap, down to 360 px. Where the screen is no wider than the text, the width
SHALL not be offered. The typefaces SHALL come from the person's own server, and only once chosen. The titles of the app SHALL be in the
typeface chosen.

#### Scenario: Larger text

- **WHEN** a person makes the text of an article larger and opens another article, or Read again later on that device
- **THEN** both have the larger text, and the lists and the sidebar are as before

#### Scenario: Wider text

- **WHEN** a person on a computer chooses the wide column with the list beside the article
- **THEN** the article takes more of the window and its lines are longer

#### Scenario: Another typeface

- **WHEN** a person chooses Literata and airy lines on a phone, and opens another article
- **THEN** it is in Literata with more space between its lines, and nothing was asked of another server

#### Scenario: The largest on a phone

- **WHEN** a person reads at the largest size on a 360 px screen
- **THEN** the page does not scroll sideways and every word can be read

### Requirement: Today begins and ends

Today SHALL be a page and not a list: the date and a greeting, the first article still to read large, with its picture
when it has one, its first words and the way in, the others of the five small, and an end that says so. It SHALL show no
count of what is unread and no progress. At its end it SHALL offer five more when there are any, the rest, and why
these. An article that was read SHALL stay, quieter, and the next one SHALL be the large one. The end SHALL come last while something is left to read, and first once nothing is. On a day
with fewer than five, Today SHALL go on with what the person has under To read, as many as are missing, under its own name, and never with what is kept. The words of
a sponsor at the start of an article SHALL not be shown as its first words. The API, MCP and `otr` SHALL give what waits too.

#### Scenario: Opening Read

- **WHEN** a person opens Read with five articles chosen
- **THEN** they see a greeting, one article large and four small, and "That's all for today." after them

#### Scenario: Back from an article

- **WHEN** a person reads the large article and goes back
- **THEN** the next one still to read is the large one, and the one read is among the others, marked read

#### Scenario: A day that brought little

- **WHEN** one article is chosen for today and the person has two under To read
- **THEN** the chosen one is large, the two are under "To read", and the end comes after them

#### Scenario: Nothing left

- **WHEN** the person has read all of today's articles and has nothing under To read
- **THEN** "That's all for today." comes first, and what was read is under it, quieter

#### Scenario: A picture that does not come

- **WHEN** the picture of an article cannot be loaded
- **THEN** the article is shown with its words alone

### Requirement: The library

The app SHALL have one place for every article, at `/library`: Recent (all the person did something with), To read (put
off, or started), Read, Kept (see "Where the memory opens") and Never opened, skipped or not. The first three SHALL be
grouped by the day the person last touched each article, the last touched first, and Never opened by the day it was published, with older ones
a page at a time. What a rule did or was marked read with many others SHALL not count as touched. One field SHALL search
every article, whatever its state, and what is kept, and each result SHALL say where it is. On a phone Recent, To read and Kept SHALL be in view and
the others behind one button, and each row SHALL show its state as an icon with its name for a screen reader. The library SHALL count nothing. An empty list SHALL say what arrives in it. The API, MCP
and `otr` SHALL give the same lists.

#### Scenario: The article of the other day

- **WHEN** a person looks for an article they opened on Wednesday and did not keep
- **THEN** it is in the library under that day, read or not

#### Scenario: The parts on a phone

- **WHEN** a person on a phone looks for what they never opened
- **THEN** the button after the first three parts lists it by name, and choosing it shows it

#### Scenario: Searching what was read

- **WHEN** a person searches a word of an article they read, and of one they skipped
- **THEN** both are found, and each says where it is

#### Scenario: Marked with all the others

- **WHEN** a person marks a folder of 200 articles as read
- **THEN** none of them is among the recent ones because of it, and those never opened are under Never opened

#### Scenario: Nothing touched yet

- **WHEN** a person who has opened nothing opens the library
- **THEN** it says that what they open, put off or keep will be there

#### Scenario: A list that is not one

- **WHEN** a script asks for a list that does not exist
- **THEN** the answer is 400

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks for the recent articles
- **THEN** the answer is 401
