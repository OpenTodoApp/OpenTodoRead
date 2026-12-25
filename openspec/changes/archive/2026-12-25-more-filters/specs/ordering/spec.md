## MODIFIED Requirements

### Requirement: Search

A person SHALL search the articles of the sources they follow and the articles they kept, by words in the title or
the text, ignoring case and accents: every word must be there, and the last one may be the start of a word. Words in
quotes SHALL match only together and in that order. A dash before a word or a quote SHALL leave out what has it.
`title:`, `author:` or `source:`, also in Italian, before a word or a quote SHALL look only there. Filters, with words or alone, SHALL ask for a kind
(`kind:`, also a book, a PDF or a video, which are articles too), a state (`is:`, also what was started and not finished), a
collection by its whole name (`collection:`), the site of its address and the parts of that site (`site:`), a length in minutes
(`minutes:`) and days (`before:`, `after:`, a date or the last days), also in Italian; a length that is not known SHALL NOT be
found; a dash SHALL turn a filter around, and commas between kinds, states, collections or sites SHALL ask for any of them. The search field SHALL offer them. A search
that names nothing SHALL leave out what is muted. Anything else a person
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

#### Scenario: Short and unread

- **WHEN** a person searches `is:unread minutes:<10`
- **THEN** the results are the unread articles that take less than 10 minutes

#### Scenario: A filter that is not one

- **WHEN** a person searches `before:sunset`
- **THEN** the results are the articles with the words "before" and "sunset"

#### Scenario: Books and PDFs

- **WHEN** a person searches `kind:book,pdf`
- **THEN** the results are what came from an EPUB or a PDF, and nothing else

#### Scenario: Unread in a collection

- **WHEN** a person searches `collection:"to cite" is:unread`
- **THEN** the results are the unread articles of the collection "To cite", and none of "To cite later"

#### Scenario: One site

- **WHEN** a person searches `site:arxiv.org`
- **THEN** an article at `export.arxiv.org` is in the results, and one at `notarxiv.org` is not
