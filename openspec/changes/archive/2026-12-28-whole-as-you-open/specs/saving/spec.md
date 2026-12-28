## MODIFIED Requirements

### Requirement: The browser extension

The extension SHALL save the page in front of the person when they press its button, then offer to keep it and to highlight the words
selected. It SHALL see no other page but those the person opens on the sites they chose for whole articles, and SHALL talk only to the
server the person named, with a token kept in that browser alone.

#### Scenario: Selected words

- **WHEN** a person selects a sentence, presses the button and chooses to highlight
- **THEN** the page is kept in the memory with that sentence highlighted

## ADDED Requirements

### Requirement: Whole as the person opens it

A person SHALL be able to choose, site by site and off at first, that the extension gives Read the articles they open there as they see
them, and to stop. The article Read has at that address SHALL get the text when it is longer than its own. Nothing else SHALL be saved, put
in Later or marked read, and an article whose source or person wants the feed's text SHALL stay as it is. The extension SHALL open no
page by itself, and SHALL send no cookie or password. The app SHALL show the whole text when the person comes back to the article.

#### Scenario: A newsletter the person pays for

- **WHEN** a person signed in to a site they chose opens an article whose feed gives only the first lines
- **THEN** the article has its whole text in Read, and is where it was

#### Scenario: Not an article of theirs

- **WHEN** they open a page of that site that Read does not have
- **THEN** nothing is saved

#### Scenario: Signed out

- **WHEN** the page shows less than Read has
- **THEN** the article keeps the longer text
