## ADDED Requirements

### Requirement: An AI with the owner's key

The owner SHALL set up one AI for the server: a provider (Anthropic, OpenAI, Google Gemini, Ollama or an OpenAI-
compatible server), a model, an address when the provider needs one, and a key except for Ollama, and MAY add an
embedding model with its own address and key. A key SHALL never be sent back. A key left out of a save SHALL keep the
saved one (the chat key for the same provider, the embedding key for the same embedding address, with or without a
trailing slash); an empty key SHALL remove it. Without one, no request SHALL reach any provider. A save that cannot be
used SHALL be refused with what is wrong.

#### Scenario: Changing the model keeps the key

- **WHEN** the owner saves another model for the same provider with the key left out
- **THEN** the saved key is kept and the AI works

#### Scenario: The embedding key stays

- **WHEN** the owner saved an embedding address ending in a slash with a key, and saves the page again without a key
- **THEN** the embedding key is kept

#### Scenario: A token

- **WHEN** a token is used to change the AI
- **THEN** the answer is 403


## MODIFIED Requirements

### Requirement: Summaries

A person SHALL ask for a summary of an article they can read, in their language. The first summary in a language SHALL
be kept and given again to whoever asks for it.

#### Scenario: Kept

- **WHEN** the English summary of an article is asked for twice
- **THEN** the model is asked once

### Requirement: Limits

A server SHALL make at most 20 AI requests a minute for its person. On the public demo, the AI SHALL NOT be
configurable.

#### Scenario: The demo

- **WHEN** a demo visitor tries to set up an AI
- **THEN** the answer is 403

## REMOVED Requirements

### Requirement: The owner's AI

**Reason**: It spoke of other people on the server.
**Migration**: Replaced by "An AI with the owner's key".
