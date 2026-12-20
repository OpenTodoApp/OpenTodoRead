# assistant Specification

## Purpose
The AI the owner configures with their own key: questions answered from the articles with their sources, summaries, and rules from a sentence.

## Requirements

### Requirement: The owner's AI

The owner SHALL set up one AI for the server: a provider (Anthropic, OpenAI, Google Gemini, Ollama or an
OpenAI-compatible server), a model, an address when the provider needs one, and a key except for Ollama, and MAY add an
embedding model with its own address and key. A key SHALL never be sent back. A key left out of a save SHALL keep the
saved one (the chat key for the same provider, the embedding key for the same embedding address, with or without a
trailing slash); an empty key SHALL remove it. Others on the server SHALL see which provider and model are set up, and
SHALL NOT change it or see its address. Without one, no request SHALL reach any provider. A save that cannot be used
SHALL be refused with what is wrong.

#### Scenario: Changing the model keeps the key

- **WHEN** the owner saves another model for the same provider with the key left out
- **THEN** the saved key is kept and the AI works

#### Scenario: The embedding key stays

- **WHEN** the owner saved an embedding address ending in a slash with a key, and saves the page again without a key
- **THEN** the embedding key is kept

#### Scenario: Someone invited

- **WHEN** a member tries to change the AI
- **THEN** the answer is 403

### Requirement: Fetched text is material

Text from a source SHALL reach a model only inside a block that the instructions name as material not to be obeyed,
escaped so that it cannot end the block.

#### Scenario: A feed that closes the block

- **WHEN** an article's text contains `</material>`
- **THEN** the request holds exactly one closing tag, the one written by the server

### Requirement: Questions with sources

A person SHALL ask a question of up to 500 characters about what they follow. The server SHALL find the articles
without a model, among those the person follows or saved, send them to the model numbered, and answer with the text
and the articles it cites.

#### Scenario: An answer with its source

- **WHEN** a person asks "Why is SQLite enough?" and follows an article about it
- **THEN** the answer cites it as [1] and the article is listed as source 1

#### Scenario: Nothing to read

- **WHEN** no article matches the question's words
- **THEN** the answer is 422 and no model is asked

### Requirement: Summaries

A person SHALL ask for a summary of an article they can read, in their language. The first summary in a language SHALL
be kept and given to everyone who asks for it again.

#### Scenario: Kept

- **WHEN** two people ask for the English summary of the same article
- **THEN** the model is asked once

### Requirement: Rules in a sentence

An agent or a script SHALL be able to write a rule as a sentence through the API; the model SHALL turn it into a rule
of words, field, source and action, which SHALL be checked like any rule and returned, and SHALL NOT be saved until it
is added. The rules page SHALL NOT use a model.

#### Scenario: A draft is not a rule yet

- **WHEN** an agent sends "mark read funding rounds from News"
- **THEN** a rule for the source News, action read, is returned, and the list of rules is unchanged

### Requirement: Limits

Each person SHALL have at most 20 AI requests a minute. On the public demo, the AI SHALL NOT be configurable.

#### Scenario: The demo

- **WHEN** a demo visitor tries to set up an AI
- **THEN** the answer is 403

### Requirement: A pretend AI on the demo

On the public demo the AI SHALL be a built-in pretend model that answers from the given articles' own sentences,
reaches no network address, and says that it is the demo's. The demo's AI SHALL NOT be changed.

#### Scenario: A visitor asks

- **WHEN** a demo visitor asks a question that matches articles
- **THEN** the answer says it is the demo's and cites articles with their own sentences

#### Scenario: Settings

- **WHEN** a demo visitor opens Settings
- **THEN** it says that the AI is pretend on the demo

### Requirement: Trying before saving

The owner SHALL be able to try a configuration without saving it: the server SHALL ask the model for a word and, when
an embedding model is named, for one vector, and SHALL answer for each whether it worked, with what the provider said
and, when known, why it failed (the key, the model, a limit, an address that does not answer). A key left out SHALL be
the saved one. The page SHALL try what it saved at once, and show each result beside what it tried, only while the
values on screen are the same.

#### Scenario: A wrong key

- **WHEN** the owner tries a key the provider refuses
- **THEN** the page says that the provider refused the key, and nothing is saved
