## ADDED Requirements

### Requirement: How long to wait for the model

A person SHALL choose how long Read waits for an answer of the AI: 3 minutes, which is the default, 10, 30 or 60, in
Settings › AI, through the API, over MCP and with `otr`. It SHALL hold for everything Read asks the model, trying a configuration
included, and for the vectors an external embedding model makes in the background. It SHALL stay when the AI changes or is
turned off. When the time runs out, Read SHALL say so, and SHALL NOT say that the address or the key is wrong. The demo's SHALL NOT be
changed.

#### Scenario: A queue at home

- **WHEN** a person chose 30 minutes and the model answers a summary after 10
- **THEN** they get the summary

#### Scenario: Time runs out

- **WHEN** the model has not answered in the time chosen
- **THEN** the answer is 504 and says for how long Read waited

#### Scenario: Another number

- **WHEN** a wait that is not one of the choices is sent
- **THEN** the answer is 400 and the wait is as it was

#### Scenario: Signed out

- **WHEN** someone not signed in asks for the wait, or changes it
- **THEN** the answer is 401

### Requirement: An answer outlives its connection

On the routes that ask the AI something, a request that prefers `respond-async` SHALL be answered within a minute: with the result,
or with 202 when it is not there yet. The same request sent again SHALL wait for the same work and SHALL NOT ask the model again. A result
SHALL be given to whoever is waiting, and once only to a request that comes after. A request without that preference SHALL wait for the
result, as before. The app and `otr` SHALL ask this way, so that a proxy or a phone that sleeps does not lose an answer.

#### Scenario: Behind a proxy

- **WHEN** the model needs 20 minutes for a summary, and the proxy closes requests after one
- **THEN** the app shows the summary, and the model was asked once

#### Scenario: Asked anew

- **WHEN** a question was answered and is sent again
- **THEN** the model is asked again

#### Scenario: Signed out meanwhile

- **WHEN** the same request comes from someone not signed in
- **THEN** the answer is 401

### Requirement: Today does not wait for a slow model

When the AI that chooses the five has not answered within a minute, opening Today SHALL give those of the signals and say that the AI
is still choosing. The AI's SHALL take their place when it is done, except those the person read or put off meanwhile, unless the five were
chosen again by then. Asking to choose again SHALL wait for the AI.

#### Scenario: A slow morning

- **WHEN** a person opens Today and the AI takes ten minutes
- **THEN** five articles by the signals are there at once, and the AI's are there when the page is opened after it ended
