## ADDED Requirements

### Requirement: Every podcast heard at once
The person SHALL be able to mark heard, from the podcasts' place, the new episodes of every podcast or of one folder, and from a folder that
has articles too those of that folder. Read SHALL first say how many they are. It SHALL leave the articles as they are, and marking
the articles of a folder read SHALL leave its episodes.

#### Scenario: After weeks away
- **WHEN** a person marks the episodes of every podcast heard
- **THEN** none is new any more, and no article was marked read

#### Scenario: One folder
- **WHEN** they choose a folder in the question
- **THEN** only the episodes of its podcasts are marked heard
