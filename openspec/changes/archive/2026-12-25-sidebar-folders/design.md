# Design

- **Part of the appearance** (`sidebarFolders` in `/api/v1/appearance`), so it needs no route, tool or command of its own. It is kept in
  the settings table, as the pins are: no migration. Which folders are open is about one screen, so it stays on the device.
- **Beside the pins**: until the person pins something, their folders stand in under Pinned. With the option on they would be there
  twice, so only the watchers stand in. What the person pinned themselves stays, in both places: it is their choice, and a pin is
  the shortest way when there are 200 sources. The pin is then the one marked as current.
- **The arrow and the name are two buttons.** In 0.6.0 one press did both, and on a phone, where choosing a place closes the drawer,
  the sources of a folder could not be reached. The arrow takes the place of the folder's icon, so names stay on one line with the others.
- **Tones**: a name with nothing unread is quieter, counts are grey figures, never a badge or red. A source that cannot be read has
  the pins' red dot.
- The main action is choosing a source. At 1280 px the list is in the sidebar's column, which scrolls; at 390 px in the drawer, with rows
  of 44 px. The strip of icons does not show it.
