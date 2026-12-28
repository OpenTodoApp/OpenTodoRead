## ADDED Requirements

### Requirement: The person's other apps

A linked Read SHALL put its own address on the person's list of apps in OpenTodo when it is linked, when its address
changes and once a day, and SHALL take it off when it is unlinked or linked to another account. It SHALL read the list
while it is linked and SHALL keep the last one it received, to show it when OpenTodo does not answer. It SHALL NOT put an
address it does not know. An OpenTodo that has no such list SHALL be the only app shown, at the address of the link.
Neither linking nor unlinking SHALL fail because of the list. Only http and https addresses without credentials, a query
or a fragment SHALL be shown.

#### Scenario: Linking

- **WHEN** a person who runs OpenTodo Family links Read to the same OpenTodo
- **THEN** Read is on the list in OpenTodo, and Read shows OpenTodo and OpenTodo Family

#### Scenario: OpenTodo does not answer

- **WHEN** a person opens Read while OpenTodo is down
- **THEN** Read shows the apps of the last list it received

#### Scenario: An OpenTodo without the list

- **WHEN** Read is linked to an OpenTodo from before the list
- **THEN** Read shows OpenTodo alone, and the rest of the link works as before

#### Scenario: Unlinking

- **WHEN** a person unlinks OpenTodo, whether it answers or not
- **THEN** Read is unlinked and shows no other app, and is off the list if OpenTodo answered
