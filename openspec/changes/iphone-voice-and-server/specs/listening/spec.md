## ADDED Requirements

### Requirement: Heard in silent mode
In the iPhone app an article read aloud by the device's voice SHALL be heard with the silent switch on, as an episode is. Its voices, its
speed and the words shown as they are said SHALL be those of a browser's voice. The text SHALL go to nobody but the phone.

#### Scenario: The switch is on
- **WHEN** a person whose iPhone is in silent mode has an article read aloud in the app
- **THEN** it is heard

#### Scenario: A call
- **WHEN** a call takes the sound of the phone
- **THEN** the player shows that it is paused, and goes on from the same sentence when asked
