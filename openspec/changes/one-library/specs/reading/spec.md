## ADDED Requirements

### Requirement: Where an article is

Every article SHALL be in one state: new (never opened), later (put off), started (opened, and neither at its end nor
said to be read), read, or skipped (marked read and never opened). An article SHALL say its state in words in the library
and at the top of its own page, with the day it was read or skipped, on a button that moves it: to read, read, never
opened, and kept or not. Moving it SHALL be undoable for a few seconds. In the library a moved article SHALL stay in its
row with its new words until the person goes elsewhere. The API, MCP and `otr` SHALL say the state and change it.

#### Scenario: Opened and left

- **WHEN** a person opens an article, reads two paragraphs and goes back
- **THEN** it is started, and is under To read in the library

#### Scenario: Opened after it was skipped

- **WHEN** a person opens an article they skipped, or marked read with many others, and goes back
- **THEN** it is started, as one opened for the first time

#### Scenario: Read elsewhere

- **WHEN** a person says that an article they never opened is read
- **THEN** it is read, and not skipped

#### Scenario: Moved in the library

- **WHEN** a person moves an article of To read to Read there
- **THEN** its row stays where it is and says that it was read today, and Undo gives it back its state

#### Scenario: As if never opened

- **WHEN** a person says that a started article was never opened
- **THEN** it is unread, has no place to go on from, and is no longer among the recent ones

#### Scenario: Not a state

- **WHEN** a script gives an article a state that is not one, or a state to an article that is not there
- **THEN** the answer is 400, or 404, and nothing changes

#### Scenario: Signed out

- **WHEN** someone who is not signed in changes the state of an article
- **THEN** the answer is 401

### Requirement: The library

The app SHALL have one place for every article, at `/library`: Recent (all the person did something with), To read (put
off, or started), Read, Kept (see "Where the memory opens") and Never opened, skipped or not. The first three SHALL be
grouped by the day the person last touched each article, the last touched first, and Never opened by the day it was published, with older ones
a page at a time. What a rule did or was marked read with many others SHALL not count as touched. One field SHALL search
every article, whatever its state, and what is kept, and each result SHALL say where it is. The library SHALL count nothing. An empty list SHALL say what arrives in it. The API, MCP
and `otr` SHALL give the same lists.

#### Scenario: The article of the other day

- **WHEN** a person looks for an article they opened on Wednesday and did not keep
- **THEN** it is in the library under that day, read or not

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

## MODIFIED Requirements

### Requirement: Marking

Opening an item SHALL NOT mark it read: the end of its text SHALL, and so SHALL ten seconds on one whose end is in
view from the start, unless it is put off. A person SHALL mark it read or unread, keep it, and mark all read what the list shows up
to its newest item, so that an item that arrives meanwhile stays unread. "Mark all read" SHALL ask first, saying how
many articles it marks, that it reaches beyond those in view, and that it cannot be undone.

#### Scenario: Keyboard

- **WHEN** a person presses j, k, m, s or v
- **THEN** the next or previous item opens, the open one is marked read or unread, kept, or opened at its source

#### Scenario: Mark all read asks first

- **WHEN** a person looking at five of 42 unread articles chooses "Mark all read"
- **THEN** a dialog says that 42 articles will be marked, and nothing is marked unless they say yes

#### Scenario: Left before its end

- **WHEN** a person opens an unread article and goes back before its end
- **THEN** it is still unread, and says that it was started

### Requirement: Reading later

A person SHALL put an article off until a time within a year, or until they have time. Putting it off SHALL make it
unread, also when it was opened before. While put off and unread it SHALL NOT be among the unread, nor be marked read by
"mark all read"; once its time comes it SHALL be among the unread again. Every unread article put off SHALL be listed
under To read in the library until it is read or taken back. What was read SHALL be gone from there when the person
comes to it again. The note after putting one off SHALL lead there.

#### Scenario: Back tonight

- **WHEN** a person puts an article off until 19:00
- **THEN** it leaves the unread and is under To read, and from 19:00 it is among the unread again

#### Scenario: When there is time

- **WHEN** a person puts an article off until they have time
- **THEN** it stays under To read, and not among the unread, until it is read or taken back

#### Scenario: Opened, then put off

- **WHEN** a person opens an article and then puts it off until they have time
- **THEN** it is unread and under To read, and undoing it makes it as it was

#### Scenario: Opened from Later

- **WHEN** a person opens an article they put off, reads half of it and goes back
- **THEN** it is still under To read, started, and leaves it once they reach its end, mark it read or skip it

### Requirement: What a person chose is kept

The reader SHALL keep every article a person chose or opened, whatever else arrives and whether or not they still follow its
source: one they opened, kept, put in a collection themselves (not a rule or the AI), put off until later and have not read, have among today's five,
or sent to OpenTodo and have not done there. Each source SHALL keep its newest 500 articles besides those. A source not
followed SHALL not be fetched, SHALL keep only its chosen articles, and SHALL go once none is left.

#### Scenario: A busy source

- **WHEN** a person puts an article in the collection "Weekend" and its source then brings 500 newer ones
- **THEN** the article is still in "Weekend", and an article no one chose or opened from before them is gone

#### Scenario: Unfollowing a source with a kept article

- **WHEN** a person unfollows a source with a kept article and the server's sweep has run
- **THEN** the article is still in their lists and in the memory, and the source is not fetched again

#### Scenario: Nothing chosen any more

- **WHEN** a source is not followed and no article of it is chosen
- **THEN** the next sweep removes the source and its articles

### Requirement: Lists of what is unread, put off or all

A person SHALL list items of everything they follow, of a folder or of one source, newest first unless they turned the
list (see "Oldest first"), 50 at a time, as unread, put off or all, and SHALL see only items of sources they follow or
items they opened or kept.

#### Scenario: A source not followed

- **WHEN** a person asks for an item they never opened nor kept, of a source they do not follow
- **THEN** the answer is 404

#### Scenario: Unfollowing leaves what was kept

- **WHEN** a person unfollows a source with a kept item
- **THEN** the item is still there to read, and its copy in the memory

### Requirement: One layout for a phone and a computer

At 1280 px the sidebar and the list SHALL be side by side, with the article when the person chose so; below 1024 px the list SHALL be shown with the places in
the tab bar and the rest in a drawer the menu button opens, and an article SHALL replace the list with a Back button. On a
phone at most two rows of chrome SHALL come before the first article. The article's actions SHALL sit in a bar at the
bottom with their words (Keep, Highlight, Later, Read), a line at the top SHALL say how far the article is read, and
a swipe from the left edge SHALL go back. Read SHALL mark the article read and go back to the list; on an article that is
read already it SHALL show so, and pressing it SHALL make it unread and stay.

#### Scenario: A phone

- **WHEN** a person opens an article at 390 px and selects Back
- **THEN** the list is shown again where it was

#### Scenario: Back from the edge

- **WHEN** a person on a phone swipes from the left edge of an article to the right
- **THEN** the list is shown again where it was

#### Scenario: Read from the bar

- **WHEN** a person on a phone opens an article under To read and presses Read
- **THEN** the library is shown again, and the article says that it was read today

#### Scenario: Next

- **WHEN** a person reaches the end of one of the five
- **THEN** the next one still to read is offered there

### Requirement: What was left halfway

Today SHALL offer, in one line, the last thing a person started in the last two weeks and left before its end, an
episode or an article, and SHALL let it go when told to. What was put off, or said to be read, SHALL not be there. The API, MCP and `otr` SHALL
list what was left halfway.

#### Scenario: Going on

- **WHEN** a person stopped an episode halfway yesterday and chooses its line on Today
- **THEN** it is heard from where it was left

#### Scenario: Letting go

- **WHEN** a person lets go of an article left halfway
- **THEN** its line leaves, and the article starts from its top the next time

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks for what was left halfway
- **THEN** the answer is 401
