## ADDED Requirements

### Requirement: Installed where people already are

The repository SHALL hold, for each platform `docs/install.md` names, a template in that platform's format that needs no
setting but the setup code, keeps the data across updates and runs without privileges. The checks SHALL fail when a
template names another image than the current release or `latest`, a variable the server does not read, or does not parse.
Each release SHALL attach a `.deb` and an `.rpm` for amd64 and arm64 whose service runs as a user of its own and writes
only to its data folder, and SHALL publish the Helm chart.

#### Scenario: A variable is renamed

- **WHEN** the server stops reading a variable that a template sets
- **THEN** the checks fail and name the template and the variable

#### Scenario: The Debian package

- **WHEN** a person installs the `.deb` and starts the service
- **THEN** Read answers, its setup code is in the journal, and installing a newer package restarts it with the same data

#### Scenario: Removing it

- **WHEN** the package is removed
- **THEN** the service stops and `/var/lib/opentodoread` stays
