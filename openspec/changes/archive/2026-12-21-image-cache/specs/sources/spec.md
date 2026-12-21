## MODIFIED Requirements

### Requirement: Content is safe and private

Articles SHALL be shown without scripts, styles, frames or event handlers, with links that send no referrer, and with
images loaded through this server. The server SHALL keep the images it fetched on disk, up to 256 MB, dropping those
used least recently, so that a site is not asked again for an image it already gave.

#### Scenario: An image

- **WHEN** an article has an image
- **THEN** the browser loads it from this server, which fetches it only with a valid signature

#### Scenario: The same image again

- **WHEN** an image the server fetched is asked for again
- **THEN** the server answers from its disk and the site is not asked
