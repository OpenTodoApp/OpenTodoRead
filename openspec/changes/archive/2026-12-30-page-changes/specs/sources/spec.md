## ADDED Requirements

### Requirement: Watching a page for changes

A person SHALL be able to follow a web page for what changes in it instead of for its articles, whether or not it has a feed: all
its text, the price it states for machines, or one piece of it, found by words the person writes. Before following, they SHALL see
each part with what it says now. A page with no feed and no list of articles SHALL be offered this at once. A page SHALL be followed
in one way at a time, and choosing another part SHALL start from what that part says now, bringing nothing in. A page without text
unless its scripts run SHALL be refused with 422 `no_text`, words that are not on it with 422 `no_words`. The page SHALL be reached
as any source is: never at a private address unless the owner allowed it, never signing in by a form, never running scripts. All of
it SHALL be on the API, the MCP server and the CLI, an OPML export SHALL keep the part, and it SHALL be closed on the public demo.

#### Scenario: A price

- **WHEN** a person looks at the page of a lamp whose shop states its price, and chooses to be told when it changes
- **THEN** they see "€49" as the price and the text of the page as the other choice, and follow the one they pick

#### Scenario: Sold out

- **WHEN** the person writes "sold out" and those words are on the page
- **THEN** the smallest piece of the page that has them is proposed, with what it says now

#### Scenario: Words that are not there

- **WHEN** the words are not on the page
- **THEN** the answer is 422 `no_words`, and the parts shown before stay

#### Scenario: Another part

- **WHEN** a person who watches the price chooses the whole page
- **THEN** nothing comes in until the page says something else

#### Scenario: On the demo

- **WHEN** somebody on the public demo asks to watch a page
- **THEN** the answer is 403 and the page is not fetched

### Requirement: What a change brings

Each time the watched part of a page says something else, one article SHALL come in, with the old words struck through and the new
ones underlined. Its title SHALL be the old text and the new when they are short, such as "€49 → €39". Its text SHALL be whole: it
is never replaced by the page. A change SHALL come in only when a second look, a moment later, says the same, so that what the page
writes anew at each request is no change; neither are lines that only moved. In a whole page, how long ago something was, when the
page was updated and how many times something was seen, rated or commented SHALL NOT count. When the part is gone, or almost all the
text is, it SHALL be told only if it is still so at the next look; when the same words are elsewhere on the page, the source SHALL
go on from there. The page SHALL be fetched as often as other pages, and SHALL NOT be called quiet or never read for not changing.

#### Scenario: A price goes down

- **WHEN** the price of a watched page goes from €49 to €39
- **THEN** an article "€49 → €39" comes in, once, and the person's devices are told if they asked for it

#### Scenario: Only noise

- **WHEN** a watched page now says "5 hours ago" and "1,377 views" in place of "3 minutes ago" and "1,204 views"
- **THEN** nothing comes in

#### Scenario: The site is down for an hour

- **WHEN** a watched page answers with a notice of works, and at the next look is as before
- **THEN** nothing comes in
