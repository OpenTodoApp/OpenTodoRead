## ADDED Requirements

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
