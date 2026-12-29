## ADDED Requirements

### Requirement: Posts of Bluesky and Mastodon

For a feed of an account of Bluesky or Mastodon, Read SHALL ask the network for the account's posts and make its articles from them. The
posts that go on from one of the same person within a day SHALL be one article, under the first. A later one SHALL be an article of its
own that quotes the post it goes on from. A quoted post SHALL be shown inside, with who wrote it and a link. A post that its author or
the network covers with a warning SHALL be named by the warning and open only when asked, and its pictures SHALL NOT stand in lists.
Reposts and answers to others SHALL be left out. When the network does not answer, the articles SHALL be those of the feed, under the
same identities, and nothing older than the feed's own articles SHALL be added.

The page of a feed made on Bluesky SHALL be followed as a source, whose articles name their author.

#### Scenario: A thread

- **WHEN** an account writes three posts, each answering the one before, within an hour
- **THEN** Read has one article with the three texts, titled as the first

#### Scenario: The network does not answer

- **WHEN** Mastodon refuses the question and the account's feed still works
- **THEN** the source is fetched, with the posts as the feed gives them

### Requirement: Following whom an account follows

Read SHALL list the accounts that a public account of Bluesky or Mastodon follows, up to a thousand, saying which are followed already
and how many are of networks without a feed, and SHALL follow only those the person chose, or all when asked. When an account hides
whom it follows, Read SHALL say so. The import of sources SHALL also take the list of accounts that Mastodon and YouTube let a person
download. These routes SHALL be closed on the public demo.

#### Scenario: Choosing among them

- **WHEN** a person looks at their own Mastodon account in Add a source, asks whom it follows and picks two
- **THEN** the two are sources in the folder they gave, and the others are not
