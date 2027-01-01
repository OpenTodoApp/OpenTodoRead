# Design system

Read looks like OpenTodo because it uses OpenTodo's design system: its tokens, its type and its way of choosing a
design. The rules are OpenTodo's [design system](https://github.com/OpenTodoApp/OpenTodo/blob/main/docs/design-system.md);
this page says what Read has of it.

## Tokens

`web/src/index.css` holds OpenTodo's `--ot-*` values (OKLCH, light and dark) and maps them to the same utilities.
Choose a token by meaning: `bg-canvas` for the window, `bg-sidebar` for the sidebar's column, `bg-surface` for content, `bg-sunken` for wells,
`bg-hover` and `bg-selected` for state; `text-strong`, `text-default`, `text-muted`, `text-faint` to make text quieter
one step at a time; `border-default`, `border-soft`, `border-input`; `bg-accent` only for the one action, links and
focus. A source or a label takes a palette hue with `data-hue` and `bg-hue-soft text-hue`. Type steps are `text-hint`,
`text-meta`, `text-body`, `text-prose`, `text-h3`, `text-title`, `text-h2`, `text-h1`, `text-display`; an article's
text is the system serif, unless the person chooses another typeface above an article (`web/src/reader/textLook.ts`):
Literata, Inter or Atkinson Hyperlegible Next, all SIL OFL, in `web/src/assets/fonts/` (384 kB, loaded only once chosen). Formulas
are in STIX Two Math (SIL OFL, 392 kB, loaded only by a text with formulas on a device without a typeface for them).

`npm test` fails on a raw colour or a palette class in a screen, and when the two dark blocks differ.

### Themes

A person's theme is one of OpenTodo's documents (`web/src/theme/builtin/`, or their own), turned into the same `--ot-*`
tokens by OpenTodo's own code (`web/src/theme/kit/`). `web/public/appearance.js` puts them on the page's root before the
first paint and is the only place that does; `web/src/theme/appearance.ts` decides which. So a screen that uses tokens
is right in every theme, and one that needs a new colour takes a token OpenTodo has. Take OpenTodo's latest themes and
code with `node scripts/sync-themes.mjs ../OpenTodo`; nothing it writes is edited by hand.

## Primitives

`web/src/ui`: `Button` (primary, secondary, ghost, link, danger; sm, md, lg), `Field`, `Chip`, `Kbd`, `Problem`,
`Notice` (one line of status: info, success, warning, danger), `SaveBar` with `useDraft`,
`ui-range` (a slider in the hue around it; `--fill` is how much of it is full), `useModal`,
`Markdown` (the light Markdown a model writes, with `plainText` and `markdownSource`), `copyText`,
`Sheet` (the content of a page beside the sidebar), `Tips` (below),
`Icon` (a Lucide subset, ISC, in `icons.ts`; copy more from OpenTodo's `web/src/ui/icons/lucide.ts`).

Every scroller has the same thin scrollbar without a track (`index.css`, base layer), a little stronger while the pointer
or the focus is inside; a screen never styles its own. The strip of icons shows none.

`Tips` is mounted once, in `main.tsx`: a button or link that is only an icon shows its `aria-label` there, and its
`aria-keyshortcuts`, with nothing to add. `data-tip` says more than the name, or gives a tip to what is not a control.
The browser's `title` is not used; `npm test` fails on it and on an icon button without a name.

## The reader

The frame is OpenTodo's (proposal A of `Proposals/shell`, chosen on 2026-12-20): a 15rem sidebar from 1024 px with the
logo and name at the top, the destinations, what is talked about, sources in folders, labels, and the account at the
foot (`web/src/reader/Sidebar.tsx`, built from `SidebarItem` and `SidebarGroup`). On a
phone the menu button at the top of a screen opens it as a drawer.

Every page has one look (change `one-look`, 2026-12-29, after pixari asked for an app "veramente perfetta"): the surface, light as
the paper of an article, a `.page-title` in the serif, `.part-title` over a part, and a `.row-list` on the page itself, with
hairlines as wide as the text and no card around. `.page` is its room, one column of 56rem in the middle of the sheet for every page
(change `one-width`), so that no title and no edge moves sideways from one page to the next: never give a page a width of its own. A part as wide as
the sheet (the rows of a list, the title line of the Galaxy) keeps `--page-side` on each side. A plain search is a `.search-box`, a filter a flat pill on `bg-sunken`. On a phone the title comes
first and the menu (`MenuButton`) last. What lies at the foot has `.bar-fade` behind it, so that no line shows between two bars. A count of zero, an
empty chart or an empty column is left out.

Below 1024 px the settings take the look of OpenTodo's phone app (change `phone-look`, 2026-12-23): rounded groups on the ground (`bg-ground`, a step
under the canvas in light and in dark, from the theme's canvas). The lists had it too until `one-look`. A card on a phone is a reader's row: the source and when, the title, two lines of the article; no "New", no dot, no
pills, no visible dots (holding the card opens its sheet; the button stays for screen readers).

From 1024 px the person arranges the columns, kept on the device (`web/src/reader/useColumns.ts`). `Resizer` in `web/src/ui`
is OpenTodo's drag edge: a focusable separator on a column's edge that sets its `--col-w`; arrows, Home, End and a click
do what a drag does. The style of each column holds its width between limits, so the list and the article never get less
than 22rem and a chosen width comes back when the window has room. The round button on the sidebar's edge (`SidebarEdge`,
key `[`) folds it to a 3.5rem strip of icons. One column at a time is the
start: the list, and an open article in its place with the whole window. Key `]`, or the button at the top of the list and
of the article, puts them side by side. Alone, the list has the column of every page.

The sidebar is a step behind the content (proposal B of `Proposals/sidebar-depth`, 2026-12-24, after pixari found it flat
and all of one colour; picked by Claude, who was asked to build and merge): `bg-sidebar` is the canvas on its way to the
ground, with a trace of the accent, and the content is one `Sheet` on it, as OpenTodo's inset surface. Rows have three
tones under the current place, which is on `bg-sidebar-current` with its icon in the accent: the places in the default
text and medium, the person's own things in `text-own`, and `text-quiet` for those with nothing unread, icons, counts and
headings. Icons have no colours of their own: next to the accent they looked current. In the dark the sheet's canvas is
half way to the surface (`--ot-sheet`), as two near-blacks look the same. All of it is worked out from the theme's tokens, so it follows any theme.

An article that was edited (`Edits.tsx`, 2026-12-29) says when in one line under its title, which opens the paragraphs that changed on
`bg-sunken`: what went is `del`, muted, and what came is `ins`, underlined on `accent-soft`, so that neither is told by its colour alone.
One edited after the person was at it says so in its row or card, in words and without the accent.

The size and the width of an article's text are the device's too (`web/src/reader/textLook.ts`): four sizes, OpenTodo's
steps, and three widths, in one small menu above the article (`TextLookMenu`). They are `--read-scale` and `--read-width`
on the root. What is read (the text, its title, the summary, the quotes) multiplies its size by the first; the frame of the
app does not. A wider text widens the article's column, unless its edge is dragged after.

In the same menu a text can be read in pages (`web/src/reader/Pages.tsx`, change `book-pages`, 2026-12-29): CSS columns as tall as the page, in a
row that scrolls sideways with a stop at each screen, so a finger moves them as the system does. Two pages stand side by side where each
has 24rem. The room of the tools above and of the bar below is always kept, so that nothing covers a line or moves when they leave. What goes to a
place in a text uses `bring` and `goToPlace` (`places.ts`, `usePlace.ts`), never `scrollIntoView`, which knows nothing of pages. Inside `.pages` what
scrolls by itself cannot go on over the page: code wraps, and a table or a picture is never taller than one.

Above the account, and above the settings in the strip, are the person's other apps of the family (`YourApps.tsx`; a row of
icons without names, prototype A chosen by pixari on 2026-12-27, the same in every app). `AppMark` draws each mark: the frame in
the text's colour, its greens the same in every theme. The name is a tip.

The sidebar's places have no counts (`Proposals/calm`, A, chosen on 2026-12-24; before, three groups of eight with numbers):
Today, Podcasts, Library, Collections, Galaxy, Tables and Explore, then the front pages the person made, then what they pinned (`pins.ts`; the pin is above each list). What cannot wait is a
dot: a watcher that found something, a source that cannot be read. Who turns on "Folders, sources and unread counts" (Settings › Appearance, chosen on 2026-12-25 for who follows
many sources, off at first) has them under the pins (`SidebarFolders.tsx`): the arrow opens a folder, the name lists it; no hue dots there, as a dot is for what cannot wait. The library (`LibraryPage.tsx`) has the look of Today too. On a phone, whose bar has
four places, two doors side by side in the library lead to the galaxy and to what fits in one's time (`galaxy/GalaxyDoor.tsx`, `time/TimeDoor.tsx`); a third would go in the drawer. Everything else is reached from Explore (`ExplorePage.tsx`; the atlas too, at its top, so that the places stay few), which has the look of Today: the serif, `Piece` for an article, chips for names.
There is one way to put an article aside for good, Keep, with the bookmark: no star, no second place.

The podcasts (`web/src/podcasts/`, "In copertina", proposal A of `Proposals/podcasts`, chosen on 2026-12-27) are apart from the
articles, and each page there is on the colours of a cover (`Glow`: the cover itself, very small and blurred, never a colour we
pick): the first page on the episode to go on with, a podcast's on its own, an episode's too. Only there may a colour not come
from the tokens. The pictures are covers (`Cover`, an initial where there is none); buttons and lines keep the accent. The
large play button is for one episode in a page, a row has the outlined one.

The atlas (`web/src/atlas`, built on 2027-01-01 without a proposal, as the maintainer asked) is names in the reading serif on the page itself: no
canvas, no cards. Size says how many write of a name, place says whom it appears with, a dot says what it is. A pressed name glides to the middle and the others come around
it, so going from one to the next is one movement. In an article a name has a faint dotted line, the first time only and eight at most, and only those Read knows the kind of: links
keep their solid one. Read joins two names only when the person says so. Its door is at the top of Explore, as is "Talked about" there; the bar stays as it is.

What fits in the time one has (`web/src/time`, built on 2027-01-01 without a proposal, as the maintainer asked) is one page with three moments: how long, where one
is, and the end. The title is the answer ("I have 15 minutes") and the slider under it changes it. The `Ribbon` is the whole of it on one line: a piece for each
thing, as long as it takes, the accent for what is read and violet for what is heard, with the icon beside each name saying the same. It fills with what was read and heard,
never with time: nothing counts down. Over an article it takes the place of the line of progress. Its way in is the hourglass in the row of Today in the sidebar, not a place of its own; on a
phone a door in the library (`TimeDoor.tsx`).

The galaxy (`web/src/galaxy`, built on 2026-12-24 without a proposal, as the maintainer asked) is one canvas behind a list. A
group (a theme or a collection) has one of the accent hues; what is read is faint and what is kept has a ring, so that no
meaning is in a hue alone. Names, then smaller groups, then articles on cards show the closer one looks, and none covers another.
Everything the canvas can choose or do is beside it too, which is how a screen reader goes through it. Since 2027-01-01 it is a
place to work from: drawing around stars selects them and brings the `SelectionBar` of every list; an article has its `EntryBar`. On
a phone what is beside the sky is a `SkySheet` over its foot, with three heights; the sky knows how much is covered and lands its
flights, names and cards in the rest.
By source (2027-01-01), the same stars move into their source (`worlds.ts`), whose arms keep the colours of the themes: with a hundred
sources a colour each would say nothing. There what stands out is lines, rings and places: a line for sources that are alike, in the
accent when they carry the same news; an empty ring for one that is silent; a dotted ring with a plus, out of the map, for a subject to
begin. A name never lies over another source: it waits for a closer look. `Bulk` of the Sources page, `brief`, changes them.

The tables (`web/src/tables`, change `tables`, 2027-01-01, without a proposal, as the maintainer asked) are paper on a dotted ground. An article is a
white card with its title in the serif, a highlight has the marker under its words, a note is a coloured paper in the app's own type, a heading
lies on the table without one. The marker's yellow is that of the highlights everywhere (`.marker-line`, `.note-hue`). From afar (`FAR`) cards keep
their size and show only their title, larger. There is one bar at the foot: what can be added, or what can be done with what is chosen. Two panes at most
are beside the table, what to add on the left and the text on the right, and only a wide window has both. On a phone the table is first a list,
where nothing needs two fingers, and its tools are above the bar. Nothing is asked before it can be used: an empty table shows what could be laid on it.

The reader is "Quiete" (proposal C, chosen on 2026-12-20): the list beside the sidebar, its search, pills above the list
on phones (on a computer for one source or folder, whose read articles the sidebar has no place for), the article in large type. `web/src/Reader.tsx` holds the state; the pieces in `web/src/reader/` only draw
what they are given, each with a story in `Reader/Quiete` on the fixed data of `web/src/proposals/api-fixtures.ts`.

The filters of a search (`SearchFilters.tsx`, 2026-12-24) are a panel under the field, one line for each thing asked. Pressing one writes
it in the field: the text is the only state, so that the panel teaches how a filter is written and nothing is hidden in it.
What can be done with the words of a search (gather what is known of them, watch them, mute them) stands in one line under the field, each by name
(`SearchField`, change `same-hand`, 2026-12-31); only asking the AI is beside it.

What leaves the memory (`SharePage.tsx`, 2026-12-24) is behind one button of a kept thing, which has the accent while its page is shared.
The page itself is written by the server, in the type of an article and the colours of the default theme, light or dark as the reader's
device: no logo to press, nothing to sign up for. An address to give is always `AddressField`.

The edition ("Rassegna", proposal B of `Proposals/edition`) is out of the app since 2026-12-21: the maintainer no longer
wants the concept for now. `EditionView` and its stories stay in the workbench; the edition stays in the API, MCP and
`otr edition`.

Where an article's text ends, one quiet line (`WholeText.tsx`) says where the text is from: read whole from its page,
being read, or why not, with the one other choice beside it. Where the text may not be all of it, the way to the
original follows. The line is as high in every state, so nothing moves when the page arrives.

An article has one card in every list (`ItemRow`, chosen on 2026-12-22 with `Proposals/five-page`): one line with the source,
the minutes and the reason as a badge of a word or two, then the title on at most two lines, and the article's picture (`Thumb`, change
`comfort`): `narrowThumb` beside the title, `wideThumb` before the `EntryBar`, so that the bars stay in one column; without a picture no room is kept.
A list by date has a heading over each day, then over each month (`periodName`, `li.list-day`). What the whole list can do is in `ListMenu`,
one button with named rows: a new act of a list goes there, never as another icon beside the title. The page of a podcast and the list of what is kept have the same menu. The row never shows the article's text and
never grows, but for news that several sources carry: **+2 sources** beside its source opens the others under the title
(`VersionList.tsx`, 2026-12-29), indented on a hairline, the source quiet and the title in the text's colour. The whole reason is a tooltip on the badge.

Many entries are decided on at once in a list and in the library (pixari, 2026-12-29): `useSelection` holds what is chosen,
also what is not on the screen, and ends when the list is another. While choosing, a card is a checkbox (`choosing.tsx`: a
round tick at its start, `accent-soft` under it) and has nothing else on it: no `EntryBar`, no swipe, no drag. `SelectionBar` is
under the list, and on a phone in place of the tabs: the count, **Select all**, the decisions of `EntryBar` in the same order and
collections, which are a menu away for one. One undo takes it all back.

What a person decides about an entry is `EntryBar` (pixari, 2026-12-29: "more visible and consistent for every entry"; before, they showed
under the pointer and differed from place to place): read, later, keep, skip, then the dots, always in sight and always in that order. It is at the
end of a row that is wide, under the title of a narrow one, of a card and of an episode, and among the tools of the article's page, with words on a
computer; under the thumb on a phone. The button that is lit says where the entry is, so no other mark repeats it. `actsOn` is the one list of
them: a new action of every entry goes there. The dots, or a held finger, open `CardSheet`, a
`Dialog` with `menu`, which comes from the bottom on a phone and, with a pointer, opens beside the button (`ui/opener.ts`). A new list of articles uses this card; a kept thing has its own, because it shows
its highlight.

Today is "La soglia" (proposal A of `Proposals/calm`, chosen on 2026-12-24 over two columns with the first article open and
over a choice by the time one has; it replaces "La giornata accanto"): a page that begins and ends (`TodayPage.tsx`), on the
surface and in the serif of the articles. It holds one article large and the others small (`Piece.tsx`), and an end. It gave back
one highlight until 2026-12-26, when the maintainer found it out of place: it stayed there all day. Highlights come back in the
memory. On a day with fewer than five, what waits under To read is under them. Once all is read the end comes first. It counts nothing. The article is the only large thing: the greeting is
a quiet line. What explains the choice is in a dialog behind "Why these?" (`Day.tsx`): each of the five with one reason, never
what waits beyond them.
A front page (`web/src/fronts/`, 2027-01-01, built without a proposal as the maintainer asked for UI work then) is Today for one theme and has its look: `Picked` and
`Piece` with the page's name as the title, and the same end. Front pages are a group in the sidebar between the places and the pins, without counts; with none
there is one quiet entry. The dialog that makes one shows beside the form what the page would hold, and grows only as far as needed: how subject and places join
appears once both are there, and what to leave out behind its own button.

A `Piece` shows a source, the minutes, a title and the article's own picture; its decisions are under the title
(`EntryBar`). An article without a picture has only words: nothing is drawn in its place.

An article is read with nothing around (same proposal): the window is one `Sheet` with `whole`, the tools are five at most
and leave while the page goes down, the rest is in the sheet of the three dots, and what it is about comes after its text.
Keeping does not leave the article either: once kept, the bookmark opens `KeptMenu.tsx`, a `Popover` on a computer and a
`Dialog` with `sheet` on a phone (pixari, 2026-12-27: before, it went to the same article in the memory, with fewer actions). A kept article has that one page: opened from
the memory it lies over it, as from Explore, and the list there has the room to itself. `KeptView` is for what is no article.
A note is beside its highlight (`layBeside` in `web/src/memory/marks.ts`), in the margin where 16rem are free.

A long text has its contents behind a button among the tools (proposal A of issue #229, chosen by pixari over a column beside the text
and a list before it; `ContentsMenu.tsx`): a `Popover` on a computer, a `Dialog` with `sheet` on a phone. The tools stay five: Listen
goes to the sheet of the three dots, there only.

In the margin of an article that is alone in a window with room for it (`Outline.tsx`, 2027-01-01, after that choice, and only where it takes nothing from the text), the contents are beside the text in
place of that button: only names, in the quiet grey of the small text, the one being read dark, the parts of that chapter and no
others, and the minutes left. The paragraph the keys are on has a line beside it, `.at-hand`.

A PDF is read as text, and "Text / Pages" among its tools shows its pages (`PdfPages.tsx`, #222): on `bg-paper`, white in dark
too, as wide as the text and, larger, as the window; edge to edge on a phone; with one floating pill for the page and the zoom. What
acts on words (their look, Highlight) is not there. Without text there is no
switch and the pages open. It was built without a proposal in the workbench, from the issue.

Going back over highlights is "Una seduta" (proposal A of `Proposals/review`, chosen on 2026-12-24;
`web/src/memory/Sitting.tsx`): the whole window, one highlight at a time, three answers and an end. It never says how many wait or
how many days were missed.

Who follows nothing sees "Un indirizzo" (proposal A of `Proposals/first-use`, chosen on 2026-12-22, `FirstSource.tsx`) in
place of the list and the article: one question in the serif, one address to write, and two ways to bring what is read
elsewhere, an OPML file and the newsletters. The other empty lists keep their message at the top (`EmptyList`).

After the article come only things that are not it: similar articles (`Similar.tsx`) are a band across the page on
`bg-sunken`, in the app's type and never in the article's serif. The AI's summary (`Summary.tsx`) is light Markdown shown
by `Markdown`, which draws no links, images or HTML; under a hairline, its toolbar has the two copies on the left and, on
the right, the links that go along as small pills (`plus` off, `check` on).

The memory's "What do I know about…?" is the dossier (proposal A of `Proposals/ask-memory`, chosen on 2026-12-21,
`web/src/memory/Dossier.tsx`): the subject large on top, the AI's answer with numbers that match the kept rows (or one
line that counts what was kept and where), the person's highlights first, then the kept articles and what is new about
the subject, all as one row pattern under sentence-case group headings. What was kept on
an article's topic is a neutral well under its facts, with the closest highlight and every close kept article.

Every article is in one place, "Libreria" (proposal A of `Proposals/library`, chosen on 2026-12-27; `web/src/library/`,
stories in `Library/Libreria`): Later, the memory's first page and what was read were three, and what was read was in
none. Its parts are Recent, To read, Read, Kept and Never opened, by the day, with one search over all of them. A row
has the title in the serif it is read in, and at its end where the article is, in words (`StateButton`), which is also
how it is moved: a menu on a computer, a sheet on a phone, and the same button above the open article. A moved row
stays where it was, with an undo. The day is not said again under that day. Nothing is counted. Opening is not
reading: an article is read at its end. The routes are gone (the maintainer no longer liked them): each became a
collection with an order of its own, whose rows show their number.

Among many (`find-among-many`, 2026-12-31, tried with 19,000 articles): the library is the only search of articles, and a list leads to it
with what looks like its field, on the source, folder or collection it is of. Source, Collection and Date (`reader/Narrow.tsx`) are quiet
words with a chevron beside the parts; one that is set is tinted, says to what, and has its cross. The months are a calendar of years with
only those that have something, never a count. On a computer the library shows one line for each article (`reader/CompactRow.tsx`), with all
its decisions; `useLook` keeps the look of the lists and of the library apart, on the device. A phone has no such line: there the decisions
would not fit.

One way to file (`one-way-to-file`, 2026-12-31): the memory's categories are collections, with one icon, one picker with ticks and one page.
The page of a collection leads up and to those inside it in a line of names under its title (`reader/CollectionParts.tsx`), then has the last
three of its **Pages and books**, which are no article and would be lost after hundreds of them, then its articles. What Read has to ask is
not shown there. A level is written with "›", never with the slash of its path, and a row inside a
collection says only the rest of the name. Kept shows the collections in one line of names, without how many each holds.

Shaping them (`shape-collections`, 2027-01-01, stories in `Collections/Raccolte`): the page of every collection (`collections/CollectionsPage.tsx`) is a grid of
covers on its colour: up to three of the last pictures in it that are large enough, or its last titles in the serif. Those inside one are named under it and are on
its page. Everything about a collection is in its one menu (`useShaping`), the same there and on its page, and **Edit** is one dialog for its name,
where it is and its colour. The colour chosen, pressed again, goes back to the one it would have by itself. Dragging does what the menu does: the edges of a cover put beside, its middle puts inside. Each change is made at
once and has an undo; only deleting asks. The colour of a collection comes from `collections/hues.ts`, and its dot is `collections/Dot.tsx`, never `hueOf`: what is inside one looks like
it, unless it has a colour of its own.

Newsletters from the mail are "Chi ti scrive" (proposal A of `Proposals/mail`, chosen on 2026-12-21,
`web/src/sources/Mail.tsx`, stories in `Sources/Newsletter`): a "Newsletter" tab beside "Un sito" in "Aggiungi una
fonte"; first the mailbox (address, the server guessed from it, an app password, two promises), then the senders that
send newsletters as checkable rows, new ones chosen, with the folder they land in. New senders are proposed by one line
on the Sources page. A letter has no address of its own: the list and the article show a mail icon beside the source
and no "Open the original".

The statistics are "Il campo" (proposal A of `Proposals/stats`, chosen on 2026-12-21, `web/src/stats`, stories in
`Stats/Il campo`): every article of the period is a dot, a column is a day (a week or a month over long periods), and
what was opened and kept is the lit strip at the foot; the three large numbers are its legend. Charts are drawn by hand,
with one hue for what the person did (`stat-top`, `stat-mid`), grey for what only arrived (`stat-rest`), a tooltip, and
every number again in a table at the end. An insight has a button only when there is something to do.

That the server has a newer version is said by one notice at the foot of the window (`web/src/update/`), as OpenTodo's.
What must not be covered, or would be lost by a reload, carries `data-holds-notice`, and the notice waits; on a phone it waits for the open article too. It is neutral, not a warning.

An episode's player lives outside the pages (`web/src/player/`), as proposal A of `Proposals/podcast` ("Sotto la pagina"):
on a computer one 4rem line under everything, on a phone a pill above the bar at the foot. Until it has played since the app opened,
a phone shows nothing: Podcasts opens on that episode. On a phone what is paused leaves with an article's bar while one reads on, and what plays goes down into its room (`data-away`). It sets `--player-room`; what
is fixed at the foot of the window adds it. It names an episode by its cover, and steps aside while that episode is large in
view (`data-episode-here`). The episode's page has the whole player under its title, which stays beside the text on a wide screen; a list says what is left. Both use the pieces of `Controls.tsx`. An article said by the device's voice is in the same player:
headphones among its actions start it, the whole player is under its title while it is there, with the choice of the
voice, and the paragraph being said has the mark of an episode's.

What the person asks of the AI that chooses their five is "Provala subito" (proposal A of `Proposals/your-words`, picked
by Claude on 2026-12-24 while the maintainer was away; the others were two lists of wants, and the request on Today):
`web/src/settings/OwnWords.tsx`, first in Settings › Your five. Three small steps draw where the request is used; one
field holds it, and a version the AI rewrites lands in that field with a way back, never beside it to only accept; what
it would choose today is shown before anything is saved. An AI's text that a person will keep follows the same rule.

A video is its still picture until it is pressed (`Video`), in an article and in the memory. While it plays it stays at the top, no taller than about a third of the window,
so that what is said can be read under it, with the mark of an episode's on the paragraph being said; the tools of the article come back in the room above it. It says neither how to use the times nor
that a video has no transcript: the guide does.

## Help

As OpenTodo's: a screen does not explain itself with lines of text, it has one question mark right after its title
(`HelpLink`, `web/src/help`), which opens a page of the guide in a panel at the right, the whole screen on a phone, over
what the person was doing. One per screen or dialog, and one per settings section. The pages are `docs/guide/*.md`
(`docs/guide/README.md` says how to write one), also on the website. A screen that is empty until the person makes the
first thing may say what the thing is.

## Settings

As OpenTodo's (its `SettingsView`, `SettingsSection` and `SettingRow`): a page per section at `/settings/<section>`,
beside the app's sidebar, with the list of sections as a pane from 1024 px and their home at `/settings`. The settings lie
over the reader (`Reader` draws them in place of what is beside the sidebar), so leaving them finds it as it was. Going in
and out slides (`settings/motion.ts`). What an action did (`onNote`) shows for six seconds at the foot of the window and
goes with its section. Sections are flat with their rows between hairlines. A setting that applies at
once is a `Switch`; a choice in a form is a `Select` or an input in a row. Fields that belong together keep a draft
(`useDraft`) and save from the `SaveBar`, which shows only while something changed. A saved secret is never shown: its
field says it is saved, typing replaces it, a button removes it. Something that can be checked (a model, an address) has
a button beside it that tries the values on screen and answers in a `Notice` right there, not after a reload. One file
per section in `web/src/settings/`. A section starts from what it gives the person, then asks: Listening draws what each
service does and opens its form on request, Connected apps shows what is connected, then what else can be,
and connecting one takes the page until its steps are done.

A rule is built as "Il percorso" (proposal A of `Proposals/rule-builder`, picked on 2026-12-24 while the maintainer was
away, over a rule written as one large sentence and one made by touching words in real articles;
`web/src/settings/rules/`, stories in `Settings/Rules`): the article arrives, then one block for each condition, joined by a
line with the word that joins them, then what is done as rows to turn on. What it would take is beside it, or at the end on a phone,
where the count stays under the title. The page lists what exists first, with the way to make another at the top; without
any, it offers four to start from. The builder has an address of its own, so Back returns to the list.

## Workbench

`make storybook` opens it on http://localhost:6006: foundations, primitives and proposals, light, dark or side by side,
with an accessibility panel. It is never part of the app.

## Proposing a design

A new screen, or a new layout for one, is drawn first in `web/src/proposals/<change>.stories.tsx`, titled
`Proposals/<change>`, one story per alternative, with the primitives and fixture data. `make proposal-shots
NAME=<change>` writes each at 1280 and 390 px, light and dark, to `shots/proposals/<change>/`. The maintainer chooses;
then it is built, and the proposal file goes when the change is archived.

## Gates

CI checks every story that is not a proposal, as OpenTodo does:

- **Accessibility.** axe-core on every story, light and dark; a serious or critical violation fails. The tags and
  impacts, shared with the workbench's panel, are in `web/.storybook/a11y-rules.json`.
- **Visual regression.** Every story at 1280 and 390 px, light and dark, compared with its baseline in
  `web/src/ui/__screenshots__`. Baselines are made only in the pinned Playwright image (`.playwright-version`), because
  fonts render differently elsewhere: `make ui-baselines` rewrites them after a wanted change, and the failing job's
  `ui-check-report` artifact carries the new images too.
- **Tokens.** `web/src/ui/tokens.test.ts` refuses raw colours and palette classes outside `index.css`.

`make ui-check` runs the first two locally (Docker).

A person is drawn by `Face` (`web/src/ui/Face.tsx`, 2026-12-24): their initials or one of five covers in a palette hue, or their
photo. It is round; a source's initial (`SourceAvatar`) is square, so the two are never mistaken.
