## MODIFIED Requirements

### Requirement: When a source's articles are read whole

For each source a person SHALL choose when Read takes the whole text from the article's page: when an article is opened
or kept (the default), as soon as it arrives, or never. With "as soon as it arrives" the articles of the last 30 days
SHALL be read in the background, one at a time and with a pause between two of the same site. With "never" only the
person asking for one article SHALL read its page. The choice SHALL be on the API, the MCP server and the CLI, for one
source or many.

#### Scenario: As soon as it arrives

- **WHEN** a person chooses "as soon as it arrives" for a source and a new article comes
- **THEN** its whole text is there before they open it, and search finds it

#### Scenario: Never

- **WHEN** a person chooses "never" for a source and opens a cut article of it
- **THEN** its page is not fetched, and the article offers to read it

#### Scenario: An unknown choice

- **WHEN** an agent sets a source to "sometimes"
- **THEN** the answer is 400 and nothing changes
