# ordering Specification

## Purpose
Search, labels and rules that order what arrives without any AI, and rules proposed from what a person skips.

## Requirements

### Requirement: Search

A person SHALL search the articles of the sources they follow and the articles they kept, by words in the title or
the text, ignoring case and accents: every word must be there, and the last one may be the start of a word. Words in
quotes SHALL match only together and in that order. A dash before a word or a quote SHALL leave out what has it.
`title:`, `author:` or `source:`, also in Italian, before a word or a quote SHALL look only there. Anything else a person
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

### Requirement: Labels

A person SHALL add and remove their own labels on an article, list the articles of a label, and see each label with
its count of unread articles.

#### Scenario: Listing a label

- **WHEN** a person labels an article "later" and opens the label "later"
- **THEN** the article is listed

### Requirement: Rules

A person SHALL make a rule of words, a field (title, text, author or anywhere), a source or any source, and an action
(mark read, keep in the memory, or label). One of the words is enough. A rule MAY have words to leave out: an article
with one of them in that field, anywhere in its whole text, SHALL NOT be acted on. A word SHALL be found inside longer
words too, and a word in quotes only as it is written. A change that does not name the words to leave out SHALL keep
them. A rule SHALL act on each new article as it arrives and, when it is made, on the person's
unread articles, and SHALL count how many articles it matched. Case and accents SHALL NOT matter.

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

### Requirement: Proposed rules

The reader SHALL propose, without a model, to mark read the articles of a source with a word in the title when, in
the last 30 days, at least five such articles were marked read without being opened and none was opened. A person
SHALL accept a proposal, which makes the rule, or decline it, after which it is not proposed again.

#### Scenario: Skipped and never opened

- **WHEN** a person marks read without opening six articles of one source with "Sponsor" in the title
- **THEN** a proposal to mark them read from now on is shown

#### Scenario: Declined

- **WHEN** a person declines a proposal
- **THEN** it is not proposed again

### Requirement: Building a rule

A person SHALL build a rule on the rules page without a model: words, where, source and action, and SHALL see, before
saving, how many articles of the last 30 days it would have matched and the newest of them. A preview SHALL NOT save
or change anything. A person SHALL change a saved rule; the changed rule SHALL act on their unread articles like a new
one.

#### Scenario: Seeing before saving

- **WHEN** a person types "go" for the title while building a rule
- **THEN** the page says how many recent articles it would take and lists the newest, and no rule exists yet

#### Scenario: Changing a rule

- **WHEN** a person changes a rule's words to match an unread article
- **THEN** the rule is saved with the new words and that article is acted on
