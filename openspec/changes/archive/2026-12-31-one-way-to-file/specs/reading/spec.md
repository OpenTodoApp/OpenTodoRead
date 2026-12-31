## MODIFIED Requirements

### Requirement: Dragging an article to file it

On a computer a person SHALL file an article by dragging it from a list with a mouse or a pen. While it is held, the
sidebar's place SHALL show when to read it, the collections, a new collection, and the memory, with a
tick on where it is already. A drop SHALL be undoable, and Escape SHALL let the article go unchanged. Everything a drag
does SHALL also be possible without dragging.

#### Scenario: To a time

- **WHEN** a person drags an article onto "When I have time"
- **THEN** it is under Later, as from the card's menu

#### Scenario: From a collection to another

- **WHEN** a person looks at a collection and drags one of its articles onto another
- **THEN** it is in the other and leaves the one shown, and undoing it puts it back

#### Scenario: Out of a collection

- **WHEN** a person drags an article onto a collection it is in
- **THEN** it leaves that collection

#### Scenario: To a category of the memory

- **WHEN** a person drags an article they kept onto a collection that was a category
- **THEN** it is in that collection, and stays in the memory and in its others

#### Scenario: To the memory

- **WHEN** a person drags an article onto Keep
- **THEN** it is kept, and one kept already stays as it is

#### Scenario: Back now

- **WHEN** a person drags an article that is put off onto "Now", or chooses it in the menu of Later
- **THEN** it is among the unread again
