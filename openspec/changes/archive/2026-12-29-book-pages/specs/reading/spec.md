## ADDED Requirements

### Requirement: Reading in pages

Above an article, and above a web page kept in the memory, a person SHALL choose whether its text scrolls, as it does at first, or is turned a
page at a time. The choice SHALL be kept on the device and SHALL NOT change other devices. In pages no line SHALL be cut
between two pages, nothing SHALL cover the text, and two pages SHALL stand side by side where both have room, unless the person chose the wide
column. A page SHALL turn with a swipe, with a tap at the sides of a touch screen, with the arrows, the space bar and the page
keys, with the wheel, and with two buttons on a computer; the numbers of the pages in view and how many there are SHALL be shown. A tap on a
link, a button or a highlight SHALL NOT turn the page. On a phone the tools SHALL leave as the person reads on, and a tap in the
middle SHALL bring them back. Who asked for less motion SHALL see no movement. The article SHALL open at the page with the words where the person
stopped, and SHALL stay at the same words when the size of the text or of the window changes, or when the text scrolls again. The
end of the text in view SHALL count as its end does when it scrolls. While the article is read aloud the page SHALL turn with the
voice, for who is on the page being said. Episodes, videos and the drawn pages of a PDF SHALL NOT offer the choice.

#### Scenario: On a phone

- **WHEN** a person chooses pages on a phone and taps at the right of the screen
- **THEN** the next page comes, the tools leave, and the number of the page is one more

#### Scenario: On a wide window

- **WHEN** a person reads in pages with the whole window for the article
- **THEN** two pages stand side by side and the right arrow turns both

#### Scenario: Back later

- **WHEN** a person leaves an article in the middle, in pages, and opens it on a device where it scrolls
- **THEN** it opens at the paragraph that was at the start of the page

#### Scenario: Larger text

- **WHEN** a person in pages makes the text larger
- **THEN** there are more pages, and the words they were reading are on the screen

#### Scenario: Listening

- **WHEN** the voice goes on to a page that is not in view and the person was on the one before
- **THEN** the page turns; one who had turned elsewhere is left there

#### Scenario: A long table

- **WHEN** a table is taller than a page
- **THEN** it scrolls inside its page, and none of it is lost
