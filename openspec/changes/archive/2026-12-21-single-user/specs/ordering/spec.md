## MODIFIED Requirements

### Requirement: Labels

A person SHALL add and remove their own labels on an article, list the articles of a label, and see each label with
its count of unread articles.

#### Scenario: Listing a label

- **WHEN** a person labels an article "later" and opens the label "later"
- **THEN** the article is listed

### Requirement: Rules

A person SHALL make a rule of words, a field (title, text, author or anywhere), a source or any source, and an action
(mark read, save, or label). A rule SHALL act on each new article as it arrives and, when it is made, on the person's
unread articles, and SHALL count how many articles it matched. Case and accents SHALL NOT matter.

#### Scenario: A new article

- **WHEN** a person has a rule "sponsor" in the title, mark read, and an article "Sponsored: a VPN" arrives
- **THEN** the article is read

#### Scenario: Made on what is there

- **WHEN** a person makes a rule that matches three unread articles
- **THEN** the answer says 3 and those articles are acted on
