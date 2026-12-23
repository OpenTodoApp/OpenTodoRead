## MODIFIED Requirements

### Requirement: The whole article

When the text a feed gave for an article is missing, only a few lines, or ends as cut text does, opening the article
SHALL show the feed's text at once and read the rest from the article's page, in the same place. The page SHALL be
reached with the rules of a source: public addresses only, unless the owner allows the local network. Its text SHALL be
made safe like a feed's, without the page's menus, ads and forms, with its images through the server. It SHALL be used
only when it is longer than the feed's; when it does not contain the feed's text, that SHALL stay above it. It SHALL be
kept with the article, and search, similar articles, questions and summaries SHALL use it. The five of today and
what is put off SHALL be read ahead. The public demo SHALL read no page, and SHALL say so at the end of a cut article. A person SHALL be able to read any article from its page, and to go back to the feed's text, after which
Read SHALL NOT take the page again by itself. All of it SHALL be on the API, the MCP server and the CLI.

#### Scenario: A cut article

- **WHEN** a person opens an article whose feed gave two lines and "[…]"
- **THEN** they see the two lines, then the whole article in their place, and a line at its end says it is from the page

#### Scenario: Found by a word of the page

- **WHEN** a person searches a word that is only in the page's text of an article read whole
- **THEN** the article is found

#### Scenario: A comment on a link

- **WHEN** the feed's text is the author's own comment and the link leads to another text
- **THEN** the comment stays above the page's text

#### Scenario: A page that cannot be read

- **WHEN** the page does not answer, is not a page, or says no more than the feed
- **THEN** the feed's text stays, a line says so, and the person can open the original or try again

#### Scenario: Back to the feed's text

- **WHEN** a person chooses the feed's text
- **THEN** it is shown, searched and kept again, and opening the article later does not read the page

#### Scenario: A private address

- **WHEN** an article links to an address on a private network and the owner did not allow it
- **THEN** no request reaches it and the feed's text stays

#### Scenario: Signed out, or the demo

- **WHEN** someone signed out asks to read an article's page
- **THEN** the answer is 401; on the public demo it is 403 and no page is fetched

#### Scenario: On the demo

- **WHEN** a visitor of the demo opens an article its feed cut
- **THEN** no page is fetched, and a line says that one's own Read shows the whole article there
