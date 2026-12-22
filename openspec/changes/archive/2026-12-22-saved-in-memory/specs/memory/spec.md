## ADDED Requirements

### Requirement: What was saved is kept

Read SHALL have one way to put an article aside for good, the memory. At its first start after an update from a version
that also saved articles, the server SHALL copy each saved article into the memory with its text and the day it was
saved, SHALL leave what was kept already as it is, and SHALL make rules that saved keep. The copies SHALL wait to be
placed until the person orders the memory, and SHALL NOT be sent to OpenTodo by themselves. The memory SHALL list what
it holds by the day it was kept, newest first. A request to save or to list what is saved SHALL be refused with where to
go instead.

#### Scenario: An update

- **WHEN** a person with 40 saved articles, 3 of them also kept with highlights, updates the server
- **THEN** the memory holds all 40 once, the 3 with their highlights, each on the day it was saved or kept

#### Scenario: An old script

- **WHEN** a script marks an article saved through the API
- **THEN** the answer is 400 and says that `POST /api/v1/memory` keeps an article
