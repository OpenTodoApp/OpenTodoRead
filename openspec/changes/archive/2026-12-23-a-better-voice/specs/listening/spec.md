## ADDED Requirements

### Requirement: A better voice

Read SHALL be able to have an article said by the text-to-speech service the person set up, a provider or a server of theirs. It
SHALL do so only when asked for that article, one article at a time, and SHALL say before starting how much text goes where, for
about how long a sound, and that it may cost money. The sound SHALL be made once and kept on the server, play in the
same player from the paragraph the person is at, follow the text, and share its place. A device that has room for it
SHALL keep it, to play it without a network. It SHALL be removable, and SHALL NOT be offered for a text that changed since. Without a service
nothing SHALL be offered, and the device's own voice SHALL work as before. The app, the API, MCP and `otr` SHALL start it, stop it, remove it and say how
far it got; only the signed-in person SHALL choose the service. On the public demo there SHALL be none of it.

#### Scenario: Asked for

- **WHEN** a person asks to hear an article in a better voice
- **THEN** Read says how many characters go to that service, and sends nothing until they confirm

#### Scenario: Without a network

- **WHEN** they open the article on a device that has its sound, without a network, and press the headphones
- **THEN** it plays

#### Scenario: From a paragraph

- **WHEN** they press a paragraph while it plays
- **THEN** it goes on from the start of that paragraph

#### Scenario: It stops half way

- **WHEN** the service refuses after some paragraphs, and they go on later
- **THEN** those paragraphs are not sent again

#### Scenario: Another text

- **WHEN** the whole article comes from its page after its sound was made from the feed's text
- **THEN** that sound is not played, and another can be made
