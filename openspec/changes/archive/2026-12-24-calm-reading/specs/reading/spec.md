## ADDED Requirements

### Requirement: Today begins and ends

Today SHALL be a page and not a list: the date and a greeting, the first article still to read large, with its picture
when it has one, its first words and the way in, the others of the five small, and an end that says so. It SHALL show no
count of what is unread and no progress. At its end it SHALL offer five more when there are any, the rest, and why
these. An article that was read SHALL stay, quieter, and the next one SHALL be the large one; with none left to read the
end SHALL come first.

#### Scenario: Opening Read

- **WHEN** a person opens Read with five articles chosen
- **THEN** they see a greeting, one article large and four small, and "That's all for today." after them

#### Scenario: Back from an article

- **WHEN** a person reads the large article and goes back
- **THEN** the next one still to read is the large one, and the one read is among the others, marked read

#### Scenario: A picture that does not come

- **WHEN** the picture of an article cannot be loaded
- **THEN** the article is shown with its words alone

### Requirement: What was left halfway

Today SHALL offer, in one line, the last thing a person started in the last two weeks and left before its end, an
episode or an article, and SHALL let it go when told to. What was put off SHALL not be there. The API, MCP and `otr` SHALL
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

### Requirement: Reading with nothing around

On a wide screen an open article SHALL have the whole window, without the sidebar and the list: always from Today, and
from a list unless the person chose to have them side by side. Above it SHALL be the way back, listening, keeping, the
text's look and the other actions in one sheet; they SHALL leave while the person reads on and be back when they move up
or reach them with the keyboard. What the article is about and its collections SHALL be after its text. Its end SHALL
offer one next article, and the similar ones to who opens them.

#### Scenario: Reading on

- **WHEN** a person scrolls down an article, and then a little up
- **THEN** the tools leave, only a thin line says how far they are, and then the tools are back

#### Scenario: The next one

- **WHEN** a person reaches the end of one of the five with others still to read
- **THEN** one of those is offered there

## MODIFIED Requirements

### Requirement: The five explain themselves

Each of the five of today SHALL list the signals that chose it, each with a sentence a person can read and its weight, and
SHALL keep them once it is read. Its card on Today SHALL say them when asked, and elsewhere the strongest in a word or two. The day SHALL
be told to who asks why these: how many
articles, read or not, and sources came in during the last day, what weighed in the choice, the next three in line, and how many are
still to read by folder, each a way to them. A person SHALL weigh each signal from off (0) to much more (2), and the weights SHALL change the next choice. "How
I choose" SHALL show the weights, what the thumbs taught per source, and the AI prompt. All of it SHALL be on the API,
the MCP server and the CLI.

#### Scenario: Why this one

- **WHEN** a person asks why an article is among the five
- **THEN** they see its signals as bars with a sentence each, and what a thumb up or down would change

#### Scenario: Why it was, once read

- **WHEN** a person has read one of the five
- **THEN** the API still says the signals that chose it, and what weighed in the choice does not change

#### Scenario: From the five to the rest

- **WHEN** a person chooses a folder under "Still to read"
- **THEN** the list shows the unread articles of that folder

#### Scenario: Turning a signal off

- **WHEN** a person sets "Newest" to off
- **THEN** recency no longer counts in the next choice, and "How I choose" shows it off

#### Scenario: A weight out of range

- **WHEN** an agent sets a signal to 3 or names an unknown signal
- **THEN** the request is refused with a reason

#### Scenario: The end of the day

- **WHEN** the five are read, put off or skipped
- **THEN** the page says that this is all for today, and offers five more when there are any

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

### Requirement: One card for an article

An article SHALL have the same card in every list and among similar articles; Today has its own: its source, how long it takes to
read, why it is here in a word or two when there is a reason, and its title; no text of the article. With a pointer or
the keyboard the card SHALL show its actions (later, a collection, skip, the thumbs) without covering its text, and resting on
the reason SHALL tell the whole of it. Without a pointer a button SHALL open a sheet with every reason and the same
actions by name.

#### Scenario: A reason in a word

- **WHEN** an article was chosen because the person opens most of what its source writes
- **THEN** its card says "Most read", and resting on it says how many in ten of which source

#### Scenario: On a phone

- **WHEN** a person taps the dots of a card
- **THEN** a sheet lists why the article is here and what can be done with it, and a decision closes it

### Requirement: Nothing here yet

A list with nothing in it SHALL say so at its top and SHALL offer what fills it: with no source followed, adding one or
importing an OPML file. The list to read of a person who follows nothing SHALL instead ask, in place of the list and the
article, for the address of one site, and SHALL offer an OPML file and the newsletters of the mailbox; the address SHALL
be previewed before it is followed. While no article is open the article's column SHALL be empty when the list is, and SHALL show
the keys otherwise. When the five are gone through the page SHALL keep its greeting and, on a phone, the way to the sidebar; when
nothing else is unread and the person follows fewer than five sources, it SHALL offer to add one. Nothing SHALL promise
what depends on an AI that is not set up.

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
