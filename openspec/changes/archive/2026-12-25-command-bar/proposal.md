# A command bar

## Why

A person who follows a hundred sources reaches one of them by scrolling the sidebar or the sources page, and what has
no key (the statistics, a section of the settings, a new watcher) needs the mouse. OpenTodo has a command bar on
`⌘K` for this (issue #232).

## What changes

- `⌘K` on a Mac and `Ctrl+K` elsewhere open one field, also while the person writes.
- It goes by name to a screen, a section of the settings, a source, a folder, a collection or a watcher, and opens what
  has a dialog: add a source, save a page, a new watcher, all the keys.
- With nothing typed it lists the screens and the commands, each with its key.
- Its last row searches the articles for the words typed, in the search there already is.

Not here: acting on the open article from the bar, commands of an AI, results of articles in the bar itself.

## Impact

The web app, the guide and the words. No API, no migration, no dependency.
