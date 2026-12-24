## ADDED Requirements

### Requirement: Trying a request for the five

With the AI set up, a person SHALL be able to try what they ask for on today's articles before saving it: the reader SHALL
show the articles the AI would choose, why for each, which are not among today's five, and which of today's still to read
would leave. Trying SHALL NOT change the saved request nor today's five. Choosing again with the same request within ten
minutes SHALL take the articles shown, unless one was read, put off or refused since. The settings SHALL show where the
request is used, and a version rewritten from the corrections SHALL be put in the same field, to change, with a way back
to the text before; it SHALL NOT be saved until the person saves it. Without an AI the settings SHALL say that the
signals choose and lead to setting one up. Trying SHALL be on the API, the MCP server and the CLI.

#### Scenario: Tried, then used

- **WHEN** a person writes a request and tries it
- **THEN** they see the five it would choose, and today's five are as before
- **AND WHEN** they choose to use them today
- **THEN** the request is saved and today's five are those they saw

#### Scenario: Rewritten, then changed

- **WHEN** a person has their request rewritten with what their thumbs say
- **THEN** the new text is in the field, they can change it before saving, and one touch brings the old one back

#### Scenario: Nothing asked

- **WHEN** an empty request is tried and none is saved
- **THEN** the answer is 400 and says to write one first

#### Scenario: Signed out

- **WHEN** someone who is not signed in tries a request
- **THEN** the answer is 401
