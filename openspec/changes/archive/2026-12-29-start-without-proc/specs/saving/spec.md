## MODIFIED Requirements

### Requirement: A file made to break its reader

A PDF SHALL be read by a process apart, with none of the server's settings, for at most two minutes and one gigabyte. Where that process
cannot be started, a PDF SHALL be refused and SHALL NOT be read by the server itself.

#### Scenario: It never ends

- **WHEN** reading a PDF takes longer
- **THEN** that process ends, the answer says that the file cannot be read, and the server goes on

#### Scenario: No process apart

- **WHEN** the system does not let the server start its own program again
- **THEN** the answer says that this server cannot read PDFs, and other files are read as before
