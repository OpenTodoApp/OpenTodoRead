## MODIFIED Requirements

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
