## MODIFIED Requirements

### Requirement: Highlights and notes

A person SHALL be able to highlight words of a kept text, over as many sentences and blocks of it as they select, with an optional
note, change the note, and remove the highlight. A highlight SHALL be refused unless its words are in the kept text, whatever the spaces
between them; of several places, the one nearest where the person saw it SHALL be kept. What is offered for a selection SHALL be in view.

#### Scenario: Words not in the text

- **WHEN** a person highlights words the kept text does not contain
- **THEN** the server refuses it with 400

#### Scenario: Over paragraphs

- **WHEN** a person selects from the middle of a paragraph to the middle of a list two paragraphs below and highlights it
- **THEN** every word between is highlighted, and is there when they open the text again
