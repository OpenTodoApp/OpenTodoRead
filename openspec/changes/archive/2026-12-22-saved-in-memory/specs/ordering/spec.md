## MODIFIED Requirements

### Requirement: Search

A person SHALL search the articles of the sources they follow and the articles they kept, by words in the title or
the text, ignoring case and accents, with the last word matching as a prefix. Text a person types SHALL NOT be read as
search syntax.

#### Scenario: A word in the text

- **WHEN** a person searches "gopher" and an article they follow has "Gophers" in its text
- **THEN** the article is in the results, read or not

#### Scenario: Syntax is text

- **WHEN** a person searches `"); DROP`
- **THEN** the answer is a list, possibly empty, and nothing else happens

### Requirement: Rules

A person SHALL make a rule of words, a field (title, text, author or anywhere), a source or any source, and an action
(mark read, keep in the memory, or label). A rule SHALL act on each new article as it arrives and, when it is made, on the person's
unread articles, and SHALL count how many articles it matched. Case and accents SHALL NOT matter.

#### Scenario: A new article

- **WHEN** a person has a rule "sponsor" in the title, mark read, and an article "Sponsored: a VPN" arrives
- **THEN** the article is read

#### Scenario: Made on what is there

- **WHEN** a person makes a rule that matches three unread articles
- **THEN** the answer says 3 and those articles are acted on
