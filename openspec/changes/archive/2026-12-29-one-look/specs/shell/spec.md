## MODIFIED Requirements

### Requirement: The phone's look

Below 1024 px a screen SHALL look like a screen of OpenTodo's phone app: a page as
light as the paper of an article, its title in the serif of the articles, the rows of a list on the page itself with a
hairline between them, and the menu at the end of the first line, so that every title starts where the page does. Only the
settings SHALL be rounded groups on a ground a step darker. What lies at the foot SHALL cover the page under it, with no line
showing between the bars. An article's card SHALL
show its source and when on one quiet line, its title, and up to two lines of the article, and SHALL NOT show a "New"
badge, the source's coloured dot or label pills. In the list of one source it SHALL not repeat the source. No hint about swiping SHALL stay on the screen. Holding a card SHALL open its sheet with the reasons and the actions,
and a screen reader SHALL still reach that sheet by a button. At 1024 px and wider the pages SHALL have the same look, and every page of a kind SHALL start its title at the same place.

#### Scenario: Today on a phone

- **WHEN** a person opens Read on a phone
- **THEN** they see the day, a greeting and their picture, which opens the sidebar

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
- **THEN** a list, the sources and the statistics are on the same light page as Today, with a title in the same serif and hairlines between rows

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
