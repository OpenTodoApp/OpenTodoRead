# ordering Specification

## Purpose
Search, labels and rules that order what arrives, without an AI unless a rule says what articles are about, and rules proposed from what a person skips.

## Requirements

### Requirement: Search

A person SHALL search the articles of the sources they follow and the articles they kept, by words in the title or
the text, ignoring case and accents: every word must be there, and the last one may be the start of a word. Words in
quotes SHALL match only together and in that order. A dash before a word or a quote SHALL leave out what has it.
`title:`, `author:` or `source:`, also in Italian, before a word or a quote SHALL look only there. Filters, with words or alone, SHALL ask for a kind
(`kind:`, also a book, a PDF or a video, which are articles too), a state (`is:`, also what was started and not finished), a
collection by its whole name (`collection:`), the site of its address and the parts of that site (`site:`), a length in minutes
(`minutes:`) and days (`before:`, `after:`, a date or the last days), also in Italian; a length that is not known SHALL NOT be
found; a dash SHALL turn a filter around, and commas between kinds, states, collections or sites SHALL ask for any of them. The search field SHALL offer them. A search
that names nothing SHALL leave out what is muted. Anything else a person
types SHALL be read as text. The lists, the API, MCP and `otr` SHALL read a search the same way.

#### Scenario: A word in the text

- **WHEN** a person searches "gopher" and an article they follow has "Gophers" in its text
- **THEN** the article is in the results, read or not

#### Scenario: Syntax is text

- **WHEN** a person searches `"); DROP`
- **THEN** the answer is a list, possibly empty, and nothing else happens

#### Scenario: Without a word

- **WHEN** a person searches `apple -recipe` and follows an article on Apple and one with an apple recipe
- **THEN** only the first is in the results

#### Scenario: Exact words of one source

- **WHEN** a person searches `"vision pro" source:verge`
- **THEN** the results are the articles of The Verge with those two words together

#### Scenario: Short and unread

- **WHEN** a person searches `is:unread minutes:<10`
- **THEN** the results are the unread articles that take less than 10 minutes

#### Scenario: A filter that is not one

- **WHEN** a person searches `before:sunset`
- **THEN** the results are the articles with the words "before" and "sunset"

#### Scenario: Books and PDFs

- **WHEN** a person searches `kind:book,pdf`
- **THEN** the results are what came from an EPUB or a PDF, and nothing else

#### Scenario: Unread in a collection

- **WHEN** a person searches `collection:"to cite" is:unread`
- **THEN** the results are the unread articles of the collection "To cite", and none of "To cite later"

#### Scenario: One site

- **WHEN** a person searches `site:arxiv.org`
- **THEN** an article at `export.arxiv.org` is in the results, and one at `notarxiv.org` is not

### Requirement: Labels

A person SHALL add and remove their own labels on an article, list the articles of a label, and see each label with
its count of unread articles.

#### Scenario: Listing a label

- **WHEN** a person labels an article "later" and opens the label "later"
- **THEN** the article is listed

### Requirement: Rules

A person SHALL make a rule of conditions and actions. An article that meets every condition SHALL get every action. A
condition looks for words in the title, the text, the author or any of them; or names sources, folders or kinds (article,
podcast, newsletter); one of its values is enough, and it MAY be turned around, so that none may be there. A condition MAY
also ask that the article take more or fewer minutes than a number, to read or to listen to; an article whose length is not
known SHALL NOT meet it. At least one condition SHALL say what to take. The actions are to mark read, to keep in the memory, to
put in a collection and to put off until tomorrow, the weekend or some day, and to put in the queue; a rule SHALL NOT both mark read and put off. An
article that is already put off SHALL keep its time.

A word to leave out SHALL be looked for in the whole text. A word SHALL be found inside longer words too, and a word in
quotes only as it is written. Case and accents SHALL NOT matter. A rule SHALL act on each new article as it arrives and,
when it is made or changed, on the person's unread articles, and SHALL count how many articles it matched.

A person SHALL pause a rule and start it again; paused it does nothing, and started again it SHALL act on what arrives from
then on.

The API, MCP and `otr` SHALL take and give all of this. They SHALL still take a rule as words, words to leave out, a field, a
source and one action, and give it so when that says all of it. A change in that form that does not name the words to leave out SHALL
keep them, and SHALL be refused when it would lose conditions or actions it cannot say.

#### Scenario: A new article

- **WHEN** a person has a rule "sponsor" in the title, mark read, and an article "Sponsored: a VPN" arrives
- **THEN** the article is read

#### Scenario: Made on what is there

- **WHEN** a person makes a rule that matches three unread articles
- **THEN** the answer says 3 and those articles are acted on

#### Scenario: But not these

- **WHEN** a person has a rule "apple" but not "recipe" and an article "Apple pie" arrives with "recipe" late in its text
- **THEN** nothing happens to the article

#### Scenario: Only as written

- **WHEN** a person has a rule `"AI"` in the title and an article "What she said" arrives
- **THEN** nothing happens to the article

#### Scenario: Rules made before

- **WHEN** a server is updated and has rules made before words could be left out or exact
- **THEN** each of them matches what it matched

#### Scenario: Several conditions and actions

- **WHEN** a person has a rule for podcasts longer than 40 minutes, put off until the weekend and in the collection "Long", and
  one of 60 minutes and one of 10 arrive
- **THEN** the first comes back on Saturday and is in "Long", and nothing happens to the second

#### Scenario: Paused

- **WHEN** a person pauses a rule, a matching article arrives, they start the rule again, and another arrives
- **THEN** only the second is acted on

#### Scenario: Someone who knows only the short form

- **WHEN** a script changes a rule of two actions by sending words, a field and one action
- **THEN** the answer is 409 and the rule stays as it was

#### Scenario: Only what to leave out

- **WHEN** a person makes a rule whose only condition is that the title does not contain a word
- **THEN** the answer is 400 and nothing is kept

### Requirement: Proposed rules

The reader SHALL propose, without a model, to mark read the articles of a source with a word in the title when, in
the last 30 days, at least five such articles were marked read without being opened and none was opened. A person
SHALL accept a proposal, which makes the rule, or decline it, after which it is not proposed again. A person SHALL be able to turn off, for every device, all that the app proposes above a list (these
rules and what the corrections of the five suggest), in Settings › Appearance, through the API, over MCP and with `otr`; the API
SHALL still give the proposals to who asks for them.

#### Scenario: Skipped and never opened

- **WHEN** a person marks read without opening six articles of one source with "Sponsor" in the title
- **THEN** a proposal to mark them read from now on is shown

#### Scenario: Declined

- **WHEN** a person declines a proposal
- **THEN** it is not proposed again

#### Scenario: Never asked

- **WHEN** a person turns the suggestions off
- **THEN** no list proposes a rule, or more or fewer of a source, until they turn them on

### Requirement: Building a rule

The rules page SHALL show the person's rules first, each in words, with a way to make another; when there is none it SHALL
offer some to start from. A person SHALL build a rule without a model, from blocks: conditions, then actions. They SHALL
see, before saving, how many articles of the last 30 days it would have matched, of how many, how many of them it would act on
at once, and the newest of them with the words found. A preview SHALL NOT save or change anything. A person SHALL change a
saved rule. Going back in the browser SHALL return from the builder to the list.

#### Scenario: Seeing before saving

- **WHEN** a person types "go" for the title while building a rule
- **THEN** the page says how many recent articles it would take and lists the newest, and no rule exists yet

#### Scenario: Changing a rule

- **WHEN** a person changes a rule's words to match an unread article
- **THEN** the rule is saved with the new words and that article is acted on

#### Scenario: No rule yet

- **WHEN** a person without rules chooses "Keep who you like"
- **THEN** the builder opens with an empty author condition and Keep chosen, and nothing is saved

### Requirement: Rules on what an article is about

Where an AI is set up, a condition of a rule SHALL be able to say, in up to 200 characters of the person's own words, what an article is
about, and MAY be turned around. The AI SHALL read the title and the start of each article that meets the other conditions, once, and the
rule SHALL act only on those it says fit; when it is not sure, declines or answers something else, the rule SHALL NOT act. When such a
rule is made or changed, the AI SHALL read the unread articles of the last 30 days, 200 at most, the newest. Articles SHALL wait while the
AI does not answer, and the rules page SHALL say how many wait. An article the person read meanwhile, and a rule changed, paused or
removed meanwhile, SHALL be left alone. What the rule did SHALL be undone on the article as for any rule, and the AI SHALL NOT do
anything but what the rule says. Without an AI such a rule SHALL be refused, and one made before SHALL wait and say so.

#### Scenario: No word says it

- **WHEN** a person has a rule "how data is stored", in the collection "Databases", and "Why SQLite is enough" arrives with six articles on funding
- **THEN** within some minutes only the first is in "Databases"

#### Scenario: Seen first

- **WHEN** a person builds such a rule
- **THEN** the page says how many articles of the last 30 days the AI would have read, and reads the newest 20 only when asked, or at once
  for a rule it has just written from a sentence

#### Scenario: The AI does not answer

- **WHEN** the provider is down as articles arrive
- **THEN** nothing happens to them, and they are read when it answers again

#### Scenario: No AI

- **WHEN** a script adds such a rule to a server without an AI
- **THEN** the answer is 409 and nothing is kept

#### Scenario: Signed out

- **WHEN** a request without a sign-in asks for a draft or a preview of a rule
- **THEN** the answer is 401 and no model is asked

### Requirement: Muting a subject

A person SHALL mute a subject, written as a search, for a day, a week, a month or until they end it. The unread articles
it finds, and those that arrive while it lasts, SHALL leave the lists, the unread counts and today's five, and SHALL NOT
be deleted nor marked read. Another RSS app SHALL NOT list them either. A search, a watcher and the page of a person or
subject SHALL still show them. An article the person opened, listened to, kept, put off or put in a collection
themselves SHALL NOT be hidden. When its time passes a mute SHALL end by itself, and the articles it hid SHALL NOT come
back among the unread. When the person ends it, they SHALL come back, unless another mute hides them. Muting the same
words again SHALL set the new end.

A person SHALL see what is muted, until when and how many articles each mute hides, and before muting how many
unread articles would leave the lists. The API, MCP and `otr` SHALL do the same. Only the person signed in or a token
of theirs SHALL reach it.

#### Scenario: An election for a week

- **WHEN** a person mutes "election" for a week and an article on the election arrives the next day
- **THEN** it is in no list and no count, and a search for "election" finds it, unread

#### Scenario: Among today's five

- **WHEN** one of today's five is on the subject just muted and the reader's signals chose them
- **THEN** it leaves the five and the next best takes its place

#### Scenario: Kept or put off

- **WHEN** an article put off until tomorrow is on a muted subject
- **THEN** it is in the list of what was put off, and among the unread tomorrow

#### Scenario: Named only in the page

- **WHEN** an article arrives as a title, and its page, read later, is on a muted subject
- **THEN** it leaves the lists then, unless it is among today's five already

#### Scenario: It ends by itself

- **WHEN** the week has passed
- **THEN** new articles on the election are shown, the mute is not listed any more, and those it hid are still only
  found by searching

#### Scenario: Ended by hand

- **WHEN** a person ends a mute that hides 14 articles
- **THEN** the 14 are unread in the lists again

#### Scenario: Nothing to look for

- **WHEN** a person mutes only words to leave out, or no words
- **THEN** the answer is 400 and nothing is muted

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks for what is muted or mutes a subject
- **THEN** the answer is 401

### Requirement: Rules on what is behind a paywall

A condition of a rule SHALL be able to say that an article is behind a paywall, as its own site declares on the article's page, and MAY be turned
around. For such a rule Read SHALL look at the page of each new article that meets the other conditions, and the rule SHALL act once the
page was looked at. When the rule is made or changed it SHALL act at once on the unread articles already known, and Read SHALL look at the others of the last 30 days,
200 at most, the newest. An article whose page does not open SHALL be neither behind a paywall nor not. An article the person read or opened meanwhile,
and a rule changed, paused or removed meanwhile, SHALL be left alone. The rules page SHALL say how many pages are still to look at.

Pages SHALL be reached with the rules of a source: public addresses only, unless the owner allows the local network, one at a time, with a
pause between two of the same site. A page that does not answer SHALL be asked for once more, an hour later. When the last ten pages of a source declared nothing, or did not open, Read SHALL take the next to be the
same and look at one a week. The public demo SHALL look at no page, and SHALL refuse such a rule.

#### Scenario: Marked as read

- **WHEN** a person has a rule "behind a paywall, in the folder News, mark read", and a newspaper in it publishes one article for subscribers and one free
- **THEN** within some minutes only the first is read

#### Scenario: Seen first

- **WHEN** a person builds such a rule
- **THEN** the page says how many articles it takes of those known, and how many pages nobody looked at, and looks at the newest ten only when asked

#### Scenario: A site that opens to no server

- **WHEN** the pages of a source answer 403
- **THEN** nothing happens to its articles, and after ten Read asks that site for one page a week

#### Scenario: On the demo

- **WHEN** a visitor of the public demo saves such a rule
- **THEN** the answer is 403 and nothing is kept

#### Scenario: Signed out

- **WHEN** a request without a sign-in previews such a rule
- **THEN** the answer is 401 and no page is asked for
