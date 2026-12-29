## MODIFIED Requirements

### Requirement: Interface language

The app SHALL speak English, Italian, Ukrainian and Russian. By default it SHALL use the first supported language of
the device, falling back to English. The person SHALL be able to override that choice in Settings › Account, or return
to the device language. The preference SHALL be stored on that device only. The document language and date/number
formatting SHALL follow the chosen language.

#### Scenario: Ukrainian device

- **WHEN** a person opens Read on a device whose first supported language is Ukrainian
- **THEN** labels, controls and messages are in Ukrainian and the document language is `uk`

#### Scenario: Russian device

- **WHEN** a person opens Read on a device whose first supported language is Russian
- **THEN** labels, controls and messages are in Russian, the reasons of the five and the AI's answers too, and the
  document language is `ru`

#### Scenario: Override

- **WHEN** the person chooses English on a Ukrainian device
- **THEN** the app speaks English after reload, while another device is unaffected

#### Scenario: Intervals

- **WHEN** the interface is Ukrainian and an update interval is 65 minutes
- **THEN** it is described as 65 minutes rather than a fractional number of hours
