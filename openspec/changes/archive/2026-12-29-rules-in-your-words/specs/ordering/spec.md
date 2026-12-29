## ADDED Requirements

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
