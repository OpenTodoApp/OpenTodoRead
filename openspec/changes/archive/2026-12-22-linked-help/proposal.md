## Why

The maintainer finds the routes beautiful, but "French cooking" does not tell a person what one is for (2026-12-22). He
asked for a better text, a question mark that opens the documentation, and the same help across the app, tied to the
repository and the website as in OpenTodo.

## What Changes

- A guide of short pages in `docs/guide`, in English and Italian: what each part of Read is for, an example, how to use
  it, and where else it can be done.
- A question mark after the title of each main screen, dialog with something to learn, and settings section opens its
  page over the screen. The guide is part of the app, so it is of the same version and asks nothing of the network.
- The page of routes, while there is none, says what a route is and draws one.
- The website shows the English pages, copied from this repository.

Out of scope: a search in the guide, a tour, the layout of the five of today (being redesigned apart).

## Impact

- `docs/guide/`, `web/src/help/`, a mark in the headers. No route, no stored data, no dependency. The image's web stage
  copies `docs/guide`. The guide is a chunk of its own, loaded when first opened.
