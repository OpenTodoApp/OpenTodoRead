## ADDED Requirements

### Requirement: A system with little

The program SHALL start as a user without rights on a Linux that has no `/proc`, no shell and no other program.

#### Scenario: Shared web hosting

- **WHEN** the program starts, by its path, where `/proc` does not exist
- **THEN** its health check passes, and it reads the PDFs a person brings
