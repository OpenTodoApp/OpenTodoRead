## MODIFIED Requirements

### Requirement: Reading offline

The app SHALL open and read without a network, with a line that says it is the copy on the device. It SHALL do the same
when the device has a network but the server does not answer, and the line SHALL say that the server does not. The
sidebar SHALL keep its sources, pins and collections. When the server answers again, by itself and within half a minute,
the line SHALL go and the list SHALL show what is there now. While Read is open
and online it SHALL copy to the device, whole and with their images: the five, what is put off, the 500 things kept
last, and the unread of the last 30 days of the sources read whole as soon as they arrive, at most 300 articles, with
the lists that lead to them. Lists and articles opened on the device SHALL be there too. It SHALL take again only what
changed, hold at most 100 MB of images, and wait with images on a mobile network or when the person saves data, where
the browser says so. What is no longer listed SHALL go after 3 days, and what was only opened after 30.

`GET /api/v1/offline` SHALL say what to copy, most wanted first, with a version that changes with what is read. The
settings SHALL say how many articles are on the device and their size, with a switch, on by default; switching it off
SHALL delete the copy.

An article opened or skipped without a network SHALL show as read, and the server SHALL be told when it answers again.
Other writes SHALL need the network. An article that is not on the device SHALL say so. The copy SHALL be deleted when
the person signs out or the server answers that the session is over.

#### Scenario: On a train

- **WHEN** a person had Read open this morning and opens it again without a network
- **THEN** the five are shown, each opens whole with its images, and a line says this is the copy on the device

#### Scenario: The server is away

- **WHEN** a person's phone has a network, their server is off or behind a VPN that is, and they open Read
- **THEN** the copy on the device opens, a line says that the server does not answer, and the menu has their pins

#### Scenario: The server is back

- **WHEN** the server answers again while the person looks at the copy
- **THEN** the line goes and the list is read again, without the person doing anything

#### Scenario: A whole source

- **WHEN** a person chose "as soon as it arrives" for a source whose feed cuts its articles, and later has no network
- **THEN** the source lists its unread articles and each opens whole, with its images

#### Scenario: Kept, never opened here

- **WHEN** a person keeps an article on the computer, opens Read on the phone, and then has no network
- **THEN** the article opens in the memory on the phone, with its highlights and note

#### Scenario: Back online

- **WHEN** a person read three articles without a network and the network comes back
- **THEN** the three are read on the server and on every device

#### Scenario: Not on the device

- **WHEN** a person without a network opens an article that was not copied
- **THEN** they are told that it is not on this device and opens when the network is back

#### Scenario: Switched off

- **WHEN** a person switches off reading without a network on a device
- **THEN** the copy is deleted from that device and nothing is copied ahead, while other devices keep theirs

#### Scenario: Signing out

- **WHEN** a person signs out
- **THEN** the articles and images kept for offline are deleted from the device

#### Scenario: Asked without signing in

- **WHEN** someone who is not signed in asks for `/api/v1/offline`
- **THEN** the answer is 401 and says nothing of what is kept
