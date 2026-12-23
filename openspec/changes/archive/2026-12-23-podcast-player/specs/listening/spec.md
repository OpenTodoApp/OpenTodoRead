## ADDED Requirements

### Requirement: An episode goes on while reading

An episode that plays SHALL go on while the person opens other articles, other pages and the settings, with a player in
view that says which episode it is and how far, pauses it, skips ahead and opens its page. On a computer it SHALL also
skip back, move to any point, change the speed and close. It SHALL cover nothing a person can press, and SHALL be there
only while an episode is in it. An episode heard to the end SHALL leave the player.

#### Scenario: Reading something else

- **WHEN** an episode plays and the person opens another article, then the settings
- **THEN** the sound does not stop, and the player stays in view

#### Scenario: Back to the episode

- **WHEN** the person presses the episode's name in the player, on any page
- **THEN** the episode's page opens, and the sound does not stop

#### Scenario: Another episode

- **WHEN** the person plays another episode
- **THEN** it takes the player, and the place in the first one is kept

### Requirement: Skipping and speed

A person SHALL be able to skip back 15 seconds and ahead 30, and to choose the speed among 0.8 and 2 times. The device
SHALL keep the speed for the next episodes.

#### Scenario: Faster, also tomorrow

- **WHEN** a person chooses 1.5 and later plays another episode on the same device
- **THEN** it plays at 1.5

### Requirement: Controls of the device

Where the browser allows it, the lock screen, the media keys and the headphones SHALL show the episode and its source,
and SHALL pause, play, skip and move it.

#### Scenario: From the lock screen

- **WHEN** a phone's screen is locked while an episode plays in its browser
- **THEN** the lock screen names the episode, and can pause it and skip

### Requirement: The last episode is at hand

When the app opens, the player SHALL hold the last episode half heard, still, when it was heard in the last 7 days and
the player was not closed on that device after it. When the person comes back to the app while the player is still, it
SHALL take the place another device reached.

#### Scenario: From the phone to the computer

- **WHEN** a person stops an episode at 31 minutes on the phone and opens Read on the computer
- **THEN** the player holds the episode at 31 minutes, and one press goes on

#### Scenario: Closed

- **WHEN** a person closes the player and opens Read again on the same device
- **THEN** there is no player, and the episode still goes on from its place when played

### Requirement: Opening an episode is not hearing it

Opening an episode SHALL NOT mark it read where it can be played: it is read once heard to the end, or when the person
says so.

#### Scenario: Only a look

- **WHEN** a person opens an unread episode and goes back without playing it
- **THEN** it is still unread

### Requirement: Lists say what is left

A list SHALL show an episode with headphones and how long it lasts, or how much is left when it is half heard, and never
the minutes to read its notes.

#### Scenario: Half heard

- **WHEN** 31 of the 54 minutes of an episode are heard
- **THEN** its row says that 23 minutes are left
