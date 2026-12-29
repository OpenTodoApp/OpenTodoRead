## ADDED Requirements

### Requirement: An address for newsletters

Read SHALL make, when asked, an address of the connected mailbox with a random part (`name+read-secret@domain`), one at
a time; making another, or ending it, SHALL end the one of before. Whoever writes to it SHALL be followed by itself in
the folder `Newsletter`, also when the letter has no List-Id or List-Unsubscribe, unless the person refused or stopped
following that sender.

#### Scenario: A letter to the address

- **WHEN** a sender never seen writes to the address
- **THEN** the sender becomes a source and the letter one of its articles

#### Scenario: Another address

- **WHEN** the person makes another address and a new sender writes to the one of before
- **THEN** the sender is not followed

#### Scenario: Stopped

- **WHEN** the person stops following a sender and it writes to the address again
- **THEN** it is not followed again
