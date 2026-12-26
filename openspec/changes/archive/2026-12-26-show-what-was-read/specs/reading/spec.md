## MODIFIED Requirements

### Requirement: Nothing here yet

A list with nothing in it SHALL say so at its top and SHALL offer what fills it: with no source followed, adding one or
importing an OPML file. The list to read of a person who follows nothing SHALL instead ask, in place of the list and the
article, for the address of one site, and SHALL offer an OPML file and the newsletters of the mailbox; the address SHALL
be previewed before it is followed. While no article is open the article's column SHALL be empty when the list is, and SHALL show
the keys otherwise. When the five are gone through the page SHALL keep its greeting and, on a phone, the way to the sidebar; when
nothing else is unread and the person follows fewer than five sources, it SHALL offer to add one. Nothing SHALL promise
what depends on an AI that is not set up. When nothing is unread in a source or a folder, the list SHALL offer to show what
was read there.

#### Scenario: The first look

- **WHEN** a person has just made the account and follows nothing
- **THEN** the page asks which site they like to read, with a field for its address, and offers an OPML file and the
  newsletters of the mailbox

#### Scenario: Done, on a phone

- **WHEN** a person has gone through the five on a phone
- **THEN** the picture beside the greeting still opens the sidebar

#### Scenario: The first address

- **WHEN** they write the address of a site there
- **THEN** they see what the source would bring, and it is followed only when they say so

#### Scenario: All read

- **WHEN** a person opens a source with nothing unread and chooses to see what they have read
- **THEN** the list shows all the articles of that source
