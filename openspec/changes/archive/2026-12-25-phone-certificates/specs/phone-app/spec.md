## ADDED Requirements

### Requirement: A server that asks for a certificate
When the person's server, or a proxy in front of it, asks for a certificate of the phone (mutual TLS), both apps SHALL
say so and SHALL let the person choose one: on Android among those installed on the phone, in Android's own picker; on
iPhone from a `.p12` file with its password. The app SHALL offer the certificate only to the server it was chosen for,
for every request it makes to it. The Android app SHALL keep only the certificate's name; the iPhone app SHALL keep the
certificate and its key in its keychain on that device only, and SHALL NOT keep the file or its password. Changing server
SHALL forget it. A server that asks but answers without one SHALL open as any other.

#### Scenario: First start
- **WHEN** the person connects to a server that refuses a phone without a certificate
- **THEN** the app says that the server asks for one and shows "Choose certificate", and once a good one is chosen it
  connects

#### Scenario: A certificate that is not accepted
- **WHEN** the server refuses the certificate chosen, on the first screen or later because it has expired
- **THEN** the app says that it was not accepted and offers to choose another

#### Scenario: A wrong password
- **WHEN** the person types a wrong password for the `.p12` file on an iPhone
- **THEN** the app says so and asks again, and keeps nothing

#### Scenario: Another server
- **WHEN** a server other than the one it was chosen for asks for a certificate
- **THEN** it is not offered

#### Scenario: Changing server
- **WHEN** the person chooses "Change server"
- **THEN** the certificate is forgotten
