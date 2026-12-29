## MODIFIED Requirements

### Requirement: Bringing in a Reader library

A signed-in person SHALL be able to bring in the whole library they had in Readwise Reader, from the two files it gives, the
CSV that lists it and the zip with its texts and files, chosen together in any order. They SHALL first see how many things it
holds, how many are new, how many go under Later and how many are left out.

What was still to read there SHALL be an article under Later, since the day it was saved, with its tags as collections; what was
archived SHALL be in the memory, as a saved link is. The text of a web page or a newsletter, a PDF and an EPUB SHALL come from
the zip, safe to show, and SHALL NOT need a web address. What only passed through its feeds SHALL be counted and left out. What
has neither a web address nor a text or file SHALL be counted and left out. A PDF or an EPUB that cannot be read SHALL NOT stop
the others; with a web address it SHALL be a link.

The same thing SHALL be there once: the same address, the same file or the same thing of that library. Bringing the library in
again SHALL add only what is new and give what is there only what it lacks; it SHALL NOT put back under Later what the person
read or took off, nor change a category or a note.

What is said in a YouTube video SHALL keep the times the zip gives it, as "A video with its words" (saving) has them. One brought in
without them SHALL get them from the same files, with its highlights, its note, its category and the place where the person stopped
as they were; when a highlight is not in the text with times, the text SHALL stay as it is.

The CSV alone SHALL work as a file of saved links. The zip alone SHALL be refused, saying that the CSV is needed with it. It SHALL be
possible in the app, on the API and the CLI. The demo SHALL bring in nothing.

#### Scenario: Seen first

- **WHEN** a person chooses the two files of their library
- **THEN** they see how much of it is new, how much goes under Later and how much is left out, and nothing changes until they say so

#### Scenario: To read and archived

- **WHEN** a library has an article still to read and one archived
- **THEN** the first is under Later with its tags, the second in the memory, each with the text of the zip and the day it was saved

#### Scenario: Without a web address

- **WHEN** a library has an EPUB and a newsletter that have no web address
- **THEN** both are there to read, from the zip

#### Scenario: From the feeds

- **WHEN** most of the list only passed through the feeds of Reader
- **THEN** none of it is brought in, and the person sees how many there were

#### Scenario: Twice

- **WHEN** the person takes an article out of Later and brings the same files in again
- **THEN** nothing is added, and the article is not under Later

#### Scenario: The times of a video

- **WHEN** a library with a video was brought in without its times, the person highlighted it, and they bring the same files in again
- **THEN** nothing is added, each paragraph of the video says when it is said, and the highlight and the note are there

#### Scenario: The list first

- **WHEN** the CSV is brought in alone, and later with the zip
- **THEN** the same things get their texts, and none is there twice

#### Scenario: The zip alone

- **WHEN** only the zip is chosen
- **THEN** the server answers 400, says that the CSV is needed with it, and nothing is kept
- **AND** the app says which export of Reader gives the CSV and asks for that file alone, keeping the zip

#### Scenario: A damaged file

- **WHEN** one PDF of the library is locked or damaged
- **THEN** the others are brought in

#### Scenario: Signed out

- **WHEN** someone signed out sends the files
- **THEN** the server answers 401
