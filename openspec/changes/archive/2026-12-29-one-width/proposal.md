## Why

pixari, 2026-12-29: "in read, le pagine hanno width variabili ed è brutto quando si naviga". On a window of 1920 px the title of a page
began anywhere between 265 and 708 px, and the pages had seven widths.

## What Changes

- From 1024 px every page beside the sidebar has one column, 56rem, in the middle of the sheet: Today, the lists, the library, a category
  of the memory, what is known of a subject, Podcasts with its pages, Explore, Sources, Statistics, and the title line of the Galaxy.
- A page with a scrollbar and one without stand at the same place.
- The tree of the memory's categories is at the end of that column; beside a kept thing the three columns stay.
- Every page of the settings has the same width.
- Not changed: an article, whose width the person chooses, the two columns of list and article, and the phone.

## Impact

- `.page` and `--page-side` in `index.css`; `Reader`, `Memory`, `Dossier`, `GalaxyView`, `PodcastsPage`, `QueuePage`, `ShowPage`,
  `LibraryPage`, `SettingsView`. No change to the server.
