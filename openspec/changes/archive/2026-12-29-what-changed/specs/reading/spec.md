## ADDED Requirements

### Requirement: What changed in an article

When the words of an article change after it came out, in its feed or on its page, Read SHALL keep what it said before, up
to ten versions with the first one always among them. The article SHALL say when it was edited and show, when asked, only the
paragraphs that changed, with the words that went and those that came told apart by more than their colour; the title too. It
SHALL start from the version the person read, or from the first one, and the person SHALL be able to choose another. An
article that changed after the person was at it SHALL say so in the lists until they open it. An edit SHALL NOT make an
article unread nor lose the place where the person stopped. What only counts something, such as comments, a change of markup
alone, and a feed that begins or stops giving its articles whole SHALL NOT count as edits. The text of a feed SHALL NOT be
compared with that of a page. An article whose text goes back to an old version SHALL be as it was then.

The page of an article read whole SHALL be looked at again once, a day after or later, only if the person opened, kept or put
off the article, and once more when its feed changes, with the same rules and addresses as the first time; one that cannot be read, or that gives much less than before,
SHALL change nothing. All of it SHALL be on the API, the MCP server and the CLI.

#### Scenario: A number put right

- **WHEN** a person read "Ten people were hurt" and the feed now says "Twelve people were hurt"
- **THEN** the article says **Edited** in its list, and opened it shows that paragraph with "Ten" struck through and "Twelve"
  underlined

#### Scenario: A page that changed

- **WHEN** a person opened an article that is read from its page, and a day later the page has another paragraph
- **THEN** the article has the new text, and shows the paragraph that was added

#### Scenario: Only the comments are counted

- **WHEN** a feed writes the number of comments under each article, and only that number changes
- **THEN** the article is not said to be edited

#### Scenario: A wall on the page

- **WHEN** the page looked at again only asks to subscribe
- **THEN** the text read before stays

#### Scenario: Signed out, or not there

- **WHEN** someone signed out asks what changed in an article
- **THEN** the answer is 401; for an article or a version that does not exist it is 404
