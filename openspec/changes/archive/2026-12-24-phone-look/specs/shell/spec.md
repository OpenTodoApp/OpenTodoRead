## MODIFIED Requirements

### Requirement: Phone tab bar

Below 1024 px the app SHALL show a floating bar at the bottom, as OpenTodo's, with Today, Everything, Memory and
Sources as icons whose names a screen reader reads, the current one marked, and a round button that opens the search, which also asks the AI when it is set up.
The bar SHALL hide while an article is open and leave room under the content so nothing is hidden behind it. The menu
button at the top of a screen SHALL open the sidebar as a drawer, for watchers, collections and the settings.

#### Scenario: Going to the memory

- **WHEN** a person on a phone taps Memory in the bar
- **THEN** the memory is shown and Memory is the marked tab

#### Scenario: Searching from the bar

- **WHEN** a person on a phone taps the round button
- **THEN** the search field shows at the top of the list with the keyboard on it

#### Scenario: Reading hides the bar

- **WHEN** a person on a phone opens an article
- **THEN** the bar is not shown until they go back

## ADDED Requirements

### Requirement: The phone's look

Below 1024 px a screen SHALL look like a screen of OpenTodo's phone app: a ground a step darker than the canvas in light
and in dark, the rows of a list in rounded groups on it with a hairline between rows, a small muted label over a group,
and at the top a bar with the menu and the help, then the title large with a line under it. An article's card SHALL
show its source and when on one quiet line, its title, and up to two lines of the article, and SHALL NOT show a "New"
badge, the source's coloured dot or label pills. No hint about swiping SHALL stay on the screen. Holding a card SHALL open its sheet with the reasons and the actions,
and a screen reader SHALL still reach that sheet by a button. At 1024 px and wider nothing SHALL change.

#### Scenario: Today on a phone

- **WHEN** a person opens Read on a phone
- **THEN** they see the menu and the help, the title large, the day under it, and the five in one rounded group

#### Scenario: A card on a phone

- **WHEN** an unread article from a feed with a summary is in a list on a phone
- **THEN** its card shows the source and when, the title in bold and two lines of the summary, and no "New" badge

#### Scenario: Holding a card

- **WHEN** a person holds a finger on a card without moving it
- **THEN** the card's sheet opens, and lifting the finger does not open the article

#### Scenario: An article on a phone

- **WHEN** a person opens an article on a phone
- **THEN** the bar above it holds back, listening when there is something to hear, the text's look and More, and More
  opens the other actions by name (summarise, send to OpenTodo, more or less like this, read or unread, the original)
  in a sheet from the bottom

#### Scenario: Sources on a phone

- **WHEN** a person on a phone opens Sources and every source fetches
- **THEN** no group of zero is shown, and the boxes to choose several sources show only after they tap Select

#### Scenario: On a computer

- **WHEN** the window is 1024 px wide or wider
- **THEN** the list, the cards and Today look as before

#### Scenario: A phone answers the finger
- **WHEN** a person keeps an article, holds a card, swipes a card past its threshold or changes tab in the phone app
- **THEN** the phone gives a short haptic: through the bridge (`{v:1, kind:"haptic", feel}`, feel `tick`, `success` or `selection`) in the Android and iPhone apps, and a short vibration in a browser that has one

#### Scenario: Pull to refresh
- **WHEN** a person pulls a phone list down from its top with a finger and lets go past the threshold
- **THEN** a round mark follows the finger, the sources are asked for what is new, and the list and the counts are read again; a sideways move, a scroller inside the page, a text field, a selection or an open dialog leaves the gesture alone, and a mouse or a computer never starts it

#### Scenario: Settings, dialogs, search and empty lists on a phone
- **WHEN** a person on a phone opens the settings, a dialog, the search or a list with nothing in it
- **THEN** the settings sit in rounded groups on the grey ground under a large title, with a back button a finger can
  hit; every dialog comes from the bottom as a sheet with a handle; the search has "Cancel" beside it; and an empty list
  says why, centred under an icon

