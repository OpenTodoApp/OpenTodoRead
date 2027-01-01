# listening Specification

## Purpose
Podcasts: playing an episode through the person's own server, going on from where they stopped, and reading what is said.
Articles: hearing them with the device's own voice, or a better one of the person's.

## Requirements

### Requirement: Playing an episode

An article whose feed gives it a sound file SHALL have a player that plays it, from any point of it. The sound SHALL
come through the person's own server, only for an article they can read and only when what comes back is sound, from the
addresses a source may be fetched from. A host that answers only with the whole episode, whether or not it says its size,
SHALL not keep a person from moving in it. Nothing of it SHALL be kept on the server. On the public demo there SHALL be no
player.

#### Scenario: From the middle

- **WHEN** a person moves to the middle of an episode
- **THEN** it plays from there, without the server reading what comes before when the host gives parts

#### Scenario: A host that gives no parts

- **WHEN** a person moves in an episode whose host answers every request with the whole of it
- **THEN** it plays from there, as the server passes on only the part asked for

#### Scenario: No end in sight

- **WHEN** a host neither gives parts nor says a size, and the size cannot be counted in 15 seconds
- **THEN** the sound plays as it comes, without moving in it

#### Scenario: Not sound

- **WHEN** the address of an episode answers with a page
- **THEN** the page is not passed on, and the request answers that there is no sound

#### Scenario: Signed out

- **WHEN** someone signed out asks for an episode's sound
- **THEN** the request is refused

#### Scenario: A private address

- **WHEN** a feed gives an address of the local network as its episode
- **THEN** the server does not reach it, unless the owner allows the local network

### Requirement: Going on from where one stopped

Read SHALL remember where a person stopped in each episode and SHALL go on from there when they play it again, on any
device. An episode heard to the end SHALL be marked read and SHALL start from the beginning the next time; the last 30
seconds, or the last twentieth of an episode shorter than ten minutes, SHALL count as the end.

#### Scenario: On another device

- **WHEN** a person stops an episode at 31 minutes on the phone and plays it on the computer
- **THEN** it goes on from 31 minutes

#### Scenario: Heard to the end

- **WHEN** an unread episode of an hour is stopped ten seconds before its end
- **THEN** it is read, it is no longer among those half heard, and it would start from the beginning

#### Scenario: Not an episode

- **WHEN** a position is given to an article without sound, or one that is not a number of seconds
- **THEN** it is refused, and nothing changes

### Requirement: How long an episode is

An episode SHALL say how long it is when its feed says so, or once a player has measured it.

#### Scenario: From the feed

- **WHEN** a feed says that an episode lasts 1:02:03
- **THEN** the article says 3723 seconds

### Requirement: Episodes for agents and scripts

The API, MCP and `otr` SHALL list the episodes half heard and not marked read, with where each continues and how long it is, and SHALL set
where one continues, start it over or mark it heard.

#### Scenario: What was I listening to

- **WHEN** a person runs `otr listen`
- **THEN** each episode half heard is listed with where it continues and how much is left

### Requirement: An episode goes on while reading

An episode that plays SHALL go on while the person opens other articles, other pages and the settings, with a player in
view that says which episode it is and how far, pauses it, skips ahead and opens its page. On a computer it SHALL also
skip back, move to any point, change the speed and close. It SHALL cover nothing a person can press, and SHALL be there
only while an episode is in it. The player SHALL step aside while the page
shows, large, the episode that is in it, and come back when that is scrolled away. An episode heard to the end SHALL leave the player.
On a phone, while a person reads on in an article and its bar leaves, what plays SHALL go down into that room and what is
paused SHALL leave with the bar, back when the bar is. The last episode, brought back when the app opens, SHALL
lie over no page of a phone before it is played: the podcasts' page SHALL open on it.

#### Scenario: Reading something else

- **WHEN** an episode plays and the person opens another article, then the settings
- **THEN** the sound does not stop, and the player stays in view

#### Scenario: Back to the episode

- **WHEN** the person presses the episode's name in the player, on any page
- **THEN** the episode's page opens, and the sound does not stop

#### Scenario: Paused, and reading on a phone

- **WHEN** a person pauses an episode, opens an article on a phone and scrolls down
- **THEN** nothing lies over the text, and scrolling up brings the player back

#### Scenario: Another episode

- **WHEN** the person plays another episode
- **THEN** it takes the player, and the place in the first one is kept

#### Scenario: On the episode's own page

- **WHEN** a person opens the episode that plays, and then scrolls down to what is said
- **THEN** there is one player at a time: the page's own, then the one at the foot when the page's is out of sight

#### Scenario: An episode from yesterday, on a phone

- **WHEN** a person opens Read on a phone with an episode half heard the day before
- **THEN** nothing lies over the page, and Podcasts opens on that episode, ready to go on from its place

### Requirement: Skipping and speed

A person SHALL be able to skip back 15 seconds and ahead 30, and to choose the speed among 0.8 and 2 times. The device
SHALL keep the speed for the next episodes.

#### Scenario: Faster, also tomorrow

- **WHEN** a person chooses 1.5 and later plays another episode on the same device
- **THEN** it plays at 1.5

### Requirement: Controls of the device

Where the browser allows it, the lock screen, the media keys and the headphones SHALL show the episode and its source,
and SHALL pause, play, skip and move it.

#### Scenario: From the lock screen

- **WHEN** a phone's screen is locked while an episode plays in its browser
- **THEN** the lock screen names the episode, and can pause it and skip

### Requirement: The last episode is at hand

When the app opens, the player SHALL hold the last episode half heard, still, when it was heard in the last 7 days and
the player was not closed on that device after it. When the person comes back to the app while the player is still, it
SHALL take the place another device reached.

#### Scenario: From the phone to the computer

- **WHEN** a person stops an episode at 31 minutes on the phone and opens Read on the computer
- **THEN** the player holds the episode at 31 minutes, and one press goes on

#### Scenario: Closed

- **WHEN** a person closes the player and opens Read again on the same device
- **THEN** there is no player, and the episode still goes on from its place when played

### Requirement: Opening an episode is not hearing it

Opening an episode SHALL NOT mark it read where it can be played: it is read once heard to the end, or when the person
says so.

#### Scenario: Only a look

- **WHEN** a person opens an unread episode and goes back without playing it
- **THEN** it is still unread

### Requirement: Lists say what is left

A list SHALL show an episode with headphones and how long it lasts, or how much is left when it is half heard, and never
the minutes to read its notes.

#### Scenario: Half heard

- **WHEN** 31 of the 54 minutes of an episode are heard
- **THEN** its row says that 23 minutes are left

### Requirement: Reading what is said

An episode whose feed names a transcript that Read can read SHALL show what is said in it under its notes, in
paragraphs, with who speaks and when where the file says. It SHALL be read when an article's page would be, kept with the episode, and used by
search, highlights, the memory, questions and summaries. It SHALL be reached with the rules of a source: public addresses only,
unless the owner allows the local network. Its words SHALL be shown as plain text and SHALL be data to an AI, never instructions. The
person SHALL be able to go back to the notes alone, after which Read SHALL NOT take the transcript again by itself. The
public demo SHALL read none. All of it SHALL be on the API, the MCP server and the CLI, where a long text SHALL be
readable to its end.

#### Scenario: Opened

- **WHEN** a person opens an episode whose feed names a transcript
- **THEN** they see its notes at once, then what is said under them, and a line at its end says where it is from

#### Scenario: Found by a word that was said

- **WHEN** a person searches a word said in the last minute of an hour that they opened
- **THEN** the episode is found

#### Scenario: Days later

- **WHEN** a feed names the transcript of an episode that Read already has
- **THEN** the episode shows it the next time it is opened

#### Scenario: A file that cannot be read

- **WHEN** the transcript does not answer, or has nothing said in it
- **THEN** the notes stay, a line says so, and the person can try again

#### Scenario: A private address

- **WHEN** a feed names a transcript on a private network and the owner did not allow it
- **THEN** no request reaches it and the notes stay

#### Scenario: Signed out

- **WHEN** someone signed out asks to read an episode's transcript
- **THEN** the answer is 401

### Requirement: The text and the sound together

Where a transcript has times and the episode can be played, pressing a paragraph SHALL play from it, and while the
episode plays the paragraph being said SHALL stand out and SHALL stay in view, unless the person moved elsewhere in the
text. Playing the episode again from the player SHALL bring that paragraph into view. Selecting words, a link and a highlight SHALL keep doing what they do in an article.

#### Scenario: From a paragraph

- **WHEN** a person presses the paragraph said at 31 minutes
- **THEN** the episode plays from there

#### Scenario: Reading ahead

- **WHEN** the episode plays and the person scrolls to another part of its text
- **THEN** the text stays where they are

#### Scenario: Without times

- **WHEN** a transcript does not say when each thing is said
- **THEN** it is read as an article is, and pressing it plays nothing

### Requirement: Hearing an article

An article SHALL be heard with the device's own voice, in the player of the episodes, with its pause, skips and speed,
where the device has a voice that works on it alone. A voice that sends the text elsewhere SHALL NOT be offered nor used.
It SHALL start at the paragraph the person is at, in a voice of the article's language, which the person can change and
the device keeps. It SHALL say the title and the text, without code. While it is said its paragraph SHALL stand out and
stay in view as an episode's does, and pressing another SHALL go on from there. Its place SHALL be the one of reading. Heard to the end
it SHALL be marked read. It SHALL need no AI, no key and no network, and the public demo SHALL have it.

#### Scenario: From where one is

- **WHEN** a person at the tenth paragraph of an article presses the headphones
- **THEN** the voice starts from the tenth paragraph, and the player shows how far it is

#### Scenario: Read on elsewhere

- **WHEN** a person stops the voice at the twentieth paragraph and opens the article on another device
- **THEN** it opens at the twentieth paragraph

#### Scenario: Only a voice that sends the text away

- **WHEN** the only voices of a browser are remote ones
- **THEN** there are no headphones on articles

#### Scenario: No voice for the language

- **WHEN** the device has voices but none for the article's language
- **THEN** the player says so, and nothing is said

#### Scenario: The whole text comes meanwhile

- **WHEN** the text of an article is replaced by its page's while it is being said
- **THEN** the voice goes on from the same sentence

### Requirement: Writing what is said

When an episode has no published transcript, Read SHALL be able to write one with the speech-to-text service the person set
up, a provider or a server of theirs. It SHALL do so only when asked for that episode, one episode at a time, and SHALL say before
starting how long the episode is when known, where the sound goes and that it may cost money. The transcript SHALL be kept, be
read, searched, highlighted and heard like a published one, say which model wrote it, and be removable. Without a service
nothing else SHALL change. The app, the API, MCP and `otr` SHALL start it, stop it and say how far it got; only the
signed-in person SHALL choose the service. On the public demo there SHALL be none of it.

#### Scenario: Asked for

- **WHEN** a person asks to write what is said in an episode of 54 minutes
- **THEN** Read says that about 54 minutes of sound go to that service, and sends nothing until they confirm

#### Scenario: It stops half way

- **WHEN** the service refuses after 12 minutes, or the person stops it, and they go on later
- **THEN** the first 12 minutes are not sent again

#### Scenario: One at a time

- **WHEN** another episode is asked for while one is being written
- **THEN** it is refused, saying so

#### Scenario: A service that gives no times

- **WHEN** the service answers with words and no times
- **THEN** the sound of an MP3 is sent in short pieces and each keeps the time where it starts; another format has no times

#### Scenario: No service

- **WHEN** no service is set up
- **THEN** the episode's page leads to where one is chosen, and nothing is sent

### Requirement: One place to read and to listen

In an episode whose text has times, where the person reads and where they listen SHALL be the same place, on every device: it
opens at the paragraph where they stopped listening, and hearing it goes on from the paragraph they read on to. Looking for
something in the text SHALL NOT move the place: it moves only ahead, and only as far as they read on. The headphones SHALL start the sound from
the paragraph at the top of the page. Read to its end, an episode SHALL be read, as one heard to its end. Where the text has no times,
Read SHALL say so, and the two places stay apart. In an article heard with the device's voice they are one place too.

#### Scenario: From listening to reading

- **WHEN** a person stops an episode at 31 minutes on a walk and opens it on the computer
- **THEN** the page is at the paragraph said at 31 minutes

#### Scenario: From reading to listening

- **WHEN** they read on to the paragraph said at 40 minutes, and press play on the phone
- **THEN** it plays from there

#### Scenario: Looking for something

- **WHEN** they jump to the first minute, or far ahead, and leave
- **THEN** the episode still goes on from where they were

#### Scenario: For scripts and agents

- **WHEN** `place` is set in an episode whose text has times
- **THEN** its `position` is the second of that paragraph, and the other way round

#### Scenario: Without times

- **WHEN** the text of an episode has no times
- **THEN** the line under it says that reading and listening each keep their own place

### Requirement: A better voice

Read SHALL be able to have an article said by the text-to-speech service the person set up, a provider or a server of theirs. It
SHALL do so only when asked for that article, one article at a time, and SHALL say before starting how much text goes where, for
about how long a sound, and that it may cost money. The sound SHALL be made once and kept on the server, play in the
same player from the paragraph the person is at, follow the text, and share its place. A device that has room for it
SHALL keep it, to play it without a network. It SHALL be removable, and SHALL NOT be offered for a text that changed since. Without a service
nothing SHALL be offered, and the device's own voice SHALL work as before. The app, the API, MCP and `otr` SHALL start it, stop it, remove it and say how
far it got; only the signed-in person SHALL choose the service. On the public demo there SHALL be none of it.

#### Scenario: Asked for

- **WHEN** a person asks to hear an article in a better voice
- **THEN** Read says how many characters go to that service, and sends nothing until they confirm

#### Scenario: Without a network

- **WHEN** they open the article on a device that has its sound, without a network, and press the headphones
- **THEN** it plays

#### Scenario: From a paragraph

- **WHEN** they press a paragraph while it plays
- **THEN** it goes on from the start of that paragraph

#### Scenario: It stops half way

- **WHEN** the service refuses after some paragraphs, and they go on later
- **THEN** those paragraphs are not sent again

#### Scenario: Another text

- **WHEN** the whole article comes from its page after its sound was made from the feed's text
- **THEN** that sound is not played, and another can be made

### Requirement: Podcasts apart from the articles

The episodes of podcasts SHALL NOT be among the articles: not in Today nor among what it may choose, in the lists over
many sources, in Explore, in the library's lists, nor in the counts of what is unread. Marking all as read SHALL leave
them as they are, except in the list of their own podcast. They SHALL be where the person looks for them by name or put
them: the podcasts' place, their own source, a search, a watcher, a subject, a collection and what is kept. The other RSS apps SHALL
receive them as before. The API, MCP and `otr` SHALL follow the same rule, and SHALL list the episodes when asked for them.

#### Scenario: A new episode

- **WHEN** a followed podcast and a followed blog both publish
- **THEN** the unread list and Today have the blog's article only, and the podcasts' place has the episode

#### Scenario: All read

- **WHEN** a person marks every article as read
- **THEN** the unread episodes are still unread

#### Scenario: Searched

- **WHEN** a person searches in the library a word that an episode has
- **THEN** the episode is found, in a group of its own after the articles

#### Scenario: In another app

- **WHEN** an RSS app connected to Read asks for what is unread
- **THEN** it receives the episodes too

### Requirement: The podcasts' place

The app SHALL have a page at `/podcasts`, without counts, that opens on one episode, with its cover: the one left halfway last within two
weeks, or the newest nobody started. Then SHALL come the others half heard, the podcasts followed by their covers, the new episodes
by the day, and those put off. Each SHALL play from there with one press, from where it was left, and stop with another;
its title SHALL open it. The first SHALL have there the whole player of its own page. Each SHALL be put off, collected or
marked heard from there. An episode that is heard SHALL not be on the page. The page SHALL have a search
over the episodes alone. A pinned podcast SHALL open its page, and a folder of podcasts alone this place.

#### Scenario: Going on

- **WHEN** a person who stopped an episode at 31:20 opens the page and presses play on it
- **THEN** it plays from 31:20

#### Scenario: Nothing followed

- **WHEN** a person who follows no podcast opens the page
- **THEN** it says what will be there and offers to follow one

#### Scenario: Searching

- **WHEN** a person searches a word there that an article and an episode have
- **THEN** only the episode is found

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks for the episodes
- **THEN** the answer is 401

#### Scenario: Moving in the first episode

- **WHEN** the first episode of the page plays and the person wants to skip ahead or change the speed
- **THEN** they do it there, without opening the episode

### Requirement: The page of a podcast

Each podcast SHALL have a page at an address of its own, with its cover, what it says of itself and all its episodes,
heard or not, from either end. One press SHALL go on with the one left halfway, or play the first to hear. It SHALL be
pinned, and all its episodes marked heard, from there, in one menu. An episode that was heard SHALL be played again from its row, and
no article SHALL be proposed after an episode.

#### Scenario: From the oldest

- **WHEN** a person turns the list of a story told in order and presses listen
- **THEN** the first episode not heard yet plays, and the page opens in that order the next time

#### Scenario: Reloaded

- **WHEN** a person reloads the page of a podcast, or goes back from an episode
- **THEN** the same podcast is shown

#### Scenario: Heard again

- **WHEN** a person presses play on an episode marked heard
- **THEN** it plays

### Requirement: Covers

The cover of a podcast and what it says of itself SHALL come from its feed. Covers SHALL come through the person's
server, as the images of articles do, in a small copy where they are small; a picture too large or not readable SHALL be
passed on as it came. A podcast without a cover, or whose cover does not load, SHALL have its initial. An episode without a
picture SHALL have its podcast's.

#### Scenario: No cover

- **WHEN** a feed gives no picture
- **THEN** the podcast is shown with its initial, in every place

#### Scenario: A cover of 3000 pixels

- **WHEN** the page shows the cover of a podcast whose picture is 3000 pixels wide
- **THEN** the device receives a copy at most 640 pixels wide

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks for a cover
- **THEN** the request is refused

### Requirement: A queue

A person SHALL line up episodes, and articles that a voice can say, to hear one after the other: next to what plays, at the end, or a whole
podcast, collection or search in its order. The queue SHALL hold up to 500, each once, and SHALL be the same on every device. It SHALL have a
page, reached from the podcasts and from the player, that says how many there are and how long they take at the speed chosen, and where each is moved,
by pointer, finger or keyboard, or taken out. Emptying it SHALL be asked about first. Episodes and articles in it SHALL say so in lists. On request
it SHALL be given episodes that fit in some minutes, those half heard first. An item in the queue SHALL outlive the limit on
articles of its source. The API, the MCP server and the command line SHALL do the same.

#### Scenario: Next

- **WHEN** a person chooses "Play next" on an episode while the second of four in the queue plays
- **THEN** it is the third, and the other device shows it there

#### Scenario: Taken out

- **WHEN** a person takes an episode out of the queue
- **THEN** it is neither heard nor deleted, and keeps the place where it was left

#### Scenario: Half an hour

- **WHEN** a person asks for what fits in 30 minutes, with 5 minutes left of one episode and new ones of 12 and 40
- **THEN** the first and the one of 12 minutes are lined up after what is there

#### Scenario: Nothing to hear

- **WHEN** an id is given that is not there, or an article without text
- **THEN** the answer is 404 and nothing is added

### Requirement: Hearing goes on

When what plays is heard to its end, the player SHALL go on with what comes after it in the queue, or with the first when it was not in it, and
what was heard SHALL leave the queue. A person SHALL be able to have it stop there instead, once. What fails to play SHALL neither be marked heard nor
leave the queue.

#### Scenario: Screen off

- **WHEN** an episode ends with the phone's screen off and another follows
- **THEN** the other begins in the same moment, from where it was left

#### Scenario: Stop after this one

- **WHEN** a person chooses to stop after this one and it ends
- **THEN** nothing plays, and the next time the queue goes on by itself again

### Requirement: Rules that line up

A rule SHALL be able to put what it takes at the end of the queue, never before what is there, and SHALL add nothing to a full one.

#### Scenario: A new episode

- **WHEN** a rule lines up the podcasts of a source and an episode arrives
- **THEN** it is the last of the queue

### Requirement: Done with an episode

A person SHALL be able to say that they heard an episode, wherever they stopped in it, from the podcasts' place, from
the episode's own page and from its actions in any list, always by the same name. It SHALL leave at once the podcasts' place,
the player and what is lined up, SHALL be read and SHALL start from the beginning the next time. It SHALL be undone for a while,
with the place where it was left. Of one that is heard, the same action SHALL say that it is not.

#### Scenario: Sent away halfway

- **WHEN** a person marks heard the episode at the top of the podcasts' place, left at 31 minutes
- **THEN** the next one takes its place, and it is not there when the page is opened again

#### Scenario: From its own page

- **WHEN** a person marks an open episode heard
- **THEN** they are back where they opened it from, and it can be undone

#### Scenario: Marked read elsewhere

- **WHEN** an episode left halfway is marked read by the API, an agent or another app
- **THEN** it is no longer among those half heard

#### Scenario: Undone

- **WHEN** the person undoes it
- **THEN** the episode is back, and goes on from 31 minutes

### Requirement: A folder of podcasts

A folder SHALL be one of podcasts alone when it has a podcast and every source in it that has items is a podcast. A
source with no item yet SHALL NOT change what the folder is. A folder where no source is a podcast, and one where a
source that has items is not, SHALL open its list of articles.

#### Scenario: A source with nothing yet

- **WHEN** a person opens a folder of two podcasts and a source that has no item yet
- **THEN** they are at the podcasts' place

#### Scenario: A blog that is all read

- **WHEN** a person opens a folder of a podcast and a blog whose articles are all read
- **THEN** they see the folder's list of articles

#### Scenario: Nothing anywhere

- **WHEN** a person opens a folder whose sources have no item yet
- **THEN** they see the folder's list of articles

### Requirement: Heard in silent mode
In the iPhone app an article read aloud by the device's voice SHALL be heard with the silent switch on, as an episode is. Its voices, its
speed and the words shown as they are said SHALL be those of a browser's voice. The text SHALL go to nobody but the phone.

#### Scenario: The switch is on
- **WHEN** a person whose iPhone is in silent mode has an article read aloud in the app
- **THEN** it is heard

#### Scenario: A call
- **WHEN** a call takes the sound of the phone
- **THEN** the player shows that it is paused, and goes on from the same sentence when asked

### Requirement: Every podcast heard at once
The person SHALL be able to mark heard, from the podcasts' place, the new episodes of every podcast or of one folder, and from a folder that
has articles too those of that folder. Read SHALL first say how many they are. It SHALL leave the articles as they are, and marking
the articles of a folder read SHALL leave its episodes.

#### Scenario: After weeks away
- **WHEN** a person marks the episodes of every podcast heard
- **THEN** none is new any more, and no article was marked read

#### Scenario: One folder
- **WHEN** they choose a folder in the question
- **THEN** only the episodes of its podcasts are marked heard
