## MODIFIED Requirements

### Requirement: Rules

A person SHALL make a rule of conditions and actions. An article that meets every condition SHALL get every action. A
condition looks for words in the title, the text, the author or any of them; or names sources, folders or kinds (article,
podcast, newsletter); one of its values is enough, and it MAY be turned around, so that none may be there. A condition MAY
also ask that the article take more or fewer minutes than a number, to read or to listen to; an article whose length is not
known SHALL NOT meet it. At least one condition SHALL say what to take. The actions are to mark read, to keep in the memory, to
put in a collection and to put off until tomorrow, the weekend or some day; a rule SHALL NOT both mark read and put off. An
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
