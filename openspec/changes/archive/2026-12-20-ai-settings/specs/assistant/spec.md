## MODIFIED Requirements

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

## ADDED Requirements

### Requirement: Trying before saving

The owner SHALL be able to try a configuration without saving it: the server SHALL ask the model for a word and, when
an embedding model is named, for one vector, and SHALL answer for each whether it worked, with what the provider said
and, when known, why it failed (the key, the model, a limit, an address that does not answer). A key left out SHALL be
the saved one. The page SHALL try what it saved at once, and show each result beside what it tried, only while the
values on screen are the same.

#### Scenario: A wrong key

- **WHEN** the owner tries a key the provider refuses
- **THEN** the page says that the provider refused the key, and nothing is saved
