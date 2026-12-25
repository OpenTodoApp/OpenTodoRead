# reading

## ADDED Requirements

### Requirement: The command bar

`⌘K` on a Mac and `Ctrl+K` elsewhere SHALL open a command bar from any screen, also while the person writes in a field,
and SHALL not open it over another dialog. It SHALL find by name, without regard to accents and capitals, the screens,
the sections of the settings, the sources, folders, collections and watchers of the person, and the commands that open
a dialog. With nothing typed it SHALL list the screens and the commands. It SHALL not search the articles, which `/`
does, and SHALL say when no name answers. The arrows SHALL move between the rows, Enter SHALL run the chosen one after the bar has
closed, and Escape SHALL close it. What the public demo refuses to do SHALL not be listed there.

#### Scenario: To a source

- **WHEN** a person presses ⌘K, types part of the name of a source and presses Enter
- **THEN** the bar closes and the list shows that source

#### Scenario: No name answers

- **WHEN** a person types words that are in no name and presses Enter
- **THEN** the bar says that nothing was found, and stays open

#### Scenario: Over a dialog

- **WHEN** a person presses ⌘K while a dialog is open
- **THEN** the bar does not open
