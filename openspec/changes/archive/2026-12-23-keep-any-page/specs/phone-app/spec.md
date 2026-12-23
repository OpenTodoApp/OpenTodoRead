## MODIFIED Requirements

### Requirement: Sharing to Read and going back
Text or a link shared to the app SHALL open the web app's `/share` sheet with it. The system Back SHALL first close an
open article, then leave the app.

#### Scenario: Sharing a link
- **WHEN** another app shares `https://example.com/post` to Read
- **THEN** Read opens `/share?url=…` and offers to keep the page, to follow the site, to ask what the person knows, or to search

#### Scenario: Back from an article
- **WHEN** an article is open and the person goes back
- **THEN** the article closes and the list is shown
