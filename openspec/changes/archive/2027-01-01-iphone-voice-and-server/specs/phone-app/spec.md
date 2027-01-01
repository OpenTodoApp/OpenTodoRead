## ADDED Requirements

### Requirement: Another server
In the phone apps the demo SHALL offer the person's own server, on its first page and in the line at the top, and the pages for signing in
SHALL offer to change server. Choosing it SHALL bring back the app's first page, which asks for an address, and SHALL forget
what the app held of the server before. In a browser, and in an app too old for it, neither SHALL be shown.

#### Scenario: After the demo
- **WHEN** a person who tried the demo in the app chooses "Use your own server"
- **THEN** the app asks for the address of a server, and opens it from then on

#### Scenario: A wrong server
- **WHEN** a person on the page for signing in of another server chooses "Change server"
- **THEN** the app asks for the address again
