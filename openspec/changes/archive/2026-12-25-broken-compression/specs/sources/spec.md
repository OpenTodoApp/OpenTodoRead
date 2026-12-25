## ADDED Requirements

### Requirement: Broken compression

An answer whose gzip data is whole and passes its checksum SHALL be read, whatever bytes follow it. When it cannot be
unpacked, the address SHALL be asked once more without compression, unless the server answered with an error status, which
is then the error shown. When that fails too, the source's error SHALL say that the compression is broken, how many bytes
came, of what type and how they start.

#### Scenario: Bytes after the end

- **WHEN** a feed's gzip data is followed by bytes that are not gzip
- **THEN** its articles are read as usual, with one request

#### Scenario: Not gzip at all

- **WHEN** an answer is labelled gzip and is not, and the same address without compression is sound
- **THEN** its articles are read from the second answer

#### Scenario: Broken both times

- **WHEN** both answers cannot be unpacked
- **THEN** the source shows the error with the size, the type and the first bytes of what the server sent
