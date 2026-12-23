## ADDED Requirements

### Requirement: Keeping a web page

A signed-in person SHALL be able to keep any web page by its address, whether or not they follow its site: its title,
author, site, date and whole text, read from the page as for an article and safe to show. It SHALL then be a kept thing
like any other, and its site SHALL NOT become a source. Addresses that differ only by tracking parameters, the place in
the page, the scheme or a last slash SHALL be one page. A page kept already SHALL be given back as it is, without asking
its site again. The page of an article the person may see SHALL be kept as that article; keeping an article whose page
was kept SHALL give that kept thing, and the article SHALL NOT be an echo of it.

A page whose text cannot be read SHALL be kept with its title, or the one given with it, and its address, SHALL say so,
and SHALL be read again when the person asks. It SHALL be possible in the app, on the API, the MCP server and the CLI.
A private address SHALL never be asked for, and the demo SHALL read no page.

#### Scenario: From elsewhere

- **WHEN** a person keeps `https://example.org/post?utm_source=mail` and does not follow example.org
- **THEN** its whole text is in the memory at `https://example.org/post`, search finds it, and there is no new source

#### Scenario: Kept already

- **WHEN** a person keeps the address of a page that is in the memory
- **THEN** they get that kept thing, and there is still one

#### Scenario: No text to read

- **WHEN** a person keeps a page behind a sign-in
- **THEN** its title and link are kept, it says that the text could not be read, and offers to try again

#### Scenario: Not an address

- **WHEN** what is given is not the address of a web page
- **THEN** the server answers 400

#### Scenario: Signed out

- **WHEN** someone signed out asks to keep a page
- **THEN** the server answers 401
