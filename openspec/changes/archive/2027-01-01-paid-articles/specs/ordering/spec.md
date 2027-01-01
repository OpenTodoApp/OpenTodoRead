## ADDED Requirements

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
