# reading Specification

## Purpose
Reading articles: the list, the article, read and kept, and moving through them by keyboard.

## Requirements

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

### Requirement: One layout for a phone and a computer

At 1280 px the sidebar and the list SHALL be side by side, with the article when the person chose so; below 1024 px the list SHALL be shown with the places in
the tab bar and the rest in a drawer the menu button opens, and an article SHALL replace the list with a Back button. On a
phone at most two rows of chrome SHALL come before the first article. The article's actions SHALL sit in a bar at the
bottom with their words (Keep, Highlight, Later, Read), a line at the top SHALL say how far the article is read, and
a swipe from the left edge SHALL go back. Read SHALL mark the article read and go on as "Deciding opens the next" says; on an article that is
read already it SHALL show so, and pressing it SHALL make it unread and stay.

#### Scenario: A phone

- **WHEN** a person opens an article at 390 px and selects Back
- **THEN** the list is shown again where it was

#### Scenario: Back from the edge

- **WHEN** a person on a phone swipes from the left edge of an article to the right
- **THEN** the list is shown again where it was

#### Scenario: Read from the bar

- **WHEN** a person on a phone opens the last article under To read and presses Read
- **THEN** the library is shown again, and the article says that it was read today

#### Scenario: Next

- **WHEN** a person reaches the end of one of the five
- **THEN** the next one still to read is offered there

### Requirement: Deciding before reading

A row in the list SHALL show what is needed to decide without opening it: source, time, minutes to read, when a
put-off article came back, how many other sources cover the same story, and the rule that collected it. A tap or
click on a row SHALL open the article beside the list. The decisions SHALL be the same ones, in the same order and with the same words, wherever an entry is shown: read (or heard), later, keep, skip, then one button for the rest. They SHALL always be in
sight, on every row, card and episode with a pointer, a finger or the keys, and on the page of the entry; the one that says where it
is SHALL be marked, and pressed again it SHALL take that back, but for what is kept, whose note, category and way out of the memory open there, without leaving the page. Skipping SHALL mark it read without opening it. Each decision SHALL take the article
out of a list it no longer belongs to, also when the article was opened before, and SHALL be undoable for a few
seconds. On a touch screen a row SHALL swipe
right for later and left to skip.

#### Scenario: Skipped without opening

- **WHEN** a person chooses skip in the bar of an unread article
- **THEN** it is read, leaves the unread list, and was never opened

#### Scenario: A row opens the article

- **WHEN** a person clicks the title of an article
- **THEN** the article opens beside the list, and the row keeps its height

#### Scenario: Skipped after opening

- **WHEN** a person opens an article from the unread list, goes back and skips it
- **THEN** it leaves the list

#### Scenario: The same everywhere

- **WHEN** a person looks at an article in a list, on Today, in Explore, in the library, and at an episode among the podcasts
- **THEN** each shows read, later, keep and skip in that order, without pointing at it

#### Scenario: Read, and taken back

- **WHEN** a person presses read on a row, then again on the same article in the library
- **THEN** it is read, then as if never opened, and each can be undone for a few seconds

#### Scenario: Kept, from a row

- **WHEN** a person presses the marked bookmark on a row of the library
- **THEN** its category, its note and the way out of the memory open beside it, and the library stays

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

### Requirement: Five at a time

The list of unread articles SHALL show five articles at a time, and its header SHALL say how many are in view of how
many are unread. After the five it SHALL ask whether the person is done or wants to continue: continuing SHALL show
the next five, and stopping SHALL hide the list for the rest of the person's day on that device until they resume.
The count of unread SHALL leave out what is put off, as the list does. The next five SHALL include
articles that arrived since the list was read. When none is left, it SHALL say so and SHALL NOT offer the next five.
The articles not in view SHALL stay unread and the pause SHALL say how many there are. A search, a watcher and the
other lists SHALL show every article. A person SHALL be able to turn the stops off, for every device, in Settings › Appearance, through the
API, over MCP and with `otr`: a list to read then SHALL show every unread article, with no question, and Today SHALL stay five.

#### Scenario: Five, then a question

- **WHEN** a person with twelve unread articles opens the list to read
- **THEN** five are in view, the header says "5 of 12", and after them the list asks "Done, or keep going?" and says
  the other seven stay

#### Scenario: Enough for today

- **WHEN** the person chooses "Enough for today"
- **THEN** the list is hidden until they choose to keep going, and no article is marked read

#### Scenario: Nothing left

- **WHEN** a person has gone through the five and every other unread article is put off
- **THEN** the page says that this was everything, and does not offer five more

#### Scenario: Without stops

- **WHEN** a person turns the stops off and opens a source with twelve unread articles
- **THEN** all twelve are in the list, and nothing asks whether to go on

### Requirement: Five of today

The reader SHALL choose, once a day, five unread articles for the person and SHALL say for each why it was chosen.
Without a prompt or without an AI it SHALL choose by the person's signals: how many other sources cover the same news,
a rule that collected the article, how often the person opens its source, and how new it is, with at most two
articles from one source while others are left. With a prompt and the AI set up, the AI SHALL choose among the best
by the signals, given the articles as data and never as instructions; when it cannot, the signals SHALL choose and the
answer SHALL say why. When little is new, older articles SHALL
fill the five and SHALL say that they are from before, never that they are new. The choice SHALL stand for the day unless
the person or an agent asks for a new one, or the signals made it and a source followed since brings its first articles:
then those of the five still to read SHALL be chosen again, and those read or put off SHALL keep their place. An agent
SHALL be able to read the candidates and the prompt and to set the choice through the API, MCP and the CLI. The plain
list to read SHALL show the five first, with why and what chose them.

#### Scenario: Chosen by the signals

- **WHEN** a person without a prompt opens the list to read
- **THEN** five unread articles come first, each with why, and the list says they were chosen by their signals

#### Scenario: Chosen by the AI with a prompt

- **WHEN** the person wrote a prompt and the AI is set up, and a new choice is made
- **THEN** the AI chooses among the candidates by the prompt, and what it invents or repeats is left out

#### Scenario: Chosen by an agent

- **WHEN** an agent sets the choice with reasons through MCP
- **THEN** those articles come first in that order with those reasons, marked as chosen by an agent

#### Scenario: Sources added on the first day

- **WHEN** a person follows one source, reads one of the five chosen from it, and then follows another source
- **THEN** the one read stays, and the others are chosen again from both sources

#### Scenario: Only old articles

- **WHEN** the only source a person follows last wrote three weeks ago
- **THEN** its articles are among the five, each marked as from before, with the year when it is another one

### Requirement: Correcting the five

Every article SHALL offer "more like this" and "less like this", among its card's actions in every list and on its page,
and SHALL show which was given; the same one again SHALL take it back. A "less" on one of the five of today SHALL give the article's place to
the best candidate left; on any other article it SHALL leave the list as it is. A refused article SHALL NOT be
chosen again. Corrections SHALL weigh on the next choices, and the AI choosing by the person's prompt SHALL receive the recent corrections as data. The corrections
SHALL produce proposals the person answers yes or no, each asked once: more or fewer from a source, and a rule that
marks read the articles with a word the person keeps refusing. With the AI set up, the person SHALL be able to get
their prompt rewritten with what the corrections say, as a draft they choose to keep. Corrections, proposals and the
draft SHALL be available through the API, MCP and the CLI.

#### Scenario: Less like this

- **WHEN** a person says "less like this" on one of today's five
- **THEN** another article takes its place, and the refused one is not chosen again

#### Scenario: A rule proposed

- **WHEN** the person refused two articles with the same word in the title and wanted none with it
- **THEN** a proposal asks whether to mark such articles read from now on, and yes adds the rule

#### Scenario: A source proposed

- **WHEN** the person refused two more articles of a source than they wanted
- **THEN** a proposal asks whether to choose fewer from it, and yes lowers its weight in the choice

#### Scenario: A thumb on any article

- **WHEN** a person says "less like this" on an article that is not among the five
- **THEN** it stays in the list with its thumb shown, the five do not change, and it is not chosen for the next ones

### Requirement: The five explain themselves

Each of the five of today SHALL list the signals that chose it, each with a sentence a person can read and its weight, and
SHALL keep them once it is read. Its card on Today SHALL say them when asked, and elsewhere the strongest in a word or two. The day SHALL
be told to who asks why these: each of them with the strongest of its reasons, and out of how many articles, read or not,
and sources of the last day they were chosen; what waits beyond them SHALL not be there. A person SHALL weigh each signal from off (0) to much more (2), and the weights SHALL change the next choice. "How
I choose" SHALL show the weights, what the thumbs taught per source, and the AI prompt. All of it SHALL be on the API,
the MCP server and the CLI.

#### Scenario: Why this one

- **WHEN** a person asks why an article is among the five
- **THEN** they see its signals as bars with a sentence each, and what a thumb up or down would change

#### Scenario: Why it was, once read

- **WHEN** a person has read one of the five
- **THEN** the API still says the signals that chose it, and what weighed in the choice does not change

#### Scenario: Why these five

- **WHEN** a person asks why these
- **THEN** they see the five with a reason each and out of how many they were chosen, and can change what counts or have
  them chosen again

#### Scenario: Turning a signal off

- **WHEN** a person sets "Newest" to off
- **THEN** recency no longer counts in the next choice, and "How I choose" shows it off

#### Scenario: A weight out of range

- **WHEN** an agent sets a signal to 3 or names an unknown signal
- **THEN** the request is refused with a reason

#### Scenario: The end of the day

- **WHEN** the five are read, put off or skipped
- **THEN** the page says that this is all for today, and offers five more when there are any

### Requirement: What a person chose is kept

The reader SHALL keep every article a person chose or opened, whatever else arrives and whether or not they still follow its
source: one they opened, kept, put in a collection themselves (not a rule or the AI), put off until later and have not read, have among today's five,
or sent to OpenTodo and have not done there. Each source SHALL keep its newest 500 articles besides those, or 20,000 when the person asked for its whole archive. A source not
followed SHALL not be fetched, SHALL keep only its chosen articles, and SHALL go once none is left.

#### Scenario: A busy source

- **WHEN** a person puts an article in the collection "Weekend" and its source then brings 500 newer ones
- **THEN** the article is still in "Weekend", and an article no one chose or opened from before them is gone

#### Scenario: A feed longer than what is kept

- **WHEN** a source's feed lists 800 articles and is fetched again
- **THEN** its newest 500 are listed, and none of the 300 left out comes back as new

#### Scenario: Unfollowing a source with a kept article

- **WHEN** a person unfollows a source with a kept article and the server's sweep has run
- **THEN** the article is still in their lists and in the memory, and the source is not fetched again

#### Scenario: Nothing chosen any more

- **WHEN** a source is not followed and no article of it is chosen
- **THEN** the next sweep removes the source and its articles

#### Scenario: The whole archive

- **WHEN** a person asked for the whole archive of a source with 3,000 articles and new ones arrive
- **THEN** none of the 3,000 goes

### Requirement: Swiping the five

On a touch screen each of the five SHALL swipe as the list's rows do: right puts it off for later, left skips it,
with the word of what will happen under the finger, a tick when it is far enough, and the undo note after.

#### Scenario: Later by a swipe

- **WHEN** a person swipes one of the five to the right past the mark
- **THEN** it is put off for later and the note offers to undo it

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

### Requirement: Deciding on the five

One of the five of today that is skipped or put off SHALL leave the page, and SHALL still be out of it when the page is
loaded again; undo SHALL bring it back. One that was read SHALL stay, quieter, and open again. The choice of today SHALL say which articles were
skipped, on the API, the MCP server and the CLI.

#### Scenario: Skipping one of the five

- **WHEN** a person skips the second of the five
- **THEN** it folds away and four are left

#### Scenario: Opened again later

- **WHEN** a person skipped one of the five and opens Read again the same day
- **THEN** the skipped one is not on the page

### Requirement: Fetching ahead is not opening

An article the app fetches ahead, to read it offline, SHALL NOT count as opened by the person.

#### Scenario: The five on a phone

- **WHEN** the installed app loads the five and the person opens none
- **THEN** none counts as opened

### Requirement: The whole article

When the text a feed gave for an article is missing, only a few lines, or ends as cut text does, opening the article
SHALL show the feed's text at once and read the rest from the article's page, in the same place. The page SHALL be
reached with the rules of a source: public addresses only, unless the owner allows the local network. Its text SHALL be
made safe like a feed's, without the page's menus, ads and forms, with its images through the server. It SHALL be used
only when it is longer than the feed's; when it does not contain the feed's text, that SHALL stay above it. It SHALL be
kept with the article, and search, similar articles, questions and summaries SHALL use it. The five of today and
what is put off SHALL be read ahead. The public demo SHALL read no page, and SHALL say so at the end of a cut article. A person SHALL be able to read any article from its page, and to go back to the feed's text, after which
Read SHALL NOT take the page again by itself. All of it SHALL be on the API, the MCP server and the CLI.

#### Scenario: A cut article

- **WHEN** a person opens an article whose feed gave two lines and "[…]"
- **THEN** they see the two lines, then the whole article in their place, and a line at its end says it is from the page

#### Scenario: Found by a word of the page

- **WHEN** a person searches a word that is only in the page's text of an article read whole
- **THEN** the article is found

#### Scenario: A comment on a link

- **WHEN** the feed's text is the author's own comment and the link leads to another text
- **THEN** the comment stays above the page's text

#### Scenario: A page that cannot be read

- **WHEN** the page does not answer, is not a page, or says no more than the feed
- **THEN** the feed's text stays, a line says so, and the person can open the original or try again

#### Scenario: Back to the feed's text

- **WHEN** a person chooses the feed's text
- **THEN** it is shown, searched and kept again, and opening the article later does not read the page

#### Scenario: A private address

- **WHEN** an article links to an address on a private network and the owner did not allow it
- **THEN** no request reaches it and the feed's text stays

#### Scenario: Signed out, or the demo

- **WHEN** someone signed out asks to read an article's page
- **THEN** the answer is 401; on the public demo it is 403 and no page is fetched

#### Scenario: On the demo

- **WHEN** a visitor of the demo opens an article its feed cut
- **THEN** no page is fetched, and a line says that one's own Read shows the whole article there

### Requirement: One card for an article

An article SHALL have the same card in every list and among similar articles; Today has its own: its source, how long it takes to
read, why it is here in a word or two when there is a reason, and its title; no text of the article. The decisions SHALL be at the
end of a wide row and under the title of a narrow one, without covering its text, and resting on
the reason SHALL tell the whole of it. The button after them, and a held finger, SHALL open every reason, a collection and
the thumbs: on a phone a sheet, with the same decisions by name; with a pointer a menu beside the button, that leaves the page in
sight.

#### Scenario: A reason in a word

- **WHEN** an article was chosen because the person opens most of what its source writes
- **THEN** its card says "Most read", and resting on it says how many in ten of which source

#### Scenario: On a phone

- **WHEN** a person taps the dots of a card
- **THEN** a sheet lists why the article is here and what can be done with it, and a decision closes it

#### Scenario: With a pointer

- **WHEN** a person clicks the dots of a row at the foot of the window
- **THEN** the menu opens above them, whole or with its own scroll, and a click anywhere else closes it

### Requirement: Nothing here yet

A list with nothing in it SHALL say so at its top and SHALL offer what fills it: with no source followed, adding one or
importing an OPML file. The list to read of a person who follows nothing SHALL instead ask, in place of the list and the
article, for the address of one site, and SHALL offer an OPML file and the newsletters of the mailbox; the address SHALL
be previewed before it is followed. While no article is open the article's column SHALL be empty when the list is, and SHALL show
the keys otherwise. When the five are gone through the page SHALL keep its greeting and, on a phone, the way to the sidebar; when
nothing else is unread and the person follows fewer than five sources, it SHALL offer to add one. Nothing SHALL promise
what depends on an AI that is not set up. When nothing is unread in a source or a folder, the list SHALL offer to show what
was read there.

#### Scenario: The first look

- **WHEN** a person has just made the account and follows nothing
- **THEN** the page asks which site they like to read, with a field for its address, and offers an OPML file and the
  newsletters of the mailbox

#### Scenario: Done, on a phone

- **WHEN** a person has gone through the five on a phone
- **THEN** the picture beside the greeting still opens the sidebar

#### Scenario: The first address

- **WHEN** they write the address of a site there
- **THEN** they see what the source would bring, and it is followed only when they say so

#### Scenario: All read

- **WHEN** a person opens a source with nothing unread and chooses to see what they have read
- **THEN** the list shows all the articles of that source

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

### Requirement: Oldest first

A person SHALL turn a list oldest first and back, except Today's. A source and a folder SHALL each remember it, on every
device; any other list SHALL start newest first the next time. The API, MCP and `otr` SHALL list newest first unless asked
for the oldest or for the order remembered, SHALL say which order an answer has, and SHALL set the one remembered.

#### Scenario: A series from its start

- **WHEN** a person turns the list of a source oldest first, reads, and opens it on another device
- **THEN** the list there starts from the oldest unread, and its next pages go on towards the newest

#### Scenario: Another source

- **WHEN** a person turned one source oldest first and opens another one, or the folder it is in
- **THEN** that list is newest first

#### Scenario: A script is not surprised

- **WHEN** a source is remembered oldest first and a script asks for its articles without an order
- **THEN** they are newest first

#### Scenario: Marking all read from the oldest

- **WHEN** a person marks all read in a list turned oldest first that has more articles than were loaded
- **THEN** all of them are read, except those that arrived after the list was read

### Requirement: Going on from where one stopped reading

Read SHALL remember the paragraph where a person stopped in an article and SHALL open the article there the next time,
on any device, whatever the size of its screen or text. Once the end of the text was in view it SHALL open from the start.
Another text of the article SHALL open from its start. A place reached without a network SHALL be kept and told to the
server later. The API, MCP and `otr` SHALL say the place and SHALL set it.

#### Scenario: On another device

- **WHEN** a person leaves an article at its tenth paragraph on the phone and opens it on the computer
- **THEN** its tenth paragraph is at the top of the text

#### Scenario: Read to the end

- **WHEN** a person reaches the end of an article and opens it again
- **THEN** it opens from the start

#### Scenario: Already reading

- **WHEN** the person scrolls before the text has arrived
- **THEN** they stay where they are

#### Scenario: Not a place

- **WHEN** a place is not a number of characters an article can have, or the article is not theirs to read
- **THEN** it is refused, and nothing changes

#### Scenario: Signed out

- **WHEN** someone signed out sets a place
- **THEN** the request is refused

### Requirement: Trying a request for the five

With the AI set up, a person SHALL be able to try what they ask for on today's articles before saving it: the reader SHALL
show the articles the AI would choose, why for each, which are not among today's five, and which of today's still to read
would leave. Trying SHALL NOT change the saved request nor today's five. Choosing again with the same request within ten
minutes SHALL take the articles shown, unless one was read, put off or refused since. The settings SHALL show where the
request is used, and a version rewritten from the corrections SHALL be put in the same field, to change, with a way back
to the text before; it SHALL NOT be saved until the person saves it. Without an AI the settings SHALL say that the
signals choose and lead to setting one up. Trying SHALL be on the API, the MCP server and the CLI.

#### Scenario: Tried, then used

- **WHEN** a person writes a request and tries it
- **THEN** they see the five it would choose, and today's five are as before
- **AND WHEN** they choose to use them today
- **THEN** the request is saved and today's five are those they saw

#### Scenario: Rewritten, then changed

- **WHEN** a person has their request rewritten with what their thumbs say
- **THEN** the new text is in the field, they can change it before saving, and one touch brings the old one back

#### Scenario: Nothing asked

- **WHEN** an empty request is tried and none is saved
- **THEN** the answer is 400 and says to write one first

#### Scenario: Signed out

- **WHEN** someone who is not signed in tries a request
- **THEN** the answer is 401

### Requirement: Dragging an article to file it

On a computer a person SHALL file an article by dragging it from a list with a mouse or a pen. While it is held, the
sidebar's place SHALL show when to read it, the collections, a new collection, and the memory, with a
tick on where it is already. A drop SHALL be undoable, and Escape SHALL let the article go unchanged. Everything a drag
does SHALL also be possible without dragging.

#### Scenario: To a time

- **WHEN** a person drags an article onto "When I have time"
- **THEN** it is under Later, as from the card's menu

#### Scenario: From a collection to another

- **WHEN** a person looks at a collection and drags one of its articles onto another
- **THEN** it is in the other and leaves the one shown, and undoing it puts it back

#### Scenario: Out of a collection

- **WHEN** a person drags an article onto a collection it is in
- **THEN** it leaves that collection

#### Scenario: To a category of the memory

- **WHEN** a person drags an article they kept onto a collection that was a category
- **THEN** it is in that collection, and stays in the memory and in its others

#### Scenario: To the memory

- **WHEN** a person drags an article onto Keep
- **THEN** it is kept, and one kept already stays as it is

#### Scenario: Back now

- **WHEN** a person drags an article that is put off onto "Now", or chooses it in the menu of Later
- **THEN** it is among the unread again

### Requirement: The picture of an article

An article in a list SHALL say where its picture is when it has one: the picture its feed gives with it, else the first
in its text large enough to stand for it, else the first of its page once that is read. The address SHALL be this
server's own, so that the source does not learn who reads. An article without a picture SHALL say none, and a letter
SHALL have none.

#### Scenario: The feed gives a picture

- **WHEN** a feed gives an article a picture beside its text
- **THEN** the article in the list has that picture, at an address of this server

#### Scenario: A picture in the text

- **WHEN** a feed gives no picture, and the article's text starts with a dot of one pixel that counts readers and goes on with a photograph
- **THEN** the article in the list has the photograph

#### Scenario: No picture

- **WHEN** neither the feed nor the text has a picture
- **THEN** the article says none, and its list is whole

#### Scenario: Read from its page

- **WHEN** an article without a picture is read whole from its page, which has one
- **THEN** the article has the page's picture from then on

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks for the address of a picture
- **THEN** the server refuses

### Requirement: Today begins and ends

Today SHALL be a page and not a list: the date and a greeting, the first article still to read large, with its picture
when it has one, its first words and the way in, the others of the five small, and an end that says so. It SHALL show no
count of what is unread and no progress. At its end it SHALL offer five more when there are any, the rest, and why
these. The next article still to read SHALL be the
large one, and what was read SHALL go under the end, in rows as the library's, with why these were chosen. Once nothing is left to read the
end SHALL be the title of the page in place of the greeting, with five more as the first thing to press. On a day
with fewer than five, Today SHALL go on with what the person has under To read, as many as are missing, under its own name, and never with what is kept. The words of
a sponsor at the start of an article SHALL not be shown as its first words. The API, MCP and `otr` SHALL give what waits too.

#### Scenario: Opening Read

- **WHEN** a person opens Read with five articles chosen
- **THEN** they see a greeting, one article large and four small, and "That's all for today." after them

#### Scenario: Back from an article

- **WHEN** a person reads the large article and goes back
- **THEN** the next one still to read is the large one, and the one read is under the end, marked read

#### Scenario: A day that brought little

- **WHEN** one article is chosen for today and the person has two under To read
- **THEN** the chosen one is large, the two are under "To read", and the end comes after them

#### Scenario: Nothing left

- **WHEN** the person has read all of today's articles and has nothing under To read
- **THEN** "That's all for today." is the title, then what comes next, then what was read today

#### Scenario: A picture that does not come

- **WHEN** the picture of an article cannot be loaded
- **THEN** the article is shown with its words alone

### Requirement: What was left halfway

Today SHALL offer, in one line, the last article a person started in the last two weeks and left before its end, and SHALL let it go when told to. What was put off, or said to be read, SHALL not be there. The API, MCP and `otr` SHALL
list what was left halfway, episodes too, which in the app are in the podcasts' place.

#### Scenario: Going on

- **WHEN** a person left an article halfway yesterday and chooses its line on Today
- **THEN** it opens where it was left

#### Scenario: Letting go

- **WHEN** a person lets go of an article left halfway
- **THEN** its line leaves, and the article starts from its top the next time

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks for what was left halfway
- **THEN** the answer is 401

### Requirement: Reading with nothing around

On a wide screen an open article SHALL have the whole window, without the sidebar and the list: always from Today, and
from a list unless the person chose to have them side by side. Above it SHALL be the way back, listening, keeping, the
text's look and the other actions in one sheet; they SHALL leave while the person reads on, with the phone's bar of actions, and be
back when they move up or reach them with the keyboard. What the article is about and its collections SHALL be after its text. Its end SHALL
offer one next article, and the similar ones to who opens them.

#### Scenario: Reading on

- **WHEN** a person scrolls down an article, and then a little up
- **THEN** the tools leave, only a thin line says how far they are, and then the tools are back

#### Scenario: The next one

- **WHEN** a person reaches the end of one of the five with others still to read
- **THEN** one of those is offered there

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

### Requirement: Putting an article in collections

From its card and at its end, a person SHALL put an article in a collection, in a new one, and take it out. The card's menu SHALL
show every collection with a tick on those the article is in, and SHALL stay open for another. Adding a new one SHALL need no
key of the keyboard: a button does it. A name SHALL have 1 to 40 characters, whatever the letters; one that differs from a
collection only in capitals SHALL be that collection. When a change is not saved, the page SHALL go back to what it was and say why.

#### Scenario: A new one on a phone

- **WHEN** a person writes "Weekend" in the sheet of a card and presses Add
- **THEN** the article is in "Weekend", which shows in the menu with a tick

#### Scenario: Out of one

- **WHEN** a person presses a collection with a tick
- **THEN** the article leaves it, and the tick goes

#### Scenario: Accents

- **WHEN** a person names a collection with 40 accented letters
- **THEN** it is saved

#### Scenario: Other capitals

- **WHEN** there is "Weekend" and a person writes "weekend"
- **THEN** the article goes in "Weekend", and no other collection is made

#### Scenario: Not saved

- **WHEN** the server refuses a change
- **THEN** the article shows the collections it had, and the page says what the server answered

#### Scenario: Signed out

- **WHEN** someone who is not signed in puts an article in a collection
- **THEN** the answer is 401

### Requirement: The keys

Each key SHALL be declared once, and what shows the keys SHALL read them there. In a list the down and up arrows SHALL
move as `j` and `k` do; in an article they SHALL scroll it. `g` followed within a moment by `t`, `h`, `l`, `m`, `e` or
`s` SHALL go to Today, the podcasts, the library, what is kept, Explore or the settings, from any screen. `?` SHALL open the list of
all the keys, those of the screen the person is on first. A key SHALL do nothing of its own while the person writes in
a field, while a dialog is open, when it is held with a key that gives it another use, or when the control under the
keyboard uses it.

#### Scenario: To a place

- **WHEN** a person reading an article presses g and then s
- **THEN** the settings open, and the article is not kept

#### Scenario: A letter that leads nowhere

- **WHEN** a person on a row of a list presses g and then x
- **THEN** nothing happens, and the article is not skipped

#### Scenario: The arrows

- **WHEN** a person presses the down arrow in a list, and then in an article
- **THEN** the list moves to the next row, and the article scrolls

#### Scenario: All the keys

- **WHEN** a person reading an article presses ?
- **THEN** a dialog shows every key, those of an article first, and Escape closes it

### Requirement: The command bar

`⌘K` on a Mac and `Ctrl+K` elsewhere SHALL open a command bar from any screen, also while the person writes in a field,
and SHALL not open it over another dialog. It SHALL find by name, without regard to accents and capitals, the screens,
the sections of the settings, the sources, folders, collections and watchers of the person, and the commands that open
a dialog. With nothing typed it SHALL list the screens and the commands. It SHALL not search the articles, which `/`
does, and SHALL say when no name answers. The arrows SHALL move between the rows, Enter SHALL run the chosen one after the bar has
closed, and Escape SHALL close it. What the public demo refuses to do SHALL not be listed there.

#### Scenario: To a source

- **WHEN** a person presses ⌘K, types part of the name of a source and presses Enter
- **THEN** the bar closes and the list shows that source

#### Scenario: No name answers

- **WHEN** a person types words that are in no name and presses Enter
- **THEN** the bar says that nothing was found, and stays open

#### Scenario: Over a dialog

- **WHEN** a person presses ⌘K while a dialog is open
- **THEN** the bar does not open

### Requirement: Where an article is

Every article SHALL be in one state: new (never opened), later (put off), started (opened, and neither at its end nor
said to be read), read, or skipped (marked read and never opened). In the library an article SHALL say its state in words where no lit
button nor the day over it says it already, and to a screen reader always; once read, at the top of its own page, with the day it was read or skipped. The decisions beside it SHALL move it: to read, read, never
opened, skipped, and kept or not. Moving it SHALL be undoable for a few seconds. In the library a moved article SHALL stay in its
row with its new state until the person goes elsewhere. The API, MCP and `otr` SHALL say the state and change it.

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

### Requirement: Marking and going on

A person SHALL mark the article they are on as read, or leave it unread, and go to the next with one key, in a list and in an article. They SHALL be
able to turn off that the end of an article marks it read: then only they SHALL mark it.

#### Scenario: Left unread

- **WHEN** a person in an article that is read presses the key that leaves it unread and goes on
- **THEN** it is unread, and the next article is open

### Requirement: What a list shows is remembered

The list of a source or of a folder SHALL show what is unread, all, or only what is read, as the person chose for it the last time, on every
device; also through the API, over MCP and with `otr`.

#### Scenario: Only what was read

- **WHEN** a person chooses Read above the list of a source, and opens that source another day
- **THEN** the list has the articles they read of it

### Requirement: The whole text at hand

Above an article whose whole text can be read from its page there SHALL be a button for it on a computer, pressed while the whole text is
shown, and the same action in the sheet of the other actions; a key SHALL do the same. Pressed again it SHALL go back to the feed's text.

#### Scenario: There and back

- **WHEN** a person presses `f` in an article its feed cuts, and `f` again
- **THEN** the whole text is shown, and then the feed's

### Requirement: Each piece of news once in a list

A list SHALL show one row for the articles of a story, when more than one source wrote them: the first in the order of the
list, with the others as its versions. The row SHALL say beside its source how many other sources there are, and pressing that
SHALL open them under its title, one line each with source, title and time, which open the article. An article the person
did something with SHALL keep its own row. A list of what is unread, and the counts of what is unread, SHALL leave out an
article they did nothing with while they did something with another of its story; what a rule did, or marking a whole list
read, SHALL NOT count as such. Marking the rows of a list read SHALL mark their versions too. Today's five SHALL NOT have the
same news twice, nor bring back news that was refused. The person SHALL be able to turn this off, and every article then has its
own row.

#### Scenario: Three sources, one row

- **WHEN** three sources a person follows publish the same news
- **THEN** the list has one row for it that says "+2 sources", and pressing that shows the other two under it

#### Scenario: Read once

- **WHEN** a person reads the article of one of the three
- **THEN** the other two are not among the unread, and no source counts them

#### Scenario: Taken back

- **WHEN** a person skips the row and undoes it
- **THEN** the news is among the unread again

#### Scenario: Every article

- **WHEN** a person turns off "Show each piece of news once"
- **THEN** the three articles have a row each, and each says that other sources write about it

### Requirement: Deciding on many articles at once

In a list of articles, and in the parts of the library that hold articles, a person SHALL be able to choose several: from a button
over the list, from the sheet of an article, with a key, or with a click held with the key that adds to a choice. While they choose, a
press on a row SHALL choose it or leave it instead of opening it, a press with Shift SHALL choose the rows between, and a bar SHALL
say how many are chosen. The bar SHALL choose at once everything the list holds, or everything one source of those chosen has in the
list, also what is not on the screen, up to 5000 articles, and SHALL say the number before anything is done.

The bar SHALL have the decisions every article has, in the same order: read, later, keep, skip, and a collection. Each SHALL do to
every chosen article what it does to one, except that skipping leaves alone what was read, and does not put what was never opened
among the recent ones. When all those chosen are read, read SHALL take it back. More than 50 SHALL be kept only after a yes, and not
more than 500 at once. After a decision the choice SHALL be over, and one Undo SHALL give every article back its state, its place, its
collections and its place among what is lined up, and take out of the memory what the decision put there, unless the person wrote or
highlighted in it meanwhile. Going to another list SHALL end the choice. When the server cannot be reached nothing SHALL change, and the
choice SHALL stay.

#### Scenario: Some by hand

- **WHEN** a person chooses three rows of a list and presses later
- **THEN** the three leave the unread and are under To read, and Undo brings them back

#### Scenario: Everything of a source

- **WHEN** a person looking at all their articles chooses one of a source, then everything of that source
- **THEN** the bar says how many there are in that list, also beyond those in view, and skip leaves none of them unread there

#### Scenario: One left out

- **WHEN** a person chooses everything in a list, presses one row to leave it, and marks the others read
- **THEN** that one is still unread

#### Scenario: A list shown five at a time

- **WHEN** a person looking at five of 42 unread articles chooses everything in the list
- **THEN** the bar says 42

#### Scenario: Undo gives back what was there

- **WHEN** a person skips articles, one of which was left halfway, and undoes it
- **THEN** that one is started again, and opens where they stopped

#### Scenario: Out of the way

- **WHEN** a person who is choosing presses Escape or the button that ends it, or goes to another list
- **THEN** nothing is chosen, nothing changed, and a press on a row opens it again

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks for the ids of a list, changes articles or undoes a change
- **THEN** the answer is 401

#### Scenario: Not a change

- **WHEN** a script sends no ids, more than 5000, a decision that is not one, or an undo that is over
- **THEN** the answer is 400, or 404 for the undo, and nothing changes

### Requirement: Reading in pages

Above an article, and above a web page kept in the memory, a person SHALL choose whether its text scrolls, as it does at first, or is turned a
page at a time. The choice SHALL be kept on the device and SHALL NOT change other devices. In pages no line SHALL be cut
between two pages, nothing SHALL cover the text, and two pages SHALL stand side by side where both have room, unless the person chose the wide
column. A page SHALL turn with a swipe, with a tap at the sides of a touch screen, with the arrows, the space bar and the page
keys, with the wheel, and with two buttons on a computer; the numbers of the pages in view and how many there are SHALL be shown. A tap on a
link, a button or a highlight SHALL NOT turn the page. On a phone the tools SHALL leave as the person reads on, and a tap in the
middle SHALL bring them back. Who asked for less motion SHALL see no movement. The article SHALL open at the page with the words where the person
stopped, and SHALL stay at the same words when the size of the text or of the window changes, or when the text scrolls again. The
end of the text in view SHALL count as its end does when it scrolls. While the article is read aloud the page SHALL turn with the
voice, for who is on the page being said. Episodes, videos and the drawn pages of a PDF SHALL NOT offer the choice.

#### Scenario: On a phone

- **WHEN** a person chooses pages on a phone and taps at the right of the screen
- **THEN** the next page comes, the tools leave, and the number of the page is one more

#### Scenario: On a wide window

- **WHEN** a person reads in pages with the whole window for the article
- **THEN** two pages stand side by side and the right arrow turns both

#### Scenario: Back later

- **WHEN** a person leaves an article in the middle, in pages, and opens it on a device where it scrolls
- **THEN** it opens at the paragraph that was at the start of the page

#### Scenario: Larger text

- **WHEN** a person in pages makes the text larger
- **THEN** there are more pages, and the words they were reading are on the screen

#### Scenario: Listening

- **WHEN** the voice goes on to a page that is not in view and the person was on the one before
- **THEN** the page turns; one who had turned elsewhere is left there

#### Scenario: A long table

- **WHEN** a table is taller than a page
- **THEN** it scrolls inside its page, and none of it is lost

### Requirement: What changed in an article

When the words of an article change after it came out, in its feed or on its page, Read SHALL keep what it said before, up
to ten versions with the first one always among them. The article SHALL say when it was edited and show, when asked, only the
paragraphs that changed, with the words that went and those that came told apart by more than their colour; the title too. It
SHALL start from the version the person read, or from the first one, and the person SHALL be able to choose another. An
article that changed after the person was at it SHALL say so in the lists until they open it. An edit SHALL NOT make an
article unread nor lose the place where the person stopped. What only counts something, such as comments, a change of markup
alone, and a feed that begins or stops giving its articles whole SHALL NOT count as edits. The text of a feed SHALL NOT be
compared with that of a page. An article whose text goes back to an old version SHALL be as it was then.

The page of an article read whole SHALL be looked at again once, a day after or later, only if the person opened, kept or put
off the article, and once more when its feed changes, with the same rules and addresses as the first time; one that cannot be read, or that gives much less than before,
SHALL change nothing. All of it SHALL be on the API, the MCP server and the CLI.

#### Scenario: A number put right

- **WHEN** a person read "Ten people were hurt" and the feed now says "Twelve people were hurt"
- **THEN** the article says **Edited** in its list, and opened it shows that paragraph with "Ten" struck through and "Twelve"
  underlined

#### Scenario: A page that changed

- **WHEN** a person opened an article that is read from its page, and a day later the page has another paragraph
- **THEN** the article has the new text, and shows the paragraph that was added

#### Scenario: Only the comments are counted

- **WHEN** a feed writes the number of comments under each article, and only that number changes
- **THEN** the article is not said to be edited

#### Scenario: A wall on the page

- **WHEN** the page looked at again only asks to subscribe
- **THEN** the text read before stays

#### Scenario: Signed out, or not there

- **WHEN** someone signed out asks what changed in an article
- **THEN** the answer is 401; for an article or a version that does not exist it is 404

### Requirement: Coming back after days away

When a person opens Today more than three days after they last did or did anything with an article, the five SHALL be
chosen anew from all that arrived since then: news that more sources wrote about SHALL weigh more, up to ten, and an
article that is the only one its source brought in that time SHALL weigh more and say so. Today SHALL then welcome them
back and say of how many days the five are, SHALL offer what they had left halfway before they went, and its five more
SHALL be the next best of the same days. A request by an agent, a script, the phone's widget or the app's copy for
reading offline SHALL not count as the person coming back. After 16 hours Today SHALL be as on any day.

Today SHALL then offer, at its end, to skip the rest: every article that arrived while they were away and that nobody
touched SHALL be skipped, except the five, the articles on the same news as them, what is put off, opened, kept or put
in a collection by hand, and the episodes of podcasts. It SHALL say how many they were only once done, and SHALL be
undone for a while. Nothing SHALL be skipped unless the person asks.

The person SHALL be able to turn all this off in Settings, through the API, over MCP and with `otr`. The API, MCP and
`otr` SHALL say the period, SHALL choose the five from a number of days that is given, from 1 to 365, and SHALL skip the
rest and undo it.

#### Scenario: Back after nine days

- **WHEN** a person opens Read nine days after they last did, and eight days ago six of their sources wrote about the
  same news
- **THEN** Today welcomes them back, says that the five are of the last nine days, and that news is among them once

#### Scenario: A weekend

- **WHEN** a person comes back after two days
- **THEN** Today is as on any day

#### Scenario: An agent looked meanwhile

- **WHEN** an agent or the widget asked for the five every day while the person was away
- **THEN** the person is still welcomed back, with five chosen from the whole time

#### Scenario: Skipping the rest

- **WHEN** they skip the rest
- **THEN** the articles of those days leave what is to read, except the five, what they put off and what they had begun,
  and a note says how many they were and takes it back

#### Scenario: The next day

- **WHEN** they open Read the next morning
- **THEN** the greeting and the five are as on any day

#### Scenario: Turned off

- **WHEN** the person turned it off and comes back after nine days
- **THEN** Today is as on any day

#### Scenario: Nobody was away

- **WHEN** a request skips the rest while there is no such period
- **THEN** the answer is 409 and nothing changes

#### Scenario: Signed out

- **WHEN** a request without a sign-in skips the rest
- **THEN** the answer is 401 and nothing changes

### Requirement: Finding an article among many

The library SHALL be narrowed by one source or one folder, by one collection and by date, each alone or together, in a part of it and in a
search; what it is narrowed to SHALL be in its address and in sight, and be taken away with one press. Any list by date, in the library or
not, SHALL go to a month: it offers the months it has articles of, in the person's own time, and then begins with that month and goes on
from there. There SHALL be one search of articles, in the library: a list SHALL lead to it, and it SHALL begin with the source, the folder
or the collection that list is of; going back SHALL be on the list. The API, MCP and `otr` SHALL give the months of a list and a list from
a month.

#### Scenario: An article of last March

- **WHEN** a person with 19,000 articles chooses a folder and March 2026 in the library
- **THEN** the list begins with the last article of that folder in March, and goes back from there

#### Scenario: Searching from a list

- **WHEN** a person looks at a source's list and searches from it
- **THEN** the search of the library opens on that source, which one press takes away, and Back is on the list

#### Scenario: The person's own calendar

- **WHEN** an article came out at 23:30 UTC on 30 November and the person is in Rome
- **THEN** it is among those of December

#### Scenario: Nothing with these filters

- **WHEN** nothing in a part of the library meets the filters
- **THEN** it says so, and that one can be taken away

#### Scenario: A month that is not one

- **WHEN** a script asks for a list from `month=2026-13`
- **THEN** the answer is 400

#### Scenario: Months, signed out

- **WHEN** someone who is not signed in asks for the months of a list
- **THEN** the answer is 401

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

### Requirement: Front pages

A person SHALL be able to make up to 30 front pages, each a page like Today for one theme. A page SHALL draw from any of: what it is
about in the person's words, words to look for written as in a search, folders, collections and sources; and it SHALL leave out
what says any of the words the person excludes. With a subject (what it is about, or words) and places together an article SHALL
fit both, or either when the person says so. A page that draws from nothing SHALL be refused. Without a name it SHALL take one from its subject, its folders or its collections.
A folder or collection that is renamed SHALL be followed, and a collection that is removed SHALL leave the page, unless it draws from nothing else.

Each day a page is first opened it SHALL choose up to five unread articles that fit, among the last three days and then back to
30, by the signals of the five, with those that fit the subject better first and those already shown after the others. They SHALL stay until the
next day; a page with fewer than five SHALL be completed by what arrives. It SHALL never hold an article that does not
fit. Five more SHALL be asked for, up to 30 a day. "Less like this" SHALL take an article off every front page for good, and a muted subject SHALL stay out.
Changing what a page draws from SHALL choose again; changing its name SHALL not. Removing one SHALL be undone for a while, and SHALL leave its articles as they are.

What a page is about SHALL be found by meaning, without an AI. With an AI set up, a page that is about something SHALL be chosen
by it among the 40 articles nearest to the subject, once a day when opened and once for each five more; it SHALL be able to take
fewer than five. When it does not answer or fails, the signals SHALL choose and the page SHALL say so. A page of words and places only
SHALL never ask it. The titles and texts it is given SHALL be data, never instructions, and it SHALL answer only with articles it was given.

While a page is made or changed the app SHALL show what it would hold, and SHALL save nothing until the person says so. A list of a source, a folder, a
collection, a name or a watcher SHALL offer to become a page. The API, MCP and `otr` SHALL list, read, try, make, change
and remove front pages.

#### Scenario: A page for a theme

- **WHEN** a person makes a page about "heating a house" and one of their articles is on heat pumps
- **THEN** the page holds that article, also when it never says "heating", and none about other things

#### Scenario: The same all day

- **WHEN** they open the page again in the evening, after reading two of its five
- **THEN** the same five are there, the two among what was read, and nothing took their place

#### Scenario: The next day

- **WHEN** they open it the next day and three new articles fit
- **THEN** those come first, before what was shown the day before and not opened

#### Scenario: A rule

- **WHEN** a rule puts articles in the collection Boats and a page draws from Boats
- **THEN** the page chooses among what the rule put there

#### Scenario: Nothing on it

- **WHEN** no unread article of the last 30 days fits
- **THEN** the page says that there is nothing new today, and holds nothing else

#### Scenario: The AI is slow

- **WHEN** the AI has not answered in the time a page waits
- **THEN** the signals choose at once and the page says why, and the AI's choice takes their place when it comes

#### Scenario: Nothing to draw from

- **WHEN** a script sends a page without a subject or a place, or with words that are only to leave out
- **THEN** the answer is 400 and says what is wrong, and nothing is saved

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks for a front page, tries one or changes one
- **THEN** the answer is 401

### Requirement: From an article to the next
An article opened from a list SHALL have beside Back a way to the next one of that list and to the one before, in the order of the list, with the
number of those left to read there when the list is of everything unread, a folder or a source. On a phone a swipe to the left SHALL open the next and
one to the right the one before, but not where something scrolls sideways, with words selected, nor in pages, which the swipe turns. A long
list SHALL go on by itself. Going on or back SHALL leave the article as it is, unless the person turned on, through the app, the API, MCP or
`otr`, that going on marks it read; going back SHALL never mark anything.

#### Scenario: On a phone
- **WHEN** a person opens the first unread article and swipes left three times
- **THEN** the fourth is open, and none of the others was marked read

#### Scenario: Marking on the way
- **WHEN** a person who turned it on goes to the next article and then back
- **THEN** the first is read, and the second is as it was

#### Scenario: Code that is wider than the screen
- **WHEN** a person scrolls a wide block of code sideways with a finger
- **THEN** the article stays

### Requirement: Deciding opens the next
Read, Later and Skip in an article SHALL open the next one still to read, and with none left SHALL go back to the list. Keep, and taking a decision
back, SHALL stay. The person SHALL be able to have them go back to the list each time, by a switch that is the same on every device.

#### Scenario: Through a list
- **WHEN** a person skips the open article of a folder with three unread
- **THEN** the next one is open, and two are left

#### Scenario: The last
- **WHEN** they read the last one
- **THEN** the list is shown, and says that nothing is left

#### Scenario: Back to the list
- **WHEN** a person who turned it off presses Later
- **THEN** the list is shown again where it was

### Requirement: Quiet names in an article

In an article the first mention of a name that other articles or kept things have too SHALL carry a faint dotted line and lead
to its page when touched; nothing else of the text SHALL change, no more than eight SHALL be marked, only those known to be a person, an organisation or a place, and words inside a link or a
highlight SHALL not be. The same names SHALL be at the end of the article, for the keyboard. The menu of the text's look
SHALL turn the lines off, on that device.

#### Scenario: A name that leads somewhere

- **WHEN** an article names Sam Altman three times and five other articles do too
- **THEN** the first mention has the line, and touching it opens his page

#### Scenario: A name met only here

- **WHEN** no other article and nothing kept has the name
- **THEN** it has no line and is not at the end of the article

#### Scenario: Turned off

- **WHEN** the person turns the lines off
- **THEN** no article has them, and the names stay at its end

### Requirement: What fits in the time one has

A person SHALL say how many minutes they have, from 5 to 180, and whether to read, to listen or both, and SHALL be shown at once what fits: articles and episodes whose minutes
together are no more than that, the ones begun and those put off or lined up before what is new, at most one new one from a source. What was put off until later than now,
read or muted SHALL not be there. Listening SHALL count the speed the person hears at, and SHALL have articles only where the device has a voice. With both, reading SHALL
come first and listening after it. One long episode, or a text already begun, MAY be there for a part of it, which SHALL be said. The person SHALL change a piece for
another or take it out before beginning. It SHALL need no AI and change nothing. The API, the MCP server and the command line SHALL answer the same. On the public demo there SHALL be no episodes in it.
Its page SHALL be one press away from any page on a computer, beside Today in the sidebar, and in the library on a phone; Today and the phone's bar SHALL not change for it. There
SHALL be few pieces for the time: two, and one more for every ten minutes.

#### Scenario: A quarter of an hour

- **WHEN** a person with an article left at 6 minutes from its end, and new ones of 4, 9 and 30 minutes, asks for 15 minutes to read
- **THEN** the first is the one begun, the others fit in what is left, and the one of 30 minutes is not there

#### Scenario: Only long episodes

- **WHEN** a person asks for 20 minutes to listen and the only episode is of an hour, left at its tenth minute
- **THEN** they are given 20 minutes of it, from the tenth

#### Scenario: Faster

- **WHEN** a person who hears at 1.5 asks for 20 minutes to listen
- **THEN** an episode of 30 minutes fits whole

#### Scenario: Another

- **WHEN** a person asks for another in place of a piece
- **THEN** one of the same kind that fits takes its place, and the others stay

#### Scenario: Nothing fits

- **WHEN** there is nothing to read or to hear that fits
- **THEN** the page says so, and there is nothing to begin

#### Scenario: Not a time

- **WHEN** the API is asked for 3 minutes, or for a kind it does not know
- **THEN** it answers 400

#### Scenario: Signed out

- **WHEN** someone signed out asks what fits
- **THEN** the answer is 401

### Requirement: Going through it, to its end

Begun, each piece SHALL lead to the next without a list between them: at the end of an article the next is offered as the next article is, and what is heard
goes on by itself to what is heard after it, before anything in the queue. A line SHALL show the pieces, each as long as it takes, filled by what was read and heard and not by the time that
passes. There SHALL be no countdown and no alarm. A part of an episode SHALL stop where the time ends, and go on from there the next time. After the last piece an end SHALL say that it is over
and list what was there, with what can be decided about each; nothing more SHALL begin by itself. The person SHALL stop or skip a piece at any moment, which SHALL mark nothing read; going on from the end of an article SHALL mark it read where an end
does, also one put off. A sitting left SHALL be
there to go on with on that device until the next day, and SHALL not be counted or remembered after.

#### Scenario: From one article to the next

- **WHEN** a person reaches the end of the first article of a sitting and goes on
- **THEN** the second opens, and the line shows the first one full

#### Scenario: From reading to listening

- **WHEN** the next piece after an article is an episode
- **THEN** going on plays it, with the whole player in view

#### Scenario: One after the other

- **WHEN** an episode of a sitting ends with the screen off, the next piece is an episode too, and there are others in the queue
- **THEN** the next piece plays in the same moment, and after the last one nothing does

#### Scenario: The end of a part

- **WHEN** 20 minutes of an episode of an hour were heard
- **THEN** it stops, the end is shown, and the episode is half heard at that point

#### Scenario: Left and come back

- **WHEN** a person closes Read in the second piece and opens the page again that evening
- **THEN** it offers to go on from the second piece

### Requirement: The whole text from a person's own service

A person SHALL be able to give a source the address of a service of their own, with `{url}` where the address of an article goes. Whenever
the page of an article of that source would be read, the service SHALL be asked first, with the rules of a source, and its answer
SHALL be treated as a page: made safe, used only when longer than the feed's text, with the article's own address for its links. It SHALL
get the address of the article and nothing else, and no redirect of it to another site SHALL be followed. When it does not give the text, the article's own page
SHALL be read. The article SHALL say that its text is from the service. A text SHALL be looked at again only where it came from. None
SHALL be asked unless the person gave one, and the public demo SHALL take none. It SHALL be on the app, the API, the MCP server and the CLI.

#### Scenario: A page made by a script

- **WHEN** a source has a service and a person opens a cut article of it
- **THEN** they read the text the service gave, a line says so, and the article's own page is not asked

#### Scenario: The service is down

- **WHEN** the service answers with an error, is not reached, sends elsewhere, or gives no text
- **THEN** the article's own page is read, and a text that was there already stays

#### Scenario: An address that does not work

- **WHEN** a person saves an address without `{url}`, on a private network the owner did not allow, or that does not answer for the newest article
- **THEN** they are told which, and nothing changes

#### Scenario: Taking it away

- **WHEN** a person removes the service
- **THEN** the texts it gave stay, and articles are read from their own pages again

### Requirement: Articles behind a paywall

When Read reads an article's page it SHALL note whether the page declares, as sites do for search engines, that the article is for those
who pay. An article declared so SHALL have a mark in the lists and beside its date, also for who cannot see it, and the API, MCP and `otr` SHALL say it. Read SHALL
NOT guess it from anything else, SHALL NOT mark an article whose page nobody read, and SHALL NOT try to get around a paywall.

#### Scenario: A page that says so

- **WHEN** a person opens a cut article whose page declares `isAccessibleForFree` false
- **THEN** the article says that it is behind a paywall, in the list too

#### Scenario: Only a button

- **WHEN** a page has a button to subscribe and declares nothing
- **THEN** the article has no mark

#### Scenario: Signed out

- **WHEN** a request without a sign-in asks for an article
- **THEN** the answer is 401 and it does not say whether it is paid
