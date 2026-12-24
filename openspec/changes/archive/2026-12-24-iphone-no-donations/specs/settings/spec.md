## MODIFIED Requirements

### Requirement: About the project

Settings › About SHALL show the version the server runs and link to the documentation, the website, the source code,
the issues, the community, and the maintainer's Buy Me a Coffee and GitHub Sponsors pages. Inside the iPhone app it
SHALL NOT show the last two, which Apple may take for purchases outside its store. The app SHALL load nothing from
those addresses.

#### Scenario: Supporting the project

- **WHEN** a person opens Settings › About in a browser or in the Android app
- **THEN** the Buy Me a Coffee and GitHub Sponsors buttons are there, each opening its page in a new tab

#### Scenario: Inside the iPhone app

- **WHEN** a person opens Settings › About in the iPhone app
- **THEN** the two buttons are not there, and everything else is
