# shell Specification

## Purpose
The app's frame: the sidebar with the logo always in sight, and the drawer on a phone.

## Requirements

### Requirement: Sidebar

On a wide screen the app SHALL show a sidebar with the logo and the app's name at its top, its places
(Today, Podcasts, the library, the collections, the galaxy, the tables and Explore), the front pages the person made with a way to make another, what the person pinned, and the person's account
and the settings at its foot. The running version SHALL be in the settings, under About, and not in the sidebar. The logo SHALL open Today, wherever the person is, the settings
and an open article included. On a narrow screen the person's picture or the menu SHALL open the same sidebar as a drawer,
and choosing a place SHALL close it. None of these SHALL have a count, but for who asks for the folders with theirs (see Folders in the sidebar, and Counts beside the places). Everything
else SHALL be reached from Explore, which SHALL then be marked as the current place. The bar at the foot of a phone SHALL have no
galaxy: the library SHALL begin with a door to it there, and be marked as the current place while it is shown. The
collections SHALL have no tab there either: what is kept leads to them, and the library is marked too. Nor SHALL the tables, which the drawer has.

#### Scenario: The logo is in sight

- **WHEN** a person opens the app on a computer
- **THEN** the logo and the name are at the top of the sidebar, without opening anything

#### Scenario: The version

- **WHEN** a person looks for the version their server runs
- **THEN** About in the settings says it, and the sidebar ends with their account

#### Scenario: The logo is the way home

- **WHEN** a person in the settings, on a computer or in the drawer of a phone, chooses the logo
- **THEN** Today is shown, and on the phone the drawer closes

#### Scenario: A source

- **WHEN** a person chooses a pinned source in the sidebar
- **THEN** the list shows that source's articles, those read quieter, and the source is marked as the current place

#### Scenario: On a phone

- **WHEN** a person opens the sidebar and taps Library
- **THEN** the drawer closes and the library shows what they touched last

#### Scenario: The galaxy on a computer

- **WHEN** a person on a computer looks for the galaxy
- **THEN** it is in the sidebar, between the library and Explore, from any page

#### Scenario: The galaxy on a phone

- **WHEN** a person opens the library on a phone
- **THEN** a strip of stars under the search opens the galaxy

#### Scenario: The tables

- **WHEN** a person looks for their tables
- **THEN** they are in the sidebar, under the galaxy, and in the drawer of a phone

#### Scenario: A front page

- **WHEN** a person who made the front page Boats chooses it in the sidebar
- **THEN** the page Boats opens at an address of its own and is marked as the current place

#### Scenario: No front page yet

- **WHEN** a person made none
- **THEN** one quiet entry under the places makes the first

### Requirement: Phone tab bar

Below 1024 px the app SHALL show a floating bar at the bottom, as OpenTodo's, with Today, Podcasts,
the library and Explore as icons whose names a screen reader reads, the current one marked, and a round button that opens the library with its search ready, which also asks the AI when it is set up.
The bar SHALL hide while an article is open and leave room under the content so nothing is hidden behind it. The menu
button at the top of a screen SHALL open the sidebar as a drawer, for what is pinned and the settings.

#### Scenario: Going to the memory

- **WHEN** a person on a phone taps the library in the bar
- **THEN** the library is shown and it is the marked tab

#### Scenario: Searching from the bar

- **WHEN** a person on a phone taps the round button
- **THEN** the library shows with the keyboard on its search field

#### Scenario: Reading hides the bar

- **WHEN** a person on a phone opens an article
- **THEN** the bar is not shown until they go back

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

An article read or skipped without a network SHALL show as read, and the server SHALL be told when it answers again.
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

### Requirement: Sharing to Read

The installed app SHALL be a share target. A page shared to it SHALL open a sheet with the page and four choices, each
with a line that says what happens: keep the page in the memory, where it opens once it is read; follow its site (the preview of Add a source with the address), what the person
already knows about it (the memory's dossier on its title), and a search of what they follow.

#### Scenario: Following a site from the browser

- **WHEN** a person shares a page of ilpost.it to Read and chooses Follow ilpost.it
- **THEN** Add a source opens with the address and shows the preview before anything is followed

#### Scenario: Keeping a page from the browser

- **WHEN** a person shares a page to Read and chooses to keep it
- **THEN** the sheet says the page is being read, and then the page opens in the memory

### Requirement: The sidebar's width

On a wide screen a person SHALL be able to change the sidebar's width between 13 and 22.5 rem by dragging its edge, with
the keyboard or with a click, and to fold it to a strip of icons with a button on its edge or `[`. The strip SHALL keep
the search, the destinations and the settings, each with its name for a screen reader and as a tooltip. The choice
SHALL be kept on the device. The drawer on a narrow screen SHALL not change.

#### Scenario: Folding the sidebar

- **WHEN** a person presses `[` and opens Read again later on the same device
- **THEN** the sidebar is a strip of icons both times, and the button on its edge opens it

#### Scenario: Typing a bracket

- **WHEN** a person types `[` in the search field
- **THEN** the character is typed and the sidebar does not change

### Requirement: A new version is ready

While a person is signed in, a page left open SHALL say when its server has a newer version of the app than the one it
runs, with a button that reloads it. It SHALL ask only its own server: when the person comes back to the page or the
network returns, at most once a minute, and every 15 minutes while the page is in view. It SHALL never reload by itself.
The notice SHALL float at the foot of the window without moving the page, and SHALL wait while there is something to
undo, something just kept to place, or a change not saved yet, and below 1024 px while an article is open. Closed, it SHALL stay away until the version after.

#### Scenario: The server is updated under an open page

- **WHEN** the server is updated while a page is open, and the person comes back to it
- **THEN** the page says that a new version is ready, and Reload opens the new one

#### Scenario: Unsaved changes

- **WHEN** a new version is ready while a person has changes not saved yet in the settings
- **THEN** the notice shows only once they are saved or discarded

#### Scenario: Reading on a phone

- **WHEN** a new version is ready while a person reads an article on a phone
- **THEN** the notice shows when they go back to the list, and covers none of the text

#### Scenario: Closed

- **WHEN** a person closes the notice and comes back later, with the same version on the server
- **THEN** it is not shown again

#### Scenario: No network, or something else answers

- **WHEN** the server cannot be reached, answers with an error, or a network's sign-in page answers in its place
- **THEN** nothing is said about a new version

#### Scenario: The copy for offline

- **WHEN** a page finds that there is a new version, and the person opens Read without a network before reloading
- **THEN** the version on the device opens as before

### Requirement: The phone's look

Below 1024 px a screen SHALL look like a screen of OpenTodo's phone app: a page as
light as the paper of an article, its title in the serif of the articles, the rows of a list on the page itself with a
hairline between them, and the menu at the end of the first line, so that every title starts where the page does. Only the
settings SHALL be rounded groups on a ground a step darker, and their list SHALL have the names of the sections alone. What lies at the foot SHALL cover the page under it, with no line
showing between the bars. An article's card SHALL
show its source and when on one quiet line, its title, and up to two lines of the article, and SHALL NOT show a "New"
badge, the source's coloured dot or label pills. In the list of one source it SHALL not repeat the source. No hint about swiping SHALL stay on the screen. Holding a card SHALL open its sheet with the reasons and the actions,
and a screen reader SHALL still reach that sheet by a button. At 1024 px and wider the pages SHALL have the same look, and every page of a kind SHALL start its title at the same place.

#### Scenario: Today on a phone

- **WHEN** a person opens Read on a phone
- **THEN** they see the day, a greeting and their picture, which opens the sidebar

#### Scenario: A card on a phone

- **WHEN** an unread article from a feed with a summary is in a list on a phone
- **THEN** its card shows the source and when, the title in bold and two lines of the summary, and no "New" badge

#### Scenario: Holding a card

- **WHEN** a person holds a finger on a card without moving it
- **THEN** the card's sheet opens, and lifting the finger does not open the article

#### Scenario: An article on a phone

- **WHEN** a person opens an article on a phone
- **THEN** the bar above it holds back, listening when there is something to hear, the text's look and More, and More
  opens the other actions by name (summarise, send to OpenTodo, more or less like this, read or unread, the original)
  in a sheet from the bottom

#### Scenario: Sources on a phone

- **WHEN** a person on a phone opens Sources and every source fetches
- **THEN** no group of zero is shown, and the boxes to choose several sources show only after they tap Select

#### Scenario: On a computer

- **WHEN** the window is 1024 px wide or wider
- **THEN** a list, the sources and the statistics are on the same light page as Today, with a title in the same serif and hairlines between rows

#### Scenario: A phone answers the finger
- **WHEN** a person keeps an article, holds a card, swipes a card past its threshold or changes tab in the phone app
- **THEN** the phone gives a short haptic: through the bridge (`{v:1, kind:"haptic", feel}`, feel `tick`, `success` or `selection`) in the Android and iPhone apps, and a short vibration in a browser that has one

#### Scenario: Pull to refresh
- **WHEN** a person pulls a phone list down from its top with a finger and lets go past the threshold
- **THEN** a round mark follows the finger, the sources are asked for what is new, and the list and the counts are read again; a sideways move, a scroller inside the page, a text field, a selection or an open dialog leaves the gesture alone, and a mouse or a computer never starts it

#### Scenario: Settings, dialogs, search and empty lists on a phone
- **WHEN** a person on a phone opens the settings, a dialog, the search or a list with nothing in it
- **THEN** the settings sit in rounded groups on the grey ground under a large title, with a back button a finger can
  hit; every dialog comes from the bottom as a sheet with a handle; the search has "Cancel" beside it; and an empty list
  says why, centred under an icon

### Requirement: Depth and tones of the sidebar

From 1024 px the content SHALL be one sheet laid on the sidebar's column, which is a step behind it and takes a trace of
the theme's accent. In the sidebar the current place SHALL stand on more of the accent, with its icon in the accent, and
what has nothing unread SHALL be quieter than what has. Every colour SHALL come from the theme in use.

#### Scenario: A theme

- **WHEN** a person chooses Dracula
- **THEN** the sidebar is darker than the content and the current place is marked in Dracula's purple

#### Scenario: Nothing new

- **WHEN** a source has no unread article and the one after it has three
- **THEN** the name of the first is quieter than the name of the second

### Requirement: Explore

The app SHALL have a page at `/explore` for what is beyond the five, to look around in and not to empty: it SHALL count
nothing. It SHALL open with a line to search the web for new sites (see `sources`), and what is found SHALL take the place of
the rest until the person puts it away, with a way to follow the subject on the whole web (see `watchers`). It SHALL show one unread article of the last two weeks from a source the person seldom opens, the same all day,
when they follow four sources or more; what is talked about; two unread articles from each folder, from different sources
when it can, with a way to the whole folder, and none that a watcher found on the web; every collection; and every watcher, with a way to a new one. Everything,
the sources, the atlas and the statistics SHALL be at its top. An article opened there SHALL have the whole
window, and going back SHALL give the page back where it was. The API, MCP and `otr` SHALL give the article out of the
ordinary and the shelves.

#### Scenario: A source seldom opened

- **WHEN** a person follows five sources, reads four of them, and opens Explore
- **THEN** the first article is from the fifth, and says that it is out of the ordinary

#### Scenario: Nothing left

- **WHEN** a person has read everything and opens Explore
- **THEN** it says so, and Everything, Sources, the collections and the watchers are still there

#### Scenario: Skipping there

- **WHEN** a person skips an article of a shelf
- **THEN** it leaves, can be had back for a few seconds, and then another takes its place

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks for `/api/v1/explore`
- **THEN** the answer is 401

#### Scenario: Back from an article

- **WHEN** a person searches, goes to another place of the app and comes back to Explore
- **THEN** what was found is still there

#### Scenario: Following a subject

- **WHEN** a person has searched "physics" and chooses to follow the subject on the whole web
- **THEN** a new watcher of "physics" that looks on the web is ready to be saved

#### Scenario: The atlas

- **WHEN** a person looks for the atlas, on a computer or a phone
- **THEN** it is at the top of Explore, and Explore is marked as the current place while it is shown

### Requirement: Pinned places

A person SHALL be able to keep a source, a folder, a collection or a watcher in the sidebar, from the top of its list, and
take it out from there; at most 30, in the order they were pinned. Until they choose, their watchers and folders SHALL
stand in, at most eight. What is gone SHALL leave by itself, and a folder renamed SHALL keep its place. The API, MCP and
`otr` SHALL list the pins and change them.

#### Scenario: Pinning a source

- **WHEN** a person opens a source from Explore and chooses the pin
- **THEN** it is in the sidebar, on every device

#### Scenario: Something found

- **WHEN** a pinned watcher found an article since it was last opened
- **THEN** a dot beside its name says so, without a number

#### Scenario: A place that is not there

- **WHEN** a script pins a folder that no source is in
- **THEN** the answer is 400 and the pins stay as they were

#### Scenario: Signed out

- **WHEN** someone who is not signed in reads or changes the pins
- **THEN** the answer is 401

#### Scenario: Opening a pinned folder

- **WHEN** a person who has read everything in a folder opens it from its pin
- **THEN** its articles are listed, those read quieter, and one action shows only what is unread

### Requirement: Going back between places

Back, in the browser or on a phone, SHALL return to the page a list or an article was opened from, and from a page to the
list that was shown before it.

#### Scenario: Back to Explore

- **WHEN** a person opens a folder from Explore and goes back twice
- **THEN** they are in Explore, and then where they were before it

### Requirement: Folders in the sidebar

A person SHALL be able to have their folders and sources in the sidebar with how many articles are unread in each, by a switch in
Settings › Appearance, through the API, over MCP and with `otr`. It SHALL be off at first, and the same on every device. When it is
on, the sidebar and the drawer SHALL list under what is pinned every folder, then the sources in no folder. An arrow SHALL open a folder to
its sources and close it, without leaving what is shown; the folder of the source that is shown SHALL be open unless the person closes it, and closed it SHALL be marked as the current place in its stead.
Which folders are open SHALL be kept on the device. Choosing a folder or a source SHALL list its unread articles and mark it as the
current place. A folder of podcasts alone SHALL say how many of its episodes are not heard, in the tree and when pinned; a source in it with nothing yet SHALL not change that. A folder with articles too SHALL say how many articles are unread. What has nothing unread SHALL be quieter and without a number. The folders that stand in for the pins SHALL then leave
Pinned; what the person pinned SHALL stay.

#### Scenario: Off, as at first

- **WHEN** a person never touched the switch
- **THEN** the sidebar has the four places and what is pinned, without a number

#### Scenario: Where something is new

- **WHEN** a person turns it on and opens the folder Science with its arrow
- **THEN** each source in Science has its unread count, and the list beside the sidebar is as it was

#### Scenario: A folder of podcasts

- **WHEN** a person has two podcasts with 500 and 13 episodes not heard in the folder Podcasts, and a source with nothing yet
- **THEN** Podcasts says 513, in the tree and when pinned

#### Scenario: Reading

- **WHEN** a person opens an unread article of a source in Science
- **THEN** the counts of the source and of Science are one less

#### Scenario: On a phone

- **WHEN** a person opens the drawer, opens a folder with its arrow and chooses a source
- **THEN** the drawer stays until the source is chosen, and then its unread articles are listed

#### Scenario: Not a yes or no

- **WHEN** a script sends `"sidebarFolders": "maybe"`
- **THEN** the answer is 400 and the sidebar stays as it was

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks for the appearance or changes it
- **THEN** the answer is 401

### Requirement: The row of the person's apps

When Read is linked to OpenTodo, the sidebar and the phone's drawer SHALL show the person's other apps of the family above
the account, as icons in one row; the strip of icons SHALL stack them above the settings. OpenTodo SHALL come first, then
OpenTodo Family, then OpenTodo Read at another address, then OpenTodo Wall. Each SHALL be an ordinary link named after its app, with the host
added when the same app is there twice, and SHALL show its name as a tip. An app this version does not know SHALL be left
out. With no other app there SHALL be no row.

#### Scenario: To OpenTodo and back

- **WHEN** a person whose Read is linked chooses OpenTodo's icon at the foot of the sidebar
- **THEN** their OpenTodo opens in the same tab

#### Scenario: Read on its own

- **WHEN** Read is not linked to OpenTodo
- **THEN** the sidebar ends with the account, without a row

### Requirement: Counts that keep up

The unread counts in the sidebar SHALL be read again when the person opens a list, when the app comes back in view and every minute while it
is in view, and SHALL NOT depend on another part of the sidebar being readable.

#### Scenario: New articles

- **WHEN** a source gets two new articles and the person opens its list
- **THEN** the list has them and the number beside the source counts them

### Requirement: The person's own order of folders and sources

A person SHALL put the folders, the sources in each and the sources in none in an order of their own: by dragging with a mouse,
with Alt and an arrow on the one they are on, and with buttons that a finger reaches; also through the API, over MCP and with `otr`. A
source SHALL go into the folder it is put in or on, and out of it. The sources in no folder SHALL stay last. The order SHALL be the same on every
device and wherever the sources are listed. What was never moved, and a source followed later, SHALL come after what was, by name. The
person SHALL be able to go back to the order by name.

#### Scenario: Into a folder

- **WHEN** a person drags a source on a folder
- **THEN** the source is the last of that folder, on every device

#### Scenario: Past the end of a folder

- **WHEN** a person moves the last source of a folder one step down
- **THEN** it is the first of the next folder, or of the sources in none

#### Scenario: One not followed

- **WHEN** a script names a source the person does not follow
- **THEN** the answer is 404 and nothing moves

### Requirement: Opening on what is unread

A person SHALL choose whether the app opens on Today, as at first, or on every unread article from every source by date. In the second case
the first place in the sidebar, in the phone's bar and in the command bar SHALL be that list, under its own name, and the five of today
SHALL neither be shown nor asked for by the app. It SHALL be the same on every device, through the API, over MCP and with `otr`.

#### Scenario: Without the five

- **WHEN** a person turns off "Open on the five of today" and opens the app
- **THEN** it shows every unread article from the newest, and can be turned to the oldest

### Requirement: One column for every page

From 1024 px every page beside the sidebar SHALL have the same column, at most 56rem wide and in the middle of the sheet, whether it
scrolls or not, so that going from one page to another moves neither its title nor its edges sideways. A map or the colours of a cover may
fill the sheet behind it. The pages of the settings SHALL share one width of their own, beside the list of their sections. An open article
keeps the width the person chose for its text, and a list beside an open article keeps its column.

#### Scenario: From one page to another

- **WHEN** a person goes from Today to a folder, the library, a category of what they kept, Podcasts, Explore and the Galaxy, in a window
  1440 px wide
- **THEN** every title starts at the same distance from the sidebar, and the content is as wide on each page

### Requirement: Rows that can be told apart

A row of a list and of the library SHALL show the picture of its article when it has one: beside the title in a narrow row, before the
decisions in a wide one. A row without a picture, or whose picture does not come, SHALL keep no empty room for it. A list by date SHALL
have a heading over each day of the last week and over each month before it; the results of a search and a collection in its own order SHALL not.

#### Scenario: Yesterday in a folder

- **WHEN** a person opens a folder with articles of today, of yesterday and of two months ago
- **THEN** the rows stand under "Today", "Yesterday" and the name of that month

#### Scenario: No picture

- **WHEN** an article has no picture, or it cannot be loaded
- **THEN** its title takes the whole width of the row

### Requirement: What to do with a list

What can be done with a whole list SHALL be in one menu at its top, each by its name and, when it is on, with a tick: beside the button on
a computer, a sheet from the bottom on a phone. Choosing many articles SHALL have a button of its own beside it.

#### Scenario: Oldest first on a phone

- **WHEN** a person opens the menu at the top of a list and chooses "Oldest first"
- **THEN** the menu closes, the list starts from its oldest article, and the menu shows a tick there

### Requirement: Counts beside the places
For who has the folders and sources in the sidebar with their counts, Unread SHALL say how many articles are unread, Podcasts how many episodes are
new, and a pinned folder or source its own. Today, the library, the galaxy and Explore SHALL have none. For everyone else the sidebar SHALL have no
number.

#### Scenario: Everything unread
- **WHEN** a person with the counts on, whose app opens on every unread article, skips one
- **THEN** the number beside Unread is one less

#### Scenario: Off
- **WHEN** a person never asked for the counts
- **THEN** no place has a number

### Requirement: Adding from anywhere
Beside the search at the top of the sidebar, as a strip of icons and as a drawer too, a plus SHALL offer, each by its name: to follow a site or a podcast, to save a page or a
text, to choose files and pictures, and to paste what was copied. Following, which goes on bringing articles, SHALL be told apart from saving one thing. Where the browser does not give what was copied, the
window to save SHALL open for the person to paste it. The demo, where nothing can be added, SHALL have no plus.

#### Scenario: A PDF, from Today
- **WHEN** a person on Today chooses the plus, then to upload files, and picks two PDFs
- **THEN** both are saved to read

#### Scenario: What was copied
- **WHEN** a person who copied an address chooses to paste it
- **THEN** the window to save opens with the address in it
