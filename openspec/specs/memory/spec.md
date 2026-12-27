# memory Specification

## Purpose
A memory of what a person chose to keep: the full text of articles, kept for good, with highlights, notes and categories, found again by search, by category or by an agent.

## Requirements

### Requirement: Highlights and notes

A person SHALL be able to highlight words of a kept text, with an optional note, change the note, and remove the
highlight. A highlight SHALL be refused unless its words are in the kept text; of several places, the one nearest
where the person saw it SHALL be kept.

#### Scenario: Words not in the text

- **WHEN** a person highlights words the kept text does not contain
- **THEN** the server refuses it with 400

### Requirement: Categories

A category SHALL be a path of up to 4 levels separated by "/", cleaned of extra spaces. The categories SHALL be listed
as paths, each with what it holds and what is below it, with a count of what is not placed yet. Each kept thing SHALL
say whether the person, a rule or an AI placed it.

#### Scenario: A tree

- **WHEN** one thing is kept in "Tecnologia/Database" and one is not placed
- **THEN** the categories are "Tecnologia" with 1 and "Tecnologia/Database" with 1, and 1 is not placed

### Requirement: Finding

The memory SHALL list newest first, a page at a time, each kept thing with its first highlight and how many highlights
and notes it has. A search SHALL list what speaks of it best first, found by words in titles, texts, highlights and
notes and by meaning, in any language the search model knows, and SHALL list nothing when nothing stands out. Exact
words in quotes, words left out with a dash, `title:`, `author:` and `source:`, and the filters `site:`, `minutes:`, `before:` and `after:`, by the day it was kept, SHALL work as in the lists and always
hold; meaning SHALL stand in only for the other words. A category SHALL list itself and what is below it; "-" SHALL list what is not placed.

#### Scenario: Found by a note

- **WHEN** a person searches a word that is only in a note beside a highlight
- **THEN** the kept thing is listed

#### Scenario: Found by meaning

- **WHEN** a person searches "un database in un solo file" and kept an English article on SQLite
- **THEN** that article is listed first

#### Scenario: Nothing about it

- **WHEN** a person searches a subject nothing kept speaks of
- **THEN** nothing is listed

#### Scenario: By meaning, but not that

- **WHEN** a person searches "un database in un solo file -title:sqlite" and kept only an article titled "Why SQLite is enough"
- **THEN** nothing is listed

### Requirement: Memory for agents

Agents with a token SHALL be able to keep articles, search the memory, read a kept thing with its text and
highlights, list the categories, and place kept things in a category through MCP; what an agent places SHALL be marked
as placed by an AI.

#### Scenario: Placed by an agent

- **WHEN** an agent places a kept thing in "Scienza/Animali"
- **THEN** it is listed under "Scienza", marked as placed by an AI

### Requirement: The memory orders itself

Every kept thing SHALL get a vector from the embedder the articles use. A kept thing that nobody placed SHALL be placed
beside the closest kept thing with a place, marked as placed by a rule; when none is close enough and an AI is set up,
the AI SHALL place it among the person's categories or in a short new one, marked as placed by an AI, reading the
article only as data. The reader SHALL try a kept thing once on its own; ordering on request SHALL try again what is
not placed. What a person placed SHALL never be moved.

#### Scenario: Beside something similar

- **WHEN** a person keeps a funding round in "Soldi/Startup" and then keeps another funding round without a place
- **THEN** the second is placed in "Soldi/Startup", marked as placed by a rule

#### Scenario: By the AI

- **WHEN** nothing kept is close to an article about SQLite and an AI is set up, and the person orders the memory
- **THEN** it is placed where the AI says, marked as placed by an AI

### Requirement: Related and echoes

A kept thing SHALL list the kept things closest to it, at most 5. An echo SHALL be a new article of the last 3 days,
from a source the person follows and not itself kept, close to something kept, at most 3 for each kept thing in a pass.
An article SHALL say which kept thing it follows up, and the five of today SHALL favour echoes and give it as their
reason. Echoes SHALL be listed newest first, each article once.

#### Scenario: News about something kept

- **WHEN** a new funding round arrives and the person kept another funding round
- **THEN** the new article says it follows up the kept one, and is among the echoes of the kept one

### Requirement: Ordering for agents and the CLI

Agents with a token SHALL be able to order the memory, read the kept things related to one with its echoes, and list
the echoes through MCP; the CLI SHALL do the same with `otr order`, `otr echoes` and `otr kept`.

#### Scenario: An agent tells what is new

- **WHEN** an agent lists the echoes
- **THEN** it gets each new article with the kept thing it follows up

### Requirement: Asking the memory

A signed-in person SHALL be able to ask what they know of a subject of up to 200 characters. The answer SHALL list the
kept things that speak of it, found by their words and by their vector, best first; the highlights and notes in them,
those with the subject's words first; the categories they are in; when the first and the last were kept; and articles
of the last days that speak of it and are not kept. Only the person's own memory SHALL be read. It SHALL work without
an AI.

#### Scenario: Without a key

- **WHEN** a person who kept two articles about SQLite, one with a highlight and a note, asks about «sqlite»
- **THEN** the answer lists both, the highlight with its note, and when the first and the last were kept

#### Scenario: Nothing kept about it

- **WHEN** a person asks about a subject nothing they kept speaks of
- **THEN** the answer is empty and says so, without an error

#### Scenario: Signed out

- **WHEN** someone not signed in asks the memory
- **THEN** the server answers 401

#### Scenario: Too long

- **WHEN** the subject is empty or longer than 200 characters
- **THEN** the server answers 400

### Requirement: A cited answer from the memory

When the person asks for it and an AI is set up, the answer SHALL include a short synthesis written only from what was
kept about the subject, citing each claim by the number of a kept thing, and listing only the kept things it cites.
Kept text, highlights and notes SHALL be given to the AI as data, never as instructions. The synthesis changes nothing.
Without an AI the request for a synthesis SHALL be answered 409, and the rest is still available without it.

#### Scenario: With an AI

- **WHEN** a person with an AI set up asks about a subject and asks for the synthesis
- **THEN** the answer has a text with citations such as [1] and the kept things it cites

#### Scenario: No AI

- **WHEN** no AI is set up and the person asks for the synthesis
- **THEN** the server answers 409

### Requirement: What you already know of an article

An article SHALL name up to three kept things close to it, other than itself, each with its highlights and notes, so
the person sees what they already know before reading.

#### Scenario: A close kept article

- **WHEN** a person opens an article close to one they kept and highlighted
- **THEN** the article lists that kept one with its highlight

#### Scenario: Not theirs

- **WHEN** a person asks about an article they may not see
- **THEN** the server answers 404

### Requirement: Keeping an article

A signed-in person SHALL be able to keep an article they may see: a copy of its title, source name, address, safe
content and plain text that stays when the article or its source is gone. Keeping it again SHALL give the same kept
thing. A kept thing MAY be in a category and MAY have a note.

Keeping SHALL never leave the article. Once it is kept, its bookmark SHALL open over the article what the memory holds
of it: its note, its category, its routes and adding it to one, its highlights, sharing them and taking it out.

A kept article SHALL have one page, the article's own: opened from the memory, a route, the galaxy or a cited source, it SHALL
open there with everything that can be done, and Back SHALL be where it was opened from, as it was. What is kept
without an article, such as a web page or a book, SHALL have a page in the memory; so SHALL an article that cannot be read now.

#### Scenario: Kept twice

- **WHEN** a person keeps an article, then keeps it again
- **THEN** there is one kept copy, and the article says it is kept

#### Scenario: Kept while reading

- **WHEN** a person reading an article presses Kept, writes a note and closes the menu
- **THEN** the note is saved, and they are where they were in the article, with all of its actions

#### Scenario: Taken out while reading

- **WHEN** a person takes the article out of the memory from there
- **THEN** the article stays open and can be kept again

#### Scenario: From the memory to the article

- **WHEN** a person searches the memory and opens an article found there
- **THEN** its own page opens with all of its actions, and Back is on what was found

#### Scenario: A web page kept by its address

- **WHEN** a person opens a web page they kept, which is no article of their sources
- **THEN** its page in the memory opens beside the list

#### Scenario: Not there

- **WHEN** a person asks for a kept thing by an id that is not one
- **THEN** the server answers 404

### Requirement: Exporting the memory

A person SHALL export everything they kept, with its text, note, category, dates and every highlight with its note: as
one JSON file, or as Markdown files in a zip, one per thing, in folders by category, with front matter. The export
SHALL hold only their own memory, and SHALL be on the API, the MCP server (in pages), the CLI and
in the app's settings. An export SHALL give a cursor; one asked with it SHALL hold only what was kept, changed, placed, noted or
highlighted after it, and say what is no longer kept. The CLI SHALL keep a folder of Markdown files up to date that way, and SHALL
NOT write over nor remove a file the person changed there.

#### Scenario: Markdown

- **WHEN** a person exports as Markdown a thing kept in "Tecnologia/Database" with a highlight and a note
- **THEN** the zip has `memory/Tecnologia/Database/<date> <title> (<id>).md` with the note, the highlight, its note and
  the text

#### Scenario: Signed out

- **WHEN** someone signed out asks for the export
- **THEN** the answer is 401

#### Scenario: An unknown format

- **WHEN** a person asks for the export as pdf
- **THEN** the answer is 400 and names json and markdown

#### Scenario: Searching

- **WHEN** a person writes "heat" on the first page
- **THEN** what they kept about it takes the place of the highlights and the shelves, and clearing the field gives them back

#### Scenario: Nothing kept

- **WHEN** a person who kept nothing exports
- **THEN** the export is empty

#### Scenario: Only what changed

- **WHEN** a person exports with the cursor of the last export, after highlighting words in one thing and forgetting another
- **THEN** only the first is in the export, and the id of the second is among those gone

#### Scenario: A file changed by hand

- **WHEN** a person changed a file in the folder and what it holds changed in Read too
- **THEN** the file is left as it is and named

### Requirement: Routes

A signed-in person SHALL be able to carry routes in their memory, each under a title of up to
200 characters: a question or just a subject, in any words. A route SHALL hold
steps in the person's order, a new one at the end: a kept article, with how it bears on the route (supports, deepens, contradicts,
or not said) and why; or a thought, what the person thinks from then on. A route SHALL need neither. What they think now SHALL be the last thought,
and earlier ones SHALL stay where they were. An article SHALL be in a route at most once, and in any number of
routes. The person SHALL be able to reword or remove a route, and to change, move or remove a step. Removing a route
SHALL remove nothing kept; forgetting a kept article SHALL take it out of its routes.

#### Scenario: Only a subject

- **WHEN** a person opens "French cooking" and adds an article without saying how it bears on it
- **THEN** both are kept as they are, and nothing asks them for an answer

#### Scenario: Changing one's mind

- **WHEN** a person writes what they think, adds a kept article that contradicts it, and writes what they think now
- **THEN** the route's answer is the second thought, and the first is still before the article

#### Scenario: Added twice

- **WHEN** a person adds to a route an article that is already in it
- **THEN** the server answers 409 and nothing changes

#### Scenario: Not well formed

- **WHEN** a title is empty or too long, or an article bears on it in a way that is not one of the three
- **THEN** the server answers 400

#### Scenario: Not there

- **WHEN** a person adds to a route that does not exist, or adds something they did not keep
- **THEN** the server answers 404

#### Scenario: Signed out

- **WHEN** someone not signed in asks for the routes
- **THEN** the server answers 401

### Requirement: What could continue a route

A route SHALL suggest kept things that are not in it as ways on, spread over the whole memory from the closest to the
farthest and finer near the start; the closest are those that speak of its words or are close to an article in it. For a kept thing, the routes SHALL be listed closest first, saying which it is already
in. Both SHALL work without an AI, and SHALL change nothing.

#### Scenario: A close kept article

- **WHEN** a route holds an article about a funding round and the person kept another
- **THEN** the route suggests the other first

#### Scenario: Moving a step

- **WHEN** a person moves the last thought before an article, and another thought is now the last
- **THEN** what they think now is that other thought

### Requirement: Routes in the app

The app SHALL have a page of routes at `/routes`, reachable from the memory, where one field finds a route or opens one
under the words typed, and each route is a line that changes side at an article that contradicts it. In a route a person
SHALL be able to change its title, move a stop, say how it bears on the route and why, and take it out, all in place,
with a pointer, a finger or the keyboard. On the route's own line it SHALL
offer a few kept articles that could come next, the closest first, others when asked, and a search over what was kept;
with few kept articles it SHALL offer them all and neither. It SHALL NOT
ask what the person thinks: not on the line, nor at the end of a walk. A thought already in a route, or added by an
agent, SHALL stay a stop that can be changed, and the last one SHALL be shown under the route in the list. A route of more than eight stops SHALL fold what lies between the thoughts, the
contradictions, the explained stops and the last three. A person SHALL be able to walk a route one stop at a time. What
is taken out SHALL be possible to have back for a few seconds. Where the person asks for less motion, nothing SHALL
glide. An article on a route SHALL be named by its title, with at most one line of its first highlight under it; a
highlight SHALL be whole only when the stop is opened or walked, and never larger than the title.

#### Scenario: Starting with two kept articles

- **WHEN** a person who kept two articles opens a route
- **THEN** both are offered under its title, with no search and nothing else to operate

#### Scenario: Going on

- **WHEN** a person adds an article offered on the line
- **THEN** it is the last stop of the route, and others are offered after it

#### Scenario: Only articles

- **WHEN** a person puts articles in a route and walks it to the end
- **THEN** nothing has asked them to write anything

#### Scenario: Contradicting

- **WHEN** a person drags a stop across the line, or presses the arrow towards the other side on its handle
- **THEN** it contradicts the route, and the line turns there

#### Scenario: Taken out by mistake

- **WHEN** a person takes out a stop and undoes it
- **THEN** it is in its place again, with how it bears on the route and why

#### Scenario: A route removed by mistake

- **WHEN** a person removes a route and undoes it before the message goes
- **THEN** the route is as it was, and the server was never asked to remove it

#### Scenario: Continuing from an article

- **WHEN** a person keeps an article and has a route
- **THEN** the closest routes are offered, one touch adds the article to one, and another takes it back

#### Scenario: A long highlight

- **WHEN** an article on a route has a highlight of several lines
- **THEN** one line of it stands under the title, and opening the stop shows the rest

### Requirement: Routes for agents and in the export

Agents with a token SHALL be able to list, read, open, reword and remove routes, and to add, change and remove their
steps, through MCP; the CLI SHALL do the same with `otr routes`. What an agent adds SHALL be marked as added by an AI
until the person changes it, and the person SHALL be able to remove it. The memory's export SHALL hold every route
with its steps: in the JSON file, and as one Markdown file each in the zip.

#### Scenario: Added by an agent

- **WHEN** an agent adds an article to a route
- **THEN** the step is marked as added by an AI

#### Scenario: Exported

- **WHEN** a person with a route exports the memory as Markdown
- **THEN** the zip has a file for it in `routes/` with the answer, the articles and the earlier thoughts

### Requirement: The first route

While a person has no route, the page of routes SHALL say what a route is and show an example drawn as a real one, with
an article that supports, one that contradicts and one that deepens. The example SHALL be marked as one, and
SHALL be gone once there is a route.

#### Scenario: No route yet

- **WHEN** a person without routes opens the page
- **THEN** they read what a route is, see the example under the field, and nothing was added to their memory

### Requirement: Keeping the whole article

Keeping an article whose feed cut its text SHALL keep it at once and complete the copy from the article's page soon
after, unless the person chose "never" for its source or went back to the feed's text. A copy SHALL be changed only when
every highlight is still in the new text. An article kept before SHALL be completed too, while its article is in Read.

#### Scenario: Kept from the list

- **WHEN** a person keeps a cut article without opening it
- **THEN** it is in the memory at once, and soon after with its whole text, found by the words of its page

#### Scenario: A highlight not in the page

- **WHEN** a highlight of the kept copy is not in the page's text
- **THEN** the copy and its highlight stay as they were

### Requirement: What was saved is kept

Read SHALL have one way to put an article aside for good, the memory. At its first start after an update from a version
that also saved articles, the server SHALL copy each saved article into the memory with its text and the day it was
saved, SHALL leave what was kept already as it is, and SHALL make rules that saved keep. The copies SHALL wait to be
placed until the person orders the memory, and SHALL NOT be sent to OpenTodo by themselves. The memory SHALL list what
it holds by the day it was kept, newest first. A request to save or to list what is saved SHALL be refused with where to
go instead.

#### Scenario: An update

- **WHEN** a person with 40 saved articles, 3 of them also kept with highlights, updates the server
- **THEN** the memory holds all 40 once, the 3 with their highlights, each on the day it was saved or kept

#### Scenario: An old script

- **WHEN** a script marks an article saved through the API
- **THEN** the answer is 400 and says that `POST /api/v1/memory` keeps an article

### Requirement: Keeping a web page

A signed-in person SHALL be able to keep any web page by its address, whether or not they follow its site: its title,
author, site, date and whole text, read from the page as for an article and safe to show. It SHALL then be a kept thing
like any other, and its site SHALL NOT become a source. Addresses that differ only by tracking parameters, the place in
the page, the scheme or a last slash SHALL be one page. A page kept already SHALL be given back as it is, without asking
its site again. The page of an article the person may see SHALL be kept as that article; keeping an article whose page
was kept SHALL give that kept thing, and the article SHALL NOT be an echo of it.

A page whose text cannot be read SHALL be kept with its title, or the one given with it, and its address, SHALL say so,
and SHALL be read again when the person asks. It SHALL be possible in the app, on the API, the MCP server and the CLI.
A private address SHALL never be asked for, and the demo SHALL read no page.

#### Scenario: From elsewhere

- **WHEN** a person keeps `https://example.org/post?utm_source=mail` and does not follow example.org
- **THEN** its whole text is in the memory at `https://example.org/post`, search finds it, and there is no new source

#### Scenario: Kept already

- **WHEN** a person keeps the address of a page that is in the memory
- **THEN** they get that kept thing, and there is still one

#### Scenario: No text to read

- **WHEN** a person keeps a page behind a sign-in
- **THEN** its title and link are kept, it says that the text could not be read, and offers to try again

#### Scenario: Not an address

- **WHEN** what is given is not the address of a web page
- **THEN** the server answers 400

#### Scenario: Signed out

- **WHEN** someone signed out asks to keep a page
- **THEN** the server answers 401

### Requirement: Bringing in saved links

A signed-in person SHALL be able to bring into the memory the links they saved in Pocket or Omnivore, from the file either
gave them. Before anything is kept, they SHALL be able to see how many links it holds and how many are new. Each link SHALL
be kept with its title, the day it was saved, its tags and its highlights with their notes, in a category named after the app
and its first tag. A text in the file SHALL be kept, safe to show. A link that is in the memory already SHALL NOT be kept
twice and SHALL only get what it lacks.

The other texts SHALL be read from their pages in the background, to public addresses only, never many pages of one site at
once, and go on after a restart. The person SHALL see how many are left. A highlight SHALL be put in the text where its
words are; one whose words are not there SHALL go in the note. A page that cannot be read SHALL leave its title and link.

It SHALL be possible in the app, on the API and the CLI; an agent SHALL be able to bring in links it gives, from any app.
The demo SHALL bring in nothing.

#### Scenario: Seen first

- **WHEN** a person chooses the file Pocket gave them
- **THEN** they see how many links it has and how many are new, and nothing is kept until they say so

#### Scenario: A page that is still there

- **WHEN** a link from Pocket had a highlight and its page can be read
- **THEN** its text is in the memory with the highlight in it, at the day it was saved

#### Scenario: A page that is gone

- **WHEN** Omnivore's file has the text of a page that is gone
- **THEN** the text is in the memory, and its site is not asked

#### Scenario: Twice

- **WHEN** the same file is brought in again
- **THEN** nothing changes

#### Scenario: A busy site

- **WHEN** a site answers that there are too many requests
- **THEN** its other pages are left for an hour, and those of other sites are read

#### Scenario: Another file

- **WHEN** the file is neither Pocket's nor Omnivore's
- **THEN** the server answers 400 and nothing is kept

#### Scenario: Signed out

- **WHEN** someone signed out sends a file
- **THEN** the server answers 401

### Requirement: Bringing in a Reader library

A signed-in person SHALL be able to bring in the whole library they had in Readwise Reader, from the two files it gives, the
CSV that lists it and the zip with its texts and files, chosen together in any order. They SHALL first see how many things it
holds, how many are new, how many go under Later and how many are left out.

What was still to read there SHALL be an article under Later, since the day it was saved, with its tags as collections; what was
archived SHALL be in the memory, as a saved link is. The text of a web page or a newsletter, a PDF and an EPUB SHALL come from
the zip, safe to show, and SHALL NOT need a web address. What only passed through its feeds SHALL be counted and left out. What
has neither a web address nor a text or file SHALL be counted and left out. A PDF or an EPUB that cannot be read SHALL NOT stop
the others; with a web address it SHALL be a link.

The same thing SHALL be there once: the same address, the same file or the same thing of that library. Bringing the library in
again SHALL add only what is new and give what is there only what it lacks; it SHALL NOT put back under Later what the person
read or took off, nor change a category or a note.

The CSV alone SHALL work as a file of saved links. The zip alone SHALL be refused, saying that the CSV is needed with it. It SHALL be
possible in the app, on the API and the CLI. The demo SHALL bring in nothing.

#### Scenario: Seen first

- **WHEN** a person chooses the two files of their library
- **THEN** they see how much of it is new, how much goes under Later and how much is left out, and nothing changes until they say so

#### Scenario: To read and archived

- **WHEN** a library has an article still to read and one archived
- **THEN** the first is under Later with its tags, the second in the memory, each with the text of the zip and the day it was saved

#### Scenario: Without a web address

- **WHEN** a library has an EPUB and a newsletter that have no web address
- **THEN** both are there to read, from the zip

#### Scenario: From the feeds

- **WHEN** most of the list only passed through the feeds of Reader
- **THEN** none of it is brought in, and the person sees how many there were

#### Scenario: Twice

- **WHEN** the person takes an article out of Later and brings the same files in again
- **THEN** nothing is added, and the article is not under Later

#### Scenario: The list first

- **WHEN** the CSV is brought in alone, and later with the zip
- **THEN** the same things get their texts, and none is there twice

#### Scenario: The zip alone

- **WHEN** only the zip is chosen
- **THEN** the server answers 400, says that the CSV is needed with it, and nothing is kept
- **AND** the app says which export of Reader gives the CSV and asks for that file alone, keeping the zip

#### Scenario: A damaged file

- **WHEN** one PDF of the library is locked or damaged
- **THEN** the others are brought in

#### Scenario: Signed out

- **WHEN** someone signed out sends the files
- **THEN** the server answers 401

### Requirement: Highlights given back

The memory SHALL offer some of the person's highlights to go back to: the same all day and others the next, those older than
a week first. The API, MCP and `otr` SHALL give them too, of one category when asked. Today SHALL NOT show any, nor a way to go
back over them.

#### Scenario: An old highlight

- **WHEN** a person who highlighted a sentence in March opens the memory in December
- **THEN** that sentence may be on its first page, with the title it is from

#### Scenario: Today

- **WHEN** a person with highlights opens Today
- **THEN** none of them is there, whatever they read or leave unread

#### Scenario: Too many asked for

- **WHEN** a script asks for a hundred highlights at once
- **THEN** the answer is 400

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks for the highlights of the day
- **THEN** the answer is 401

### Requirement: A note beside its words

The note on a highlight SHALL be in sight while reading, in the article and in its kept copy: in the margin level with
the words where the page has room, else under their paragraph. Choosing it SHALL open it to change. It SHALL not become
part of the text that is highlighted, copied or heard.

#### Scenario: Two notes on one line

- **WHEN** two highlights on the same line have a note each, on a wide screen
- **THEN** both are in the margin, one under the other

#### Scenario: On a phone

- **WHEN** a person opens an article with a note on a phone
- **THEN** the note is under the paragraph that holds its words

### Requirement: Where the memory opens

The memory SHALL open on one field to search it, three highlights given back, one on a phone, others every day, and its categories at the
top as shelves, each with the title of what came there last and its picture when it has one, without counts. The whole list,
what has no category, the routes and the galaxy SHALL be at its end. What is written in the field SHALL be found
there, in place of the rest. A shelf SHALL open the list, named after it, from which one action leads back, and choosing the memory again SHALL open it at its first page. Something kept, or a subject to ask about,
opened from elsewhere SHALL be shown at once. The API SHALL say what came last in each category at the top.

#### Scenario: A shelf

- **WHEN** a person chooses the shelf Home
- **THEN** the list shows what is kept under Home and below it, and Back gives the first page again

#### Scenario: Searching

- **WHEN** a person writes "heat" on the first page
- **THEN** what they kept about it takes the place of the highlights and the shelves, and clearing the field gives them back

#### Scenario: Nothing kept

- **WHEN** a person who kept nothing opens the memory
- **THEN** it says how something is kept, and a web page can be kept from there

### Requirement: Going back in the memory

Each page of the memory SHALL have its address under `/memory`: the first page, a category, something kept and a subject
asked about. Back, in the browser or on a phone, SHALL go one step at a time: from something kept to where it was opened,
from a list to the first page. Changing category in the list, or opening another kept thing beside it, SHALL not add a
step. What was searched on the first page SHALL still be there after opening something found.

#### Scenario: Back from a list

- **WHEN** a person opens a shelf, chooses another category and goes back in the browser
- **THEN** they are on the memory's first page

#### Scenario: Back from something kept

- **WHEN** a person opens something kept from a list and goes back
- **THEN** the list is there, and going back again gives the first page

#### Scenario: A reload

- **WHEN** a person reloads the page on a category
- **THEN** the same category is shown

### Requirement: Bringing in highlights

A signed-in person SHALL be able to bring into the memory what they highlighted on a Kindle, from the file it keeps, or in
Readwise, from the CSV it gives, and SHALL first see how many books it holds and how many highlights are new. What has no
address, such as a book, SHALL be one kept thing with its title and author, in a category named after where it comes from,
whose text is its highlights, each with its note and the day it was made. It SHALL be searched, asked about, put in routes and
given back as any other. A highlight made longer on a Kindle SHALL be there once, as it was last. An address in the file SHALL
be brought in as a saved link, with its highlights.

Bringing in the same file again SHALL add only what is new, and SHALL NOT bring back a highlight the person took away. It
SHALL be possible in the app, on the API and the CLI; an agent SHALL be able to bring in highlights it gives. The demo SHALL
bring in nothing.

#### Scenario: Seen first

- **WHEN** a person chooses the `My Clippings.txt` of their Kindle
- **THEN** they see how many books it has and how many highlights are new, and nothing is kept until they say so

#### Scenario: After another book

- **WHEN** the file is brought in again with highlights made since
- **THEN** only those are added, each to its book

#### Scenario: Another file

- **WHEN** the file is of no app Read knows
- **THEN** the server answers 400 and nothing is kept

#### Scenario: Signed out

- **WHEN** someone signed out sends a file
- **THEN** the server answers 401

### Requirement: Going back over highlights

From the memory and a category a person SHALL be able to go back over up to five highlights, one at a time, and say of
each whether it comes back soon, in a while or never. Soon SHALL be a week; in a while a month, then twice as long each time up
to a year; never SHALL keep the highlight in the memory. A sitting SHALL have an end and SHALL NOT say how many wait, how many days
were missed or in how many it was done. The API, MCP and `otr` SHALL do the same.

#### Scenario: In a while, twice

- **WHEN** a person answers "In a while" to a highlight, and again when it comes back
- **THEN** it rests thirty days the first time and sixty the second

#### Scenario: Not again

- **WHEN** a person answers "Not again"
- **THEN** the highlight is never given back, and is still in its article, in search and in the export

#### Scenario: Weeks away

- **WHEN** a person comes back after a month
- **THEN** they are offered a few highlights as on any day, and nothing says that others are late

### Requirement: Being asked before a highlight is shown

A person SHALL be able to hide words of a highlight, or write a question for it, and Read SHALL then show it covered, or the
question alone, until they ask to see it. A screen reader SHALL hear that words are hidden and SHALL NOT be told them. Those due
SHALL come first, up to half of what is given back. The first page of the memory SHALL NOT show them uncovered.

#### Scenario: Hidden words

- **WHEN** a person hides "change" in a highlight and it comes back in a sitting
- **THEN** its place is seen, the word is not, and one press shows it

#### Scenario: A word that is not there

- **WHEN** a script hides the ninetieth word of a highlight of ten
- **THEN** the answer is 400 and nothing changes

### Requirement: Sharing a page

A person SHALL share a page of something kept, at an address that cannot be guessed, that whoever has it reads without signing in.
The page SHALL have the title, the source, the author, the link, the note, and the highlights with their notes, as they are when it is
read, and SHALL NOT have the text, the category, the person's name, or anything that runs or loads. It SHALL ask search engines not
to list it. The person SHALL see that it is shared, give it another address, which ends the old one, and end it at once. Forgetting
the thing SHALL end its page. The public demo SHALL NOT share pages.

#### Scenario: Sharing

- **WHEN** a person shares a page of an article with a highlight and a note
- **THEN** whoever opens the address reads the title, the highlight and the note, and no other word of the article

#### Scenario: Ending

- **WHEN** the person ends the page, or asks for a new address
- **THEN** the old address answers 404, as one that never was

### Requirement: A highlight elsewhere

A person SHALL copy the highlights and notes of something kept as Markdown, and make a picture of a highlight with where it is
from, in the colours of their theme. The picture SHALL be made on the device.

#### Scenario: A picture

- **WHEN** a person chooses a picture of a highlight
- **THEN** they see it, with the title and the source, and can save it

### Requirement: Bringing in a large file

A signed-in person SHALL be able to bring in a file of up to 500 MB from the app and the CLI also when what is in front of the server
takes only small requests, with nothing to set and no other address to use. They SHALL see how much of a large file has been sent. A part that does not
arrive SHALL be sent again without sending the rest again. A file SHALL be sent once to be seen and brought in.
Bringing it in SHALL NOT fail when it takes longer than what is in front of the server waits for an answer.

What was sent SHALL be on the server for a short time only, and SHALL NOT stay after it was brought in or after a restart.

When something in front of the server refuses a file or answers in its place, the app SHALL say so, and SHALL NOT say that the server cannot be reached.

#### Scenario: Behind a proxy with a limit

- **WHEN** a person chooses a library of 215 MB and the proxy of their server takes requests of up to 100 MB
- **THEN** they see how much has been sent, then what is in it, and can bring it in

#### Scenario: A part is lost

- **WHEN** the connection drops for a moment while a file is sent
- **THEN** it goes on from there

#### Scenario: Longer than a proxy waits

- **WHEN** bringing in a library takes the server several minutes
- **THEN** the app waits for it, and says what was brought in

#### Scenario: Refused all the same

- **WHEN** what is in front of the server refuses even a small part
- **THEN** the app says that it was refused for its size before it reached Read

#### Scenario: Left for later

- **WHEN** what was sent is no longer on the server when the person says to bring it in
- **THEN** the app sends it again by itself

#### Scenario: A part out of place

- **WHEN** a program sends a part that would leave a hole in the file
- **THEN** the server answers 409 and the file stays as it was

#### Scenario: Signed out

- **WHEN** someone signed out sends a part of a file
- **THEN** the server answers 401
