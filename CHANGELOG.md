# Changelog

What changed for the people who use or run OpenTodo Read. Versions follow [Semantic Versioning](https://semver.org);
until 1.0, a new 0.x may need a step, and it is written here.

## Unreleased

- **A page made to be slow no longer keeps the server busy.** One of a few megabytes could take it hours to tidy, each time it was fetched.
- **Articles behind a paywall are recognised.** Newspapers say on each page whether an article is for subscribers only: Read shows a small lock on
  those, and a rule can take them, such as to mark them as read when you do not subscribe. It is the new block **Paywall** in **Settings › Rules**,
  and before you save it looks at the newest ten articles to show what it would take. It needs no AI. Sites that do not open to a server are not known. The guide:
  [What is behind a paywall](docs/guide/rules.md).
- *For scripts and agents:* `paid` on an article, the condition `paid` in rules, `otr rules -if paid=yes` or `paid=no`, and `unseen` in the preview of a rule.
- **A folder of podcasts says how many episodes are left to hear** in the sidebar, as when it is pinned. It left the episodes out, and could show
  1 above podcasts with hundreds each ([#364](https://github.com/OpenTodoApp/OpenTodoRead/issues/364)).
- **The universe of your sources.** Choose **Sources** in the Galaxy, and every article flies into the source it comes from: each source is a small
  galaxy in the colours of what it writes about, near those that write about the same. Beside it, Read names the sources that carry the same news, the
  subjects only one or two of them write about, and some they hardly touch, with sources to begin from. Choose a source, or draw around many, to move
  them to a folder, change their room in your five or stop following them.
- *For scripts and agents:* `GET /api/v1/galaxy/sources`, `otr galaxy -sources` and the tool `source_map`.
- **"I have 15 minutes".** Say how much time you have, and whether to read, to listen or both: Read prepares what fits, with what you began and put off
  first, and then the best of what is new. Change one for another, begin, and go from one to the next without a list between them. What you hear goes on by
  itself, a long episode gives its next part, and then it is over: no countdown and no alarm. It is the hourglass beside **Today** (`g` then `i`), on a phone
  in the library, and it needs no AI. The guide: [The time you have](docs/guide/time.md).
- *For scripts and agents:* `GET /api/v1/sitting`, `otr sitting 15` and the tool `prepare_sitting`.
- **Front pages: more pages like Today, each for a theme of yours.** Say what one is about in your words, or give it words, folders, collections or
  sources, and it is in the sidebar with up to five articles a day on that theme, and then it ends. You see what it would hold while you write. It works without an
  AI, by what articles mean; with yours, the AI chooses. A list already open becomes one with **Make a front page of it**. Also with `otr front`, the API and MCP.
- **Your collections, as you want them.** A new page, **Collections**, shows them all with what is in them. Make one before you have anything to put
  there, give it another name or a colour, put it inside another, join two, drag them into your own order, or delete one: its articles stay in Read.
  Rules, pins and shared addresses follow, and one press takes any of it back. The guide: [Collections](docs/guide/collections.md).
- *For scripts and agents:* `POST`, `PUT`, `PATCH` and `DELETE` on `/api/v1/labels`, `covers=true` on `GET /api/v1/labels`, which now follows the person's order
  and lists empty collections too; `otr labels -make`, `-rename`, `-merge`, `-hue`, `-arrange` and `-remove`; the tool `change_collection`.
- **Tidy up, without the work.** In Collections, **Tidy up** gathers what you kept or put off and never filed, in groups, each with the collection it
  belongs in or a name for a new one. One press files a group, another files them all, and it can be undone. It needs no AI.
- **The right collection comes first** wherever you file something, and a few letters find any other. `c` opens the choice on an article, and `z` takes
  back the last change.
- **Choose many of the things you kept,** and put them all in a collection or take them out of the memory, with an undo.
- *For scripts and agents:* `GET /api/v1/tidy` and `GET /api/v1/labels/suggested`; `kept` and `forget` in `POST /api/v1/items/bulk`; `otr tidy`, and `kept:ID`
  and `forget` in `otr change`; the tool `suggest_collections`, and `kept` and `forget` in `change_articles`.
- **Add a source with whatever you have in hand.** A video gives its channel, an article its site, a link copied from Feedly or Inoreader the feed inside
  it, a page on GitHub the project's releases. On 109 real addresses of every kind, Read now finds the feed of 80, and before of 55. Most of the others are on
  networks that give no feed, such as Instagram or X: Read says which, and offers to look for the name on the web.
- **Many sources at once.** Paste a message full of links, or open or drop a file (the OPML of another reader, the bookmarks of a browser, any text): each
  source appears as it is found, and one press follows those you leave ticked.
- **Somewhere to start.** Ten subjects, each with a few sources chosen by hand, in Italian and English, on the first screen and where you add a source.
- **The articles of what you just followed appear by themselves,** and a feed that does not answer right now can be followed all the same.
- **Put right a whole group of sources in one press.** On the Sources page, those that do not work are tried again and looked for at a new address on their
  site, keeping their articles; those gone quiet or never read are unfollowed together, after asking once more. A new group, **Too noisy**, has those
  that write five or more articles a day of which you open hardly any, and gives them less room in your five.
- **Folders for the sources without one.** Under **No folder**, Read proposes one of your folders for each source that fits, from what it writes.
- **The list of sources has an order:** writes most, read least, silent longest, by name.
- *For scripts and agents:* `POST /api/v1/sources/{id}/mend` and `GET /api/v1/sources/folders`; `otr sources -mend` and `-tidy`; the tools
  `mend_source` and `propose_folders`. `care` of a source can now be `noisy`.
- *For scripts and agents:* `POST /api/v1/sources/look`, `POST /api/v1/sources/many` and `GET /api/v1/sources/starters`; `otr preview` and `otr add` with
  several addresses or `-file`, and `otr starters`; the tools `preview_sources`, `follow_sources` and `starter_sources`.
- **Hard texts read well.** Formulas are drawn, also those a page writes in TeX. The number of a note opens the note where you are, without losing the
  line. Code has colours and a button to copy it, tables keep their words whole on a phone, a YouTube video inside an article plays in its
  place, and texts in Arabic or Hebrew start from the right. Articles already on your server keep the text they were saved with: formulas and videos
  come with the new ones.
- **Look at the pictures.** Press one to see it as large as your screen, and go through all those of the article with the arrows or a
  swipe. Two taps, two fingers or the wheel bring it closer. Galleries are a grid, thumbnails of Wikipedia are as wide as the text, and large photographs that did
  not come now do, up to 25 MB.
- **The contents beside the text.** A long article alone in a wide window has its chapters in the margin, with the one you are in and the minutes
  left. After going to a chapter, one press brings you back to where you were.
- **On to the next article.** Pull past the end of an article on a phone, or press the space bar there once more, and the next one opens at once.
- **Highlight from the keyboard.** `.` and `,` go from paragraph to paragraph, `h` highlights it and `a` writes a note on it, or on the words you
  selected. Any key you had chosen yourself keeps doing what you gave it.
- **The Atlas.** The people, organisations and places your articles name are on a map, each near those it appears with. Press one and you have everything on it: who
  it is in the words of a source, what you highlighted and kept, its articles with the sentence that names it, and who writes about it. Then go on to the names around it. In an
  article, a name that leads to others has a faint dotted line; **Text size, spacing and type** has a switch for it. It needs no AI, and nothing leaves your
  server. When Read is wrong about a name you can say so: that two are the same, what one is, or that it is not a name. Your articles are read for names once after the update, in the
  background. Names now open their page, where they opened a list, and are no longer among the buttons over **Everything** on a phone. *For scripts and agents:* `/api/v1/atlas`, `otr atlas`, and the
  tools `atlas` and `change_name`.
- **The minutes to read are true.** They were counted on everything a page is made of, its links too: a page of Wikipedia said 206 minutes
  for what takes 72. Rules and filters by minutes (`minutes:<10`) go by the new count. Nothing is counted again for the days already in your statistics.
- **Work from the Galaxy.** Draw around some stars and mark those articles read, keep them or put them in a collection, all at once and
  with a way back. Colour the map by theme, collection or source; come closer, and the stars open into cards with titles and pictures.
  A collection shows the articles close to it that you have not filed yet, and a theme becomes a collection in one move. On a phone the
  sky has the whole page, with the list on a sheet you pull up. **See in the Galaxy** takes you there from an article, a collection or a
  source.
- **Better names for the themes of the Galaxy**: the words closest to what a theme is about, and no longer those of a single title.
- **Tables: a space to think in.** Lay articles, highlights and notes of yours on a table, move and link them, have them put in order by
  subject, and write a text beside them, with its sources numbered at the end, to copy or download as Markdown. Put things there from a collection,
  an article, a highlight, several articles at once or the stars you draw around in the Galaxy. On a phone a table is also a list. No AI is needed.
- *For scripts and agents:* `/api/v1/tables`, `otr table`, and the tools `list_tables`, `read_table`, `change_table` and `remove_table`.
- **Mark all heard, for every podcast or a whole folder,** behind the three dots of the podcasts, and of a folder that has articles too.
  *For scripts:* `episodes` in `POST /api/v1/items/read`
  ([#324](https://github.com/OpenTodoApp/OpenTodoRead/issues/324)).
- **Read a whole list without going back to it.** An article has arrows to the next one and the one before, with how many are left to read, and on
  a phone you swipe left and right. **Read**, **Later** and **Skip** now open the next article; to go back to the list instead, as before, turn off
  **After Read, Later or Skip, open the next article** in **Settings › Appearance**. **Mark read when going to the next article** is there too, off
  until you want it. With the counts in the sidebar on, **Unread**, **Podcasts** and what you pinned have theirs. *For scripts and agents:*
  `advance` and `readOnNext` in `/api/v1/appearance` and `set_appearance`, `otr theme -advance` and `-read-on-next`
  ([#322](https://github.com/OpenTodoApp/OpenTodoRead/issues/322)).
- **Add anything, from anywhere.** The plus beside the search in the sidebar follows a site or a podcast, saves a page or a text, takes files and
  pictures, or what you copied. The window to save something has a place to drop files, a button to choose several, and says which kinds it reads
  ([#325](https://github.com/OpenTodoApp/OpenTodoRead/issues/325)).
- **The iPhone app reads aloud in silent mode too,** as episodes already did. It needs the next version of the app
  ([#320](https://github.com/OpenTodoApp/OpenTodoRead/issues/320)).
- **From the demo to your own server, in the phone apps.** The demo has **Use your own server**, and the sign-in page **Change server**, so
  the app need not be installed again. It needs the next version of the apps
  ([#321](https://github.com/OpenTodoApp/OpenTodoRead/issues/321)).
- **Books and documents in your own S3 storage, if you want.** With `OTR_S3_URL` and its companions, the originals of your files go to AWS, MinIO,
  Garage, R2 or B2, and your disk holds those you opened last. Nothing changes without them
  ([how](https://github.com/OpenTodoApp/OpenTodoRead/blob/main/docs/install.md#books-and-documents-in-s3),
  [#292](https://github.com/OpenTodoApp/OpenTodoRead/issues/292); thank you @giba0 for the idea).
- **The whole text from a service of yours.** When a site gives its articles to no server, a source can have their text from a service you run: write its address, with
  `{url}` for the article's. Read takes the article's own page when it does not answer. Also `otr sources ID -text-service URL`, and for agents
  ([#356](https://github.com/OpenTodoApp/OpenTodoRead/issues/356); thank you @kpaede for the idea).

## 0.13.0 - 2027-01-01

- **Before you update, make a backup of your server, with `docker exec <container> /opentodoread backup`: there is no
  going back without one.** 0.12.0 does not open data that this version has opened. The backup is in `/data/backups` (without
  Docker, `opentodoread backup`). To return, [restore it](https://github.com/OpenTodoApp/OpenTodoRead/blob/main/docs/backups.md#restoring-and-a-drill)
  with 0.12.0. Backups made after the update do not open in 0.12.0.
- **Find an article among thousands.** The library can be narrowed by source or folder, by collection and by date, also while you search, and
  every list by date can go to a month.
- **One search.** The search of a list now opens the one of the library, which looks through every article, on that source, folder or
  collection.
- **One line for each article,** on a computer, to see many at once: the library starts so. **One line each**, behind the three dots, turns it off,
  and on in any other list.
- **One way to put things in order.** The categories of what you kept are now collections, with everything that was in them, so an article has one
  place to be filed whether you keep it or not. A collection shows its articles with all their actions, the pages and books you kept there, and
  what is in the collections inside it, such as Databases in Technology. What you take out of the memory stays in its collections. A feed you had
  already shared stays as it was.
- *For scripts and agents:* `label` in `GET /api/v1/items` and `category` in `GET /api/v1/memory` speak of the same collections, with what is kept and
  what is below; `collections` on what is kept, and `pages=true` for what is no article; `otr memory -no-article`; `pages` in the tool `search_memory`.
- *For scripts and agents:* `GET /api/v1/items/months`, `month` on `GET /api/v1/items` and `/items/ids`; `otr list -months` and `-month 2026-03`; the tool
  `list_months`, and `month` in `list_articles`.
- **Articles you already read no longer come back as new** from sources with more than 500 articles in their feed, or whose dates Read
  could not read. Each check brought back what the one before had left out
  ([#323](https://github.com/OpenTodoApp/OpenTodoRead/issues/323)). Dates such as `07.10.2026` are read now.
- **One broken feed or page cannot stop your server any more.** If Read trips on one, that source says so, and the others go on.
- **One article that Notion, your folder or your own address refuses no longer holds back the ones after it.**
- **Faster with many sources.** On a server with 200 sources and 70,000 articles, watchers are counted about ten times faster, **Later**
  opens in 7 thousandths of a second instead of 330, and the unread counts and Explore take less than half the time.
- **Back after days away.** When you were away for more than three days, Today chooses its five from all of them, not only from the last
  three days: the news most of your sources wrote about, and what came from sources that seldom write. At the end of the page **Skip the rest**
  clears what else came in meanwhile, except what you put off, began or kept, and can be undone. Turn it off in Settings › Appearance.
- *For scripts and agents:* `away` in `GET /api/v1/today`, `days` in `POST /api/v1/today/again`, `POST /api/v1/today/skip-rest`, `welcomeBack` in the
  appearance; `otr today -days 10`, `otr today -skip-rest`, `otr theme -welcome-back off`; `days` in the tool `get_today`, and the tool `skip_rest`.
- **Security: a page you watch, or the `robots.txt` of a site whose whole archive you read, can no longer keep the server busy for a long time.**
  One made for it could take half a minute at each look, or more than an hour for an archive.
- **The demo leads to the website.** The public demo has a link to read.open-todo.app on its first page and in the line at the top.
  Your own server does not show it.
- **What you kept looks like the rest of the library.** A category, and what you know about a subject, have the same title, rows and menu as
  every other page, on a computer and on a phone, where the menu button was missing. **Order** is now **Put what is new in its place**,
  behind the three dots.
- **What to do with a search has its name.** **Watch**, **Mute** and **What do I know about…** are together under the field, instead of
  icons beside it, and the search for new sites in Explore looks like every other search.
- **A podcast’s page has one menu,** with its actions by name, as lists have, and an episode you heard can be played again from its row. An
  episode no longer ends by proposing an article to read.
- **Sources start with the search,** and the card of a source that wrote next to nothing has no empty chart.
- **A folder of podcasts opens the podcasts' place** also when one of its sources has no article or episode yet. It opened an empty list
  that said everything was read. Thanks to giba0 (@giba0).
- **The Galaxy is back at hand.** It has its place in the sidebar, under the library, and the keys `g g`. On a phone, a strip of stars at the
  top of the library opens it.
- **OpenTodo Wall among your other apps.** When Wall is on the list in your OpenTodo, its icon is at the foot of the sidebar, beside the
  others.
- **A feed cannot fill the disk of your server.** One that gave its articles a new name at every fetch left a few more names noted each
  time, without end. What is noted of one source now stays within a few megabytes.

## 0.12.0 - 2026-12-30

- **Before you update, make a backup of your server, with `docker exec <container> /opentodoread backup`: there is no
  going back without one.** 0.11.0 does not open data that this version has opened. The backup is in `/data/backups` (without
  Docker, `opentodoread backup`). To return, [restore it](https://github.com/OpenTodoApp/OpenTodoRead/blob/main/docs/backups.md#restoring-and-a-drill)
  with 0.11.0. Backups made after the update do not open in 0.11.0.
- **The whole archive of a source.** Turn on **Whole archive** in the card of a source, and Read goes back and brings in the older articles
  its site still gives, years of them, instead of keeping the newest 500. They come in as already read, a page every few seconds, and the
  card says how far it is. Not every site gives them.
- *For scripts and agents:* `archive` in `POST /api/v1/sources/bulk` and on each source; `otr sources ID -archive on`; `archive` in the tool
  `change_sources`.
- **Be told when a page changes, such as a price.** Write the address of a page in **Add a source** and choose **Tell me when this page changes**:
  its price, the whole page, or the piece with words you write, such as “Sold out”. Each change is an article, `€49 → €39`, with the
  old words struck through and the new ones underlined, and can notify your devices. Pages are looked at every three hours.
- *For scripts and agents:* `watch` and `notify` in `POST /api/v1/sources`, `watch` and `words` in its preview; `otr preview URL -watch page`
  and `otr add URL -watch price`; the same in the tools `preview_source` and `follow_source`.
- **A notification for each new article of a source.** Turn on **Notify new articles** behind the three dots of a source, or **Notify new
  episodes** on a podcast’s page, or choose the sources in Settings › Notifications. Touching one opens its article; when more than three
  come together they are one notification. It is off until you turn it on.
- **Notifications in the phone apps,** for watchers and for sources, with no server of ours in between: the app asks yours. On Android that
  is about every 15 minutes; on an iPhone iOS decides when, and it can be hours. It needs version 0.12.0 of the apps.
- *For scripts and agents:* `notify` in `POST /api/v1/sources/bulk`; `otr sources ID -notify on`; `notify` in the tool `change_sources`.
- **Follow a subject on the whole web.** A watcher can also find new articles on sites you do not follow: tick **Look on the whole web too**, or
  search a subject in Explore and choose **Follow this subject on the whole web**. It uses the search engine you connected, with your
  own key, three times a day; articles come in under the name of their site, with the watcher's dot and notifications.
- *For scripts and agents:* `web` on watchers in the API; `otr watch -web on`; `web` in the tools `watch` and `change_watcher`.
- **Read an article in pages, like a book.** Choose **Pages** in the **Aa** menu of an article, or of a web page you kept, and it turns a page
  at a time instead of scrolling: two pages side by side on a wide window, one on a phone. Swipe or tap at the sides, press the arrows or the
  space bar, or turn the wheel. It opens at the page where you stopped, and turns by itself while the article is read aloud. Each device keeps
  its own choice.
- **See what changed in an article after it came out.** When an article is edited, a line under its title says when: open it for the
  paragraphs that changed, with the old words struck through and the new ones underlined. It starts from what you had read, or from the
  article as it came out. One that changed after you read it says **Edited** in the lists. Edits from before this version were not kept.
- *For scripts and agents:* `GET /api/v1/items/{id}/changes`, and `edited` on an article; `otr read ID -changes`; the tool `article_changes`.
- **Lists you can look through at a glance.** The rows of a list and of the library show the picture of the article, and a list is divided by
  day, then by month. **Cards view** has large pictures, and a card without one shows the first words of the article.
- **Today, once you have read it all, says so and what comes next.** One title, **Five more** right under it, and below what you read today.
- **One menu at the top of a list, in words.** Pin, share, oldest first, cards, mark all read and the rest are behind the three dots, each with
  its name, instead of a row of icons.
- **More room on a phone.** An episode you have not gone on with yet no longer lies over every page: it waits in Podcasts, which opens on it. The
  list of the settings and the shelves of what you kept are shorter.
- **Decide on many articles at once.** The ticked square at the top of a list and of the library lets you choose articles by hand, a whole
  list, or everything from a source, also what is not on the screen yet. Mark them read, put them off, keep them, skip them or put them in a
  collection together; one **Undo** takes it all back. **Select** is also behind an article's three dots, `Ctrl` or `Shift` with a press
  begins it, and so does `v`.
- *For scripts and agents:* `GET /api/v1/items/ids`, `POST /api/v1/items/bulk` and `/bulk/undo`; `otr change`; the tool `change_articles`.
- **Every page has the same width on a computer.** Going from Today to a folder, the library, what you kept, Podcasts, Explore or the
  Galaxy, the title and the edges stay where they are. The categories of what you kept are now on the right, and every page of the settings
  has one width too.
- **No empty band under a long page on a computer.** In the Galaxy, in the answers from your memory and with the narrow sidebar, the
  window could scroll past the end of the app.
- **Explore finds new sites on the web.** Write a subject at the top of Explore: Read searches the web, reads who recommends what, and
  shows the sites that you can follow and that still write, with how much and who recommends them. Follow one with one press, or have it
  never proposed again. It needs a search engine of yours, asked for at the first search: Tavily gives a key without a card, Brave and
  Exa work too, and so does your own SearXNG. The key stays on your server. On the first screen and in **Add a source** you can write
  a subject as well.
- *For scripts and agents:* `POST /api/v1/discover` and `/discover/refused`; `otr find`; the tools `find_sources` and `refuse_site`.
- **The same buttons on every entry, always in sight.** Read, Later, Keep and Skip are now on every row, card and episode, in the same
  order, and on the article's own page, with a pointer or a finger. The one that is lit says where the article is; press it again to take
  it back. Collections and the thumbs are behind the three dots beside them.
- **What you kept, without leaving the page.** The lit bookmark on a row opens its category, its note and the way out of your memory, there.
- **On a computer the three dots open a menu beside them**, not a window in the middle of the page.
- **What you kept looks the same everywhere.** A category of your memory lists it as the library does: title, source, place and day, with the bookmark that opens its menu.
- **Easier to see in the dark.** Searches and filters stand out from the page, in every theme.
- **Podcasts open on the episode you are hearing**, never on another one beside it.
- **Podcasts you are done with go away.** An episode marked heard could stay at the top of Podcasts for good, and *Let it go* did nothing
  to it. Now **Mark heard** sends it away at once, from the page, the player and Up next, with an Undo. It is on the podcasts' page, on
  the episode's own page, always with the same name. The first episode of the page has the whole player, too.
- *For scripts and agents:* the episodes half heard (`show=listening`, `otr listen`) no longer include those you marked read.
- **Each piece of news once.** When several of your sources carry the same news, a list shows it on one row. Beside its source, **+2
  sources** opens the others under it, each with its title. Read one, put it off or skip it, and the others are no longer unread. Read
  also recognises the same news much better than before, by its title and its text, on your server and without AI. If you want every
  article on a row of its own, turn off **Show each piece of news once** in Settings › Appearance.
- *For scripts and agents:* `versions` on the articles of a list, and `newsOnce` in the appearance (on by default); `otr theme -news-once`
  and `(+2)` after a title in `otr list`. With it on, a list, its counts and `POST /api/v1/items/read` with `ids` take the articles on one
  piece of news together.
- **One look everywhere.** Lists, sources, statistics and the library are now on the same light page as Today and your articles, with the
  same titles, starting at the same place on every page. Sources no longer begin with boxes at zero, and on a phone the library shows
  Recent, To read and Kept, with the rest behind the three dots.
- **Line spacing and typeface.** The two letters above an article also set the space between the lines, and the typeface: your device's,
  Literata, Inter or Atkinson Hyperlegible, whose letters are easy to tell apart. They come from your server (384 kB in all, SIL Open Font
  License), and only once you choose one.
- **Today on quiet days.** When fewer than five articles are worth choosing, Today goes on with what you have under To read. Once you have
  read everything it says so first. The words of a sponsor no longer stand for an article's first words.
- **A paused episode no longer covers what you read** on a phone: it steps aside with the other buttons, and comes back when you scroll up.
- *For scripts and agents:* `GET /api/v1/today`, `otr today` and the tool `get_today` have `waiting`, what is under To read on a day with
  fewer than five.
- **Rules in your own words.** With an AI set up, write a rule as you would say it, in *Settings › Rules*: “put long interviews with
  scientists off to the weekend”. Read makes the rule, shows what it would take, and saves it only when you say so. A rule can also say
  what an article is about, such as “celebrity gossip, not cinema”: your AI reads the start of each new article and decides, which costs a
  little for each. Without an AI, rules are made with blocks as before.
- *For scripts and agents:* `about` among the conditions of a rule, `ask` in `POST /api/v1/rules/preview`, `otr rules -say`. The answer of
  `POST /api/v1/rules/draft` now fills `when` and `then`; `words`, `field` and `action` are there only when they say all of the rule.
- **Русский.** Read speaks Russian, whole: the app, the reasons of your five, the answers of your AI and the digests in OpenTodo. It
  follows the language of your device, and *Settings › Account › Interface language* chooses another one, for each device. It was
  written without a native speaker: tell us what sounds wrong.
- **The widget has the five of the day before you open Read.** It asks your server about every hour, from 5 in the morning, and shows as
  read what you read elsewhere. If the server does not answer, the five it has show their day. This needs version 0.12.0 of the phone
  apps. On an iPhone, a server that asks for a certificate leaves the widget as it was.
- **An address for newsletters.** With your mailbox connected, Read makes an address that only you know. Subscribe with it, and whoever
  writes to it is followed by itself. Change it when you want. A mailbox that is only for newsletters can be connected as such, too, and
  a newsletter you stop following does not come back.
- *For scripts and agents:* `POST` and `DELETE /api/v1/mail/address`; `otr mail -address new|off`; the tool `newsletter_address`.
- **Word documents, pictures and pasted text.** Bring a `.docx` or a picture as you would a book. Drop files anywhere on Read, or paste a
  text or a picture: it goes among those to read, and into a collection if you say which. A Word document keeps its headings, lists,
  tables, notes and pictures.
- **Bluesky and Mastodon as they are meant to be read.** A thread is one article, a quoted post is shown inside with who wrote it, and
  pictures keep their descriptions. A post with a content warning shows the warning, and opens when you ask. You can also follow a feed
  that somebody made on Bluesky, by the address of its page. A short post no longer has its first words twice, as title and as text.
- **Follow the people you follow.** Look at your own Bluesky or Mastodon account in **Add a source**, choose **Whom they follow**, and
  pick those to read here. If your account hides them, or for YouTube, import the file that Mastodon or YouTube lets you download.
- *For scripts and agents:* `GET` and `POST /api/v1/sources/follows`; `otr follows`; the tools `list_follows` and `follow_follows`.
- **Your folders and sources in your own order.** With the folders in the sidebar, drag a source or a folder where you want it, into a
  folder or out of it. `Alt` with an arrow does the same, and on a phone the two arrows beside **Sources**. It is the same on
  all your devices.
- **Your own keys.** **Settings › Keyboard** lists every shortcut, each with up to four keys that you press to add. One button makes the
  arrows do everything, beside `j` and `k`. New: mark read or leave unread and go to the next (`Ctrl+↓` and `Shift+↓` in a list,
  `n` and `u` in an article), `m` in a list, and `f` for the whole text. On a computer the whole text has a button above the article too.
- **A source and a folder remember what they show:** unread, all or, new, only what you have read.
- **Read without the five.** Turn off **Open on the five of today** in Settings › Appearance, and Read opens on every unread article, by
  date, with nothing chosen for you. **Mark read at the end of an article** can be turned off too.
- *For scripts and agents:* `PUT /api/v1/sources/order`, `show` in `PUT /api/v1/items/order`, and `fiveFirst`, `readAtEnd` and `keys` in
  the appearance; `otr sources -arrange`, `otr list -show … -remember`, `otr theme -five-first`, `-read-at-end` and `-key`; the tool
  `arrange_sources`.
- **Up next: line up what you will hear.** Episodes and articles together, one after the other. Add them from their actions, or a whole
  podcast, collection or search at once; move them by dragging; or ask for episodes that fit in 15, 30 or 60 minutes. The next begins
  when one ends, unless you say to stop. It is the same on all your devices. A rule can add the new episodes of a podcast to the end.
- *For scripts and agents:* `GET`, `POST` and `PUT /api/v1/queue`, `DELETE /api/v1/queue/{id}` and `POST /api/v1/queue/fill`; `otr queue`;
  the tools `list_queue` and `change_queue`; the action `queue` in rules.
- **What you keep goes to Notion by itself.** Connect Notion, a folder of files (Nextcloud, ownCloud, a NAS; Obsidian opens it as
  notes) or an address of yours (n8n, Zapier, Make, a script) in Settings › Other services, with your own token or password. From
  then on the articles you keep, with your highlights and notes, arrive there within a few minutes, and again when they change. You choose
  whether everything goes or only what you highlighted, and with its text or not. What you change over there is never written over, and
  nothing is deleted there. Nothing is sent until you connect one. *For scripts and agents:* `otr services`, `GET /api/v1/services`
  and the MCP tools `list_services`, `set_service_choices` and `send_to_service`.
- **Your books and PDFs no longer make every backup bigger.** Their originals are now files in the data folder, `originals/`, and
  not in the database. The backups share one copy of each, in `backups/originals/`. What you brought in before moves there by itself
  after the update, while Read works; nothing to do, and nothing is lost if it is stopped halfway. *If you copy your backups
  elsewhere, copy the whole folder, `originals/` too:* an archive alone no longer has the books' and PDFs' originals.
  [How it works, and how to get the room back](https://github.com/OpenTodoApp/OpenTodoRead/blob/main/docs/backups.md). Thanks to
  giba0 (@giba0).
- **A lost original can be put back.** If the file of a book or PDF is missing, Read says so; bring the same file in again and it
  goes back to the article it had, with its highlights.
- **A large library comes in behind a proxy too.** What is in front of a server often takes only small files at once, 100 MB for
  Cloudflare, so a Readwise Reader library never arrived and Read said that the server could not be reached. The app now sends the file in
  parts and shows how much has gone, with nothing to set, and sends it once rather than twice. When a proxy does refuse something, Read says
  so. *For scripts and agents:* `otr import` does the same, and there is `POST /api/v1/memory/import/parts`. Thanks to giba0 (@giba0).
- **The videos of a Readwise Reader library play in Read.** A YouTube video you kept has its player above its text, as an
  article does, and what is said keeps its times: press a paragraph to watch from there, and the text follows. If you brought your
  library in already, choose the same two files again: the videos get their times, and your highlights and notes stay. Thanks to
  giba0 (@giba0).
- **On a phone, the tools of something you kept stay at the top as you read it.** They went away with the text. Thanks to giba0
  (@giba0).
- **A book shows its own list of chapters.** The contents of an EPUB are the ones the book comes with, also when its text marks no
  headings; without them they are the headings, as before. It is for the books you add from now on. Thanks to giba0 (@giba0).
- *For scripts and agents:* `chapters` on a book read on its own (`GET /api/v1/items/{id}`): the name, the depth, and the id in
  `content` where each starts.
- **Lists as cards.** The grid button at the top of a list shows its articles as cards with their pictures, as Today and Explore do,
  and back to rows. The choice is kept on the device, and lists stay rows until you press it. A card decides as a row does. Thanks to
  winslowb (@winslowb).
- **Українська.** Read speaks Ukrainian, whole: the app, the reasons of your five and the digests in OpenTodo. It follows the language
  of your device, and *Settings › Account › Interface language* chooses another one, for each device. Thanks to Oleksandr (@kryvets).
- **Read starts again on shared web hosting.** Since 0.8.0 the program stopped at once where the system has no `/proc`, as on some
  Plesk hosting. It starts, and PDFs are still read in a process apart.
- **Translate into your language.** Articles and the words you select are translated into the language you choose above a translation or in
  Settings › AI, whatever language the app is in: Spanish, German, French and thirty more. The device remembers it. Summaries can be in the
  same languages.
- *For scripts and agents:* `lang` of a translation and `language` of a summary take any of these languages by its code, as do
  `otr translate`, `otr explain -translate` and `otr summary` with `-in`. A translation into a code Read does not know is now refused, where it
  came in English.
- **The unread counts in the sidebar keep up.** They are read again when you open a list and when you come back to the app, not only
  once a minute, and no longer stay old when another part of the sidebar cannot be read.
- **Highlight as much as you like.** A selection over more than one paragraph, a line break, a list or a table is highlighted, where it
  was refused. The bar stays in view when a selection is longer than the screen.
- **Security: an article made to be heavy no longer slows the server.** A page with hundreds of quotes one inside the other, sent to a connected
  service, a word of hundreds of thousands of letters in an article that changed, or a Mastodon server that answers with countless replies to
  one long post could use a lot of the server's memory or time.

## 0.11.0 - 2026-12-28

- **Updating needs no step.** The data does not change shape, and 0.10.0 still opens what 0.11.0 has opened, so you can go back. If
  you come from 0.9.0 or earlier, read the first line of 0.10.0 below and make a backup before you update.
- **Articles you pay for, whole.** In the browser extension, turn on "Whole articles from this site, as I open them" on a site where
  you are signed in. Each article you open there, on a computer, is then whole in Read too, which had only what the feed gives. Your
  password and your session stay in the browser. The extension does not update itself: install it again from this release.
- **Your other apps, one press away.** With your OpenTodo linked, the sidebar ends with the icons of OpenTodo and OpenTodo Family,
  and Read adds itself to the list OpenTodo keeps, so they show Read too. The list needs OpenTodo 1.32.0; with an older one, Read
  shows OpenTodo alone. Read says its address (`OTR_PUBLIC_URL`, or the one you sign in at) to your OpenTodo for this.
- **Contact us.** The sign-in page, Settings › About and the first screen of the Android app say how to reach the people who make Read.
- *For scripts and agents:* `POST /api/v1/saved` takes `fill`, which gives the page you send to an article Read has, and saves nothing
  when it has none. `GET /api/v1/opentodo/apps` lists the other apps.

## 0.10.0 - 2026-12-28

- **Before you update, make a backup of your server, with `docker exec <container> /opentodoread backup`: there is no
  going back without one.** 0.9.0 does not open data that 0.10.0 has opened. The backup is in `/data/backups` (without
  Docker, `opentodoread backup`). To return, [restore it](https://github.com/OpenTodoApp/OpenTodoRead/blob/main/docs/backups.md#restoring-and-a-drill)
  with 0.9.0. Backups made after the update do not open in 0.9.0.
- **Every article in one place: the Library.** It takes the place of Later and Memory, and holds what you opened, put off, read,
  skipped and kept, by the day, with one search over everything, also what you read long ago. Each row says where the article is,
  in words; press them to move it. The phone's bar has four places instead of five. `g` `l` opens it, `g` `m` what you kept.
- **Opening an article no longer marks it read.** It is **Started** until you reach its end or say that it is read, so what you
  only looked at does not disappear. What was opened is not offered again among your five. What you pinned opens on all its
  articles, not only the unread.
- **Podcasts have a place of their own.** Episodes are no longer among the articles: not in Today, nor in the lists and counts of
  what is unread. **Podcasts**, where Listen was, opens on the episode you left halfway, on the colours of its cover, then the
  podcasts you follow and what is new by the day. Each podcast has its page, with all its episodes, also from the oldest. The
  library's search and the other RSS apps still have the episodes. After updating, podcasts are read once more for their covers.
  A cover of more than 3000 by 3000 pixels is shown as it comes, so that no feed can fill the server's memory with one.
- **Routes are gone.** Updating turns each into a collection with the same articles in the same order, and what you had written on
  its stops into notes.
- *For scripts and agents:* `state` on an article (`new`, `later`, `started`, `read`, `skipped`), the lists `show=recent`, `toread`,
  `read` and `new`, in the API, `otr` and MCP. `/api/v1/routes`, `otr routes` and the tools for routes are
  gone.
- *For scripts and agents:* lists over many sources give articles only. Ask for episodes with `show=episodes`, `show=listening`,
  `kind:podcast` or their source. A source says `podcast`, `picture` and `about`, and an image has a small copy with `w=640`.
- **The sidebar ends with your account.** The line under it with the name and version is gone; the version is in Settings, under
  About.
- **The contents of a book mark the right chapter.** On a computer, after going to a chapter, they marked the one before it.
- **On iPhone, the app itself stays as it is for now.** The Library and Podcasts come from your server, so they are there too.

## 0.9.0 - 2026-12-27

- **Updating needs no step.** The data does not change shape, and 0.8.0 still opens what 0.9.0 has opened, so you can go back. A
  backup first is a good habit all the same: `docker exec <container> /opentodoread backup`.
- **Sign in with your own provider.** Authentik, Keycloak, Authelia, Pocket ID or any other OpenID Connect provider, with its second
  factor and passkeys. Name it in `OTR_OIDC_ISSUER`, `OTR_OIDC_CLIENT_ID` and `OTR_OIDC_CLIENT_SECRET`
  ([how](https://github.com/OpenTodoApp/OpenTodoRead/blob/main/docs/install.md#sign-in-with-your-own-provider)), then connect it
  in Settings › Account: only the account you connect can come in. `OTR_OIDC_SSO_ONLY=true` turns the password off from then on.
  If the provider is ever lost, `opentodoread reset-password` disconnects it and gives you a password. The Android app
  signs in with it too, in the phone's browser, once it is updated.
- **Keeping an article never takes you away from it.** Press the bookmark of an article you kept and its note, its category, its
  routes, its highlights, sharing and taking it out are there, over the article.
- **An article you kept is the same page wherever you open it**, from the memory and the routes too: you can listen to it, summarise
  it, translate it and put it in a collection there. Going back leaves you where you were. Web pages and books you kept have
  their own page, as before.
- **Do anything from one field.** `⌘K`, or `Ctrl+K`, opens the command bar: type part of a name to go to a source, a folder, a
  collection, a watcher or any screen, or to add a source, save a page or make a watcher. Thanks to giba0 (@giba0).
- **Go anywhere from the keyboard.** Press `g` and then a letter: `t` Today, `h` Listen, `l` Later, `m` Memory, `e` Explore, `s`
  Settings. In a list the arrows move as `j` and `k` do. Press `?` for all the keys, those of the screen you are on first. The keys
  you know stay as they were. Thanks to giba0 (@giba0).
- **Follow someone on Mastodon or Bluesky by their name.** In **Add a source**, write `@name@server` or `@name.bsky.social`: their
  public posts arrive as any other source's. The address of their page worked already. *For scripts and agents:* the same wherever a
  source is added.
- **The contents of a book.** A book, or a long article with headings, has its chapters behind a button above it, with the minutes each
  takes and the one you are in. Press one to go there. In those texts **Listen** is behind the three dots. Thanks to giba0 (@giba0).
- **Move your whole Readwise Reader library here.** In the memory, choose + and then the two files Reader gives, the `.csv` and the
  `.zip`, together. What was still to read goes under Later with its tags, what you had archived in the memory, with the texts,
  PDFs, EPUBs and newsletters. What only passed through your feeds stays out, nothing is there twice, and the same files again bring
  in only what is new. Thanks to giba0 (@giba0). *For scripts and agents:* `otr import FILE FILE`, `multipart/form-data` with both files on
  `POST /api/v1/memory/import`, and `later` and `feed` in its answer.
- **More filters for a search.** Books, PDFs, videos and what you left in the middle are in the panel. You can also write
  `collection:shortlist`, `site:arxiv.org`, and commas for any of a few, as in `kind:book,pdf`. Thanks to giba0 (@giba0). *For scripts and agents:* the same
  wherever a search is read.
- **See again what you have read of a source.** On a computer too, above the list of a source or a folder you choose between what is
  unread, all and later; and when all is read, one press shows it.
- **Read at your own pace, without being asked.** In Settings › Appearance, under Lists, turn off **Stop every five articles**, so that a list
  to read goes on until its end, or **Suggest rules from what I skip**. Both are on, as until now, and Today stays five. *For scripts and
  agents:* `fiveAtATime` and `suggestions` in `/api/v1/appearance` and in the MCP tool `set_appearance`, `otr theme -five off -suggest off`.
- **Today is only for what is new to read.** It no longer gives back something you highlighted: your highlights, and going back
  over a few, are where the memory opens.
- **Later lets go of what you have read.** An article read to its end stayed in the list when you went back, until the list was loaded
  again. Now it is gone at once.
- **Mark an article read with one press on a phone.** **Read** is beside Later, under the article: it marks it read and goes back to
  the list. Pressed on what is read already, it makes it unread.
- **Read says when your server does not answer.** It opened the copy on your device without a word if the phone had a network but the
  server was off, or behind a VPN that was. Now a line at the top says so, the menu keeps what you pinned, and the list is read again
  by itself once the server is back.
- **The Android widget shows all five.** At its usual size the fifth was cut off. Made taller, it also has where each one is from.
- **Settings › Tokens is now Connected apps.** What uses your Read comes first, then what else you can connect. Its address and
  the tokens you have stay the same.
- **How to add Read to Claude, step by step.** That page has Claude (web, computer and phone) and Claude Code, each
  with its steps and what to copy at each one. The command for Claude Code now works in every folder, not only in the one it was
  run in. *For scripts:* `otr mcp` prints the same command.
- **Claude no longer says “The server returned HTTP 403”** when you give it the address of Read, before it has the token.
- **PDFs that came in as unreadable characters are read**, such as pages saved with Chrome when their site uses a variable font.
  Others come in with fewer words cut in two or joined by a stray space, above all papers and books with formulas. A PDF you
  already brought in keeps the text it has; **Pages** above it shows it as it is.
- **“You kept something on this topic”** is what an article close to your memory now says, instead of “You know this already”.
- **The logo takes you to Today**, from anywhere in the app. On a phone it is at the top of the menu.
- **The number beside a category of the memory** is how many things are in that category, no longer in the whole memory.
- **What we have not tried yet.** Signing in with a real Authentik, Keycloak or other provider (only with one written for our tests),
  and, on a real phone, signing in that way from the Android app and the new widget. If one of them does not work for you,
  [tell us](https://github.com/OpenTodoApp/OpenTodoRead/issues).
- **On iPhone, the app itself stays as it is for now.** What comes from your server is there too; signing in with your own provider
  and choosing a certificate come to the iPhone with a later version of the app.

## 0.8.0 - 2026-12-26

- **Before you update, make a backup of your server, with `docker exec <container> /opentodoread backup`: there is no
  going back without one.** 0.7.0 does not open data that 0.8.0 has opened. The backup is in `/data/backups` (without
  Docker, `opentodoread backup`). To return, [restore it](https://github.com/OpenTodoApp/OpenTodoRead/blob/main/docs/backups.md#restoring-and-a-drill)
  with 0.7.0. Backups made after the update do not open in 0.7.0.
- **Choose the language of a summary.** At the top of a summary: the language of the app, that of the article, English,
  Italian or Ukrainian. **Regenerate** writes it again, and Settings › AI has the language each summary starts from.
  Thanks to Oleksandr (@kryvets). *For scripts and agents:* `language` and `refresh` on
  `POST /api/v1/items/{id}/summary` and in the MCP tool `summarize_article`, `otr summary ID -in uk -again`.
- **Bring in what you highlighted on a Kindle or in Readwise.** In the memory, choose + and then the file: `My Clippings.txt` from
  the device, or the `.csv` Readwise exports. Each book becomes one thing in your memory, made of its highlights with your notes,
  to search, ask about and be given back. The same file again adds only what is new. *For scripts and agents:* `otr import`, the
  same route as for Pocket, and the MCP tool `import_highlights`.
- **Go back over what you highlighted.** A few highlights, one at a time and nothing around: say whether each should come back
  soon, in a while or not again. Hide words in one, or write a question, and Read asks you before showing it. From Today, from the
  memory, or for one category. No streaks, and nothing piles up. *For scripts and agents:* `again`, `question` and `hide` on
  `PATCH /api/v1/marks/{id}`, `category` on `/api/v1/memory/given-back`, `otr highlight` and the new options of `otr highlights`,
  the MCP tools `highlight` and `change_highlight`.
- **Save any page for later.** With + in Later, or by sharing it from your phone, a web page becomes an article to read like the
  others, whether or not you follow its site. A browser extension saves the page as you see it, also behind a sign-in, and highlights
  the words you selected; it talks only to your Read. It is a file of the release, to load by hand for now. *For scripts and
  agents:* `POST /api/v1/saved`, `otr later ADDRESS`, the MCP tool `save_for_later`.
- **Books and documents.** With + in Later, bring an EPUB, a PDF, a Markdown, text or HTML file, up to 50 MB: it becomes an
  article to read, search, highlight and keep, and its original stays beside it, also in your backups. The contents of a book
  open its chapters, and the number of a note goes to the note and back. A PDF becomes text that fits your screen; **Pages**,
  above it, shows its pages as they are, with their figures and formulas, and a PDF of scanned pages opens on them. Books locked
  by their shop cannot be read. Thanks to giba0 (@giba0) for the links, the pages and the PDFs with unusual fonts. *For scripts and agents:* `POST /api/v1/files`, `GET /api/v1/items/{id}/file`,
  `otr later FILE`, `otr read ID -o FILE`, the MCP tool
  `save_document`.
- **Understand what you read, in your language.** Select words and ask your AI to explain or translate them, or ask it a question;
  the answer can become your note. Or have the whole article translated in its place, with its images and links: once, and kept.
  Without an AI of yours none of this is there. *For scripts and agents:* `POST /api/v1/passage`,
  `POST /api/v1/items/{id}/translation`, `otr explain`, `otr translate`, the MCP tools `explain_passage` and `translate_article`.
- **Lists made your way.** The search now has filters: podcasts, newsletters or articles, how many minutes, unread, for later or in
  the memory, the last days. Save a search of filters as a view, such as the unread under 5 minutes, find it in Explore and pin it.
  You can write them too, everywhere a search is read: `is:unread minutes:<5 -kind:newsletter after:7d`. A mute now needs at least
  one word. *For scripts and agents:* the same in `q` and `query`, `otr list`, `otr memory` and `otr watch`.
- **Take your notes with you.** From something kept: copy its highlights as Markdown, or share a page with the title, your highlights
  and your notes, never the text, at an address you can change or end. Any highlight becomes a picture. The whole memory can be
  exported in Settings, and `otr export -into FOLDER` keeps a folder of Markdown files, such as one of Obsidian, up to date: only what
  changed, never over your edits. *For scripts and agents:* `since` on `/api/v1/memory/export`, with `cursor` and `gone` in the
  answer, `PUT` and `DELETE /api/v1/memory/{id}/page`, `otr share -kept`, the MCP tool `share_kept`.
- **Videos you can read.** The browser extension saves a YouTube video with what is said in it: read it, search it, highlight it, and
  press a paragraph to watch from there. While the video plays, the text follows it. The player is loaded only when you press it: until
  then YouTube is told nothing. The videos of the channels you follow, and one added by its address, play in the article too; their words
  come only from your browser, as YouTube gives them to nobody else. Thanks to @giba0 for the text that follows. *For scripts and agents:* `transcript` in `POST /api/v1/saved` and in
  `save_for_later`, `otr later ADDRESS -transcript FILE`, `video` in an article.
- **The page no longer zooms by accident on a phone.** Pressing a field on an iPhone does not enlarge the page any more. In the
  app, or with Read on the home screen, neither do two fingers: who wants it turns on **Zoom with two fingers** in Settings ›
  Appearance. An article's text size is where it was.
- **The Android app reaches a server that asks for a certificate** (mutual TLS). When yours does, the app says so and lets you
  choose it among those installed on the phone. It is offered to your server only, and forgotten when you change server. On iPhone
  it comes with a later version of the app.
- **A slow AI at home can take its time.** Read waited three minutes for the AI. For Ollama and compatible servers, Settings › AI
  now lets it wait 10, 30 or 60, for everything it asks. The answer also arrives when your browser or a proxy would have
  given up long before, and Today opens at once with five by your signals until the AI has chosen. *For scripts and agents:*
  `/api/v1/ai/wait`, `otr wait`, the MCP tools `get_ai_wait` and `set_ai_wait`; with `Prefer: respond-async`, what asks the AI answers
  `202` within a minute while it works, and the same request again waits for the same work.
- **Collections work from a phone.** The menu of an article shows every collection, with a tick on those it is in: a press puts it
  in or takes it out, and **Add** saves a new one, which only the keyboard's Enter did. Accented letters count as one of the 40 of a
  name, also on the API, in rules and over MCP. When something is not saved, the page says why. Thanks to @giba0.
- **Read without a server of your own.** InstaPods hosts it, from $3 a month: [how](https://github.com/OpenTodoApp/OpenTodoRead/blob/main/docs/install.md#instapods).
- **Folders in the sidebar, if you want them.** Who follows many sources can see again where something is new: turn on **Folders,
  sources and unread counts** in Settings › Appearance, and every folder is in the sidebar with how many articles are unread, and opens to its sources
  with an arrow. Off, as it is at first, the sidebar stays as it was. *For scripts and agents:* `sidebarFolders` in
  `/api/v1/appearance` and in the MCP tool `set_appearance`, `otr theme -folders on`.
- **Move in every podcast episode.** With some podcasts the sound played, but the bar and the skips did nothing, because their
  host does not let a player start from the middle. Your server now does that part itself. A jump far ahead can take a moment
  with those.
- **Feeds with untidy compression are read.** A source could fail with `gzip: invalid header`, now and then or always, because its
  site adds stray bytes after the feed. Read ignores them, as browsers do. When what comes is really broken, Read asks once more
  without compression, and the error of the source says what the site sent.
- **What we have not tried yet.** Explaining and translating with a real AI (only with a pretend one), the extension on
  YouTube's own page and in Firefox, moving in a podcast on Safari and on an iPhone, and a certificate on a real phone. If one of them
  does not work for you, [tell us](https://github.com/OpenTodoApp/OpenTodoRead/issues).
- **On iPhone, the app itself stays as it is for now.** What is above comes from your server and is there too; choosing a certificate
  comes to the iPhone with a later version of the app.

## 0.7.0 - 2026-12-24

- **Before you update, make a backup of your server, with `docker exec <container> /opentodoread backup`: there is no
  going back without one.** 0.6.0 does not open data that 0.7.0 has opened. The backup is in `/data/backups` (without
  Docker, `opentodoread backup`). To return, [restore it](https://github.com/OpenTodoApp/OpenTodoRead/blob/main/docs/backups.md#restoring-and-a-drill)
  with 0.6.0. Backups made after the update do not open in 0.6.0.
- **Today is a page to enjoy.** One article large, with its picture, the others small, something you once highlighted, and then
  "That's all for today." No counts and no progress bar. What you left halfway is one line at the top; why these five is at the
  end, for when you want to know. *For scripts and agents:* `/api/v1/halfway` and `/api/v1/memory/given-back`, `otr halfway` and
  `otr highlights`, the MCP tools `halfway` and `highlights_of_today`, and `picture` on every article.
- **Listen.** A place for what can be heard: the episode you left halfway first, the new ones, and today’s articles read aloud.
  `otr listen -unread` lists the new episodes, as does `show=episodes` on the API and over MCP.
- **The memory opens on what is in it.** One field to search it, a few of your highlights, others every day, and your categories
  as shelves; the whole list, the routes and the galaxy are one press away. Back, in the browser or on
  a phone, goes one step at a time: from an article to its list, and from the list to the first page.
- **A quieter sidebar, and Explore.** The sidebar has five places without numbers, and what you pin: a source, a folder, a
  collection or a watcher, with the pin above its list. Everything else is in Explore: an article from a source you seldom
  open, two from each folder, what is talked about, all your collections and watchers, and your sources. *For scripts and
  agents:* `/api/v1/explore` and `/api/v1/pins`, `otr explore` and `otr pins`, the MCP tools `explore`, `list_pins` and `set_pins`.
- **An article has the whole window.** The sidebar and the list step aside, and the few tools leave while you read on. Your
  notes lie beside the words you highlighted, and the end offers one more article. To have the list beside it as before, press `]`.
- **Galaxy: your articles as a map.** Every article is a star, near those that say much the same, whatever their source or
  language; the groups are themes, named by the words their articles share. Drag, zoom, search it by meaning, look only at what is
  to read or what you kept, follow an article to its closest ones, or mark a whole theme read at once, with undo. It says which
  themes are growing. No AI key is needed and nothing leaves your server. *For scripts and agents:* `/api/v1/galaxy`,
  `otr galaxy` and the MCP tool `article_themes`; `POST /api/v1/items/read` takes `ids`.
- **Articles from Hacker News are told apart.** Similar articles and search by meaning took the lines its feed writes under every
  article for their text, and found them all alike. Their vectors are made again after the update.
- **Choose your accent.** In Settings › Appearance, under the themes, pick the colour of buttons, links and the place you are in.
  It stays yours in every theme, by day and at night, and Read keeps it readable. *For scripts and agents:* `accent` in
  `/api/v1/appearance` and the MCP tool `set_appearance`, and `otr theme '#3263c3'`.
- **The sidebar has depth and colour.** On a computer the content is a sheet laid on a darker column, which takes a trace of your
  theme's accent. The place you are in stands out in the accent, and what has something unread is brighter than what has not.
- **Every icon says what it does** when the pointer rests on it or the keyboard reaches it, with its key if it has one.
- **The settings stay inside Read.** On a computer the sidebar stays beside them, as in OpenTodo. "Settings" at the top leads to their home, which says what each section is for, and going in and out slides.
  What a save says now shows for a few seconds at the foot of the window, and no longer follows you to another section.
- **Settings that say what they do.** *Listening* shows what each of its two services gives you and where you then find
  it, and asks for a key alone when you choose a provider it knows. *Tokens* starts from what you want to connect: an
  assistant, the command line, another RSS app or a script, and gives each value its copy button; removing one asks once
  more. In *AI*, the two analyses of new articles say in a line what you get, and their switches work at once; turning
  the AI off is beside its model. *About* is new, and *OpenTodo* shows its latest passages as a list.
- **Your account is yours to change.** Settings › Account has your picture, with your initials or a drawing in a colour you choose, or a
  photo you crop there, and lets you change your name and the email address you sign in with. A new address asks for your
  password and leaves your devices signed in. `opentodoread reset-password` now says the address to sign in with, too.
- **Say what you want to read, and see what it does.** Settings › Your five shows how your words are used, and "Try it
  on today's articles" shows the five the AI would choose by them, why, and which would leave, before you save. "Add
  what my thumbs say" now writes in the same field, so you can change the result or go back. Also `otr today -try`, the
  API and the MCP tool `try_pick_prompt`.
- **Later holds everything you put off.** An article you had opened and then put off was saved, but never shown in
  **Later**. Those you already put off this way come back there when you update. Opening an article from Later no
  longer takes it out: it stays until you reach its end, mark it read or skip it. After you put one off, **Show** takes
  you there. *For scripts and agents:* `GET /api/v1/sources` says `later`, how
  many are put off.
- **Build rules with blocks.** Settings › Rules now starts with your rules, each read as a sentence, and **New rule** opens a
  builder: an article arrives, meets the conditions you put one under the other, then things happen to it. Besides words, a rule
  looks at the source (more than one), the folder, the kind (article, podcast, newsletter) and the length, and each can be turned
  around ("is not"). It can do more than one thing, and put articles off until tomorrow, the weekend or some day. Beside it you see the
  articles it would have taken, with the words that chose them. A switch pauses a rule without losing it, and four ready-made ones are
  there to start from. The rules you have stay as they are. *For scripts and agents:* `when`, `then` and `paused` in rules on the
  API and MCP, `otr rules -if title=sqlite -if longer=10 -do keep -do later=weekend`, `-pause ID` and `-resume ID`. The way
  with `words`, `field` and `action` still works.
- **Drag an article to file it.** On a computer, take an article from a list with the mouse: over the sidebar appear when
  to read it, your collections and the categories of your memory. Drop it on one. A ticked collection takes it out, and
  from the list of a collection it moves to the other. In the memory, drag what you kept onto a category. **Now**, among
  the times of Later, brings back at once what you put off.
- **A test notification says what really became of it.** Settings › Notifications said "Sent" as soon as the browser
  maker's service took it. Now it waits until your browser has shown it; if it does not come, Read renews this browser's
  address and tries again, then says whether it was refused, lost on the way or hidden by your computer.
- **A watcher's notification is no longer hidden by an old one.** When the last one had been in the list for an hour or
  more, the next replaced it without showing. Now it shows as a new one, in Chrome, Edge and browsers like them.
- **The iPhone app no longer shows the links to support the project**, because of Apple's rules on payments. They stay in
  the browser and in the Android app.

## 0.6.0 - 2026-12-24

- **Before you update, make a backup of your server, with `docker exec <container> /opentodoread backup`: there is no
  going back without one.** 0.5.0 does not open data that 0.6.0 has opened. The backup is in `/data/backups` (without
  Docker, `opentodoread backup`). To return, [restore it](https://github.com/OpenTodoApp/OpenTodoRead/blob/main/docs/backups.md#restoring-and-a-drill)
  with 0.5.0. Backups made after the update do not open in 0.5.0.
- **Read on a phone looks like an app of the family.** Lists sit in rounded groups on a grey ground, as in OpenTodo's
  phone app; a card shows the source, the title and two lines of the article, and holding it opens its actions. Every
  screen has a large title, and an article keeps three buttons at the top, with the rest under More. The
  computer's layout is unchanged.
  Pull a list down to look for what is new; the phone answers with a short vibration when you keep an article,
  hold a card or change tab. The settings, the dialogs (now sheets from the bottom), the search and the empty lists
  have the same look.
- **The iPhone app opens without a network** on the page it last showed, with a note and "Try again" at the bottom.
  The copy stays on the phone, and goes when you sign out or change server.
- **Know when Read was updated.** A page left open says when your server has a newer version, with a button to reload. It waits
  while you have changes not saved yet and, on a phone, while you read an article. Closed, it stays away until the next version.
- **Read a podcast.** When a podcast publishes the transcript of an episode, Read shows it under the notes, with who speaks
  and when. What is said is then found by the search, highlighted, kept and summarised like any article. Press a
  paragraph to hear it from there; while the episode plays, the text follows. "Show only the notes" goes back.
  Podcasts without a transcript show their notes, as before. Search now reaches the end of very long articles too. *For scripts and agents:*
  `transcript` and `page: "said"` in the API, `otr read`, and `from` in the MCP tools `read_article` and `read_kept`,
  which give a long text in parts.
- **Write what is said in a podcast that does not publish it.** Choose a speech-to-text model in Settings › Listening: a provider with
  your key, or a server at home such as whisper.cpp, speaches or LocalAI. "Write what is said", under an episode's notes, says how
  long the episode is and where its sound goes, and starts only when you confirm. It is written once and kept, and can be stopped
  and gone on with. Then it is read, searched and heard like a published transcript. Without a model nothing changes. *For
  scripts and agents:* `/api/v1/items/{id}/transcript`, `otr transcript` and the MCP tools `transcript_state` and
  `write_transcript`.
- **Go from listening to reading and back.** An episode whose transcript has times has one place: it opens at what was said when you
  stopped, and plays on from where you read to, on every device. The headphones above it start from the paragraph you are
  at. Looking for something elsewhere in the text does not lose your place. *For scripts and agents:* `place` and `position` of such
  an episode move together.
- **Hear an article in a better voice.** Set up a text-to-speech service in Settings › Listening: a provider with your key, or a
  server at home such as Kokoro-FastAPI, speaches or LocalAI. "Hear it in a better voice", under an article, says how much
  text goes where, and starts only when you confirm. The sound is made once: the headphones play it from then on, on every device,
  without a network where it has been played, and with the screen locked. Backups leave the sounds out. Without a service nothing
  changes. *For scripts and agents:* `/api/v1/items/{id}/sound`, `otr sound` and the MCP tools `sound_state` and `make_sound`.
- **Listen to an article.** The headphones above it start your device's own voice, from the paragraph you are at, in the same
  player as podcasts: pause, back, ahead and speed. The paragraph being said stands out and stays in view; press another
  to hear from there. Your place is the same whether you read or listen, on every device. Read finds the article's
  language and picks a voice for it; choose another in the player, under the title. It needs no key and no network: Read
  uses only voices that work on the device, never one that sends the text to its maker. A phone may stop the voice when
  its screen locks, and the Android app has no such voice yet: there, open Read in the browser. The demo has it too.
- **Bring in what you saved in Pocket or Omnivore.** Press **+** in the memory and choose the file they gave you before
  closing. Read says how many links it holds, then keeps them with their titles, days, tags and highlights. Omnivore's
  file has the articles too; for Pocket's, Read opens each page, a few at a time, and says how many are left. The same
  file twice adds nothing twice. Highlighting words that run over a link now works in the web pages you keep from now on.
  *For scripts and agents:* `otr import`, `/api/v1/memory/import` and the MCP tool `import_links`, which takes links from
  any app.
- **An article opens where you left it.** Read remembers the paragraph, on every device and also without a network. One
  read to its end starts from the top. *For scripts and agents:* `place` in the API, `otr read ID -continue` and the MCP
  tool `set_reading_place`.
- **Read finds the feed far more often.** Write the plain address of a site, a YouTube channel, a podcast on Apple Podcasts,
  a GitHub project: when the page does not name its feed, Read looks where sites usually keep it, on the page that lists
  them, and in the site's blog. On 443 real sites it finds the feed of more than three in four, up from one in two,
  and follows the page of another 9%. It asks a site for a few addresses, not all of it. Some sites refuse any server; Instagram, X and TikTok have
  no feed.
- **Follow feeds that need a name and a password**, such as a company's blog, a paid podcast or a server of your own. Read
  asks for them when the site does, tries them, and sends them to that site only, never to another one it leads to. They
  are kept with the other secrets, outside the database, and are never shown again. When the site stops accepting them, the
  source says so and you write the new ones there. An OPML export leaves them out and says how many sources have them; a
  backup holds them. Sites with a sign-in page of their own are not part of this. *For scripts and agents:* `login` in
  `POST /api/v1/sources` and `/sources/preview`, `PUT` and `DELETE /api/v1/sources/{id}/login`, `-login` in `otr add`,
  `otr preview` and `otr sources`, and the MCP tool `set_source_login`.
- **Notifications from your watchers.** Tick "Notify my devices" on a watcher and your phone or computer tells you when it
  finds something, also with Read closed; touching the notification opens what was found. It is off until you turn it on,
  for that watcher and on each device, and nothing else in Read notifies you. Several finds make one notification.
  Settings › Notifications has the devices, the watchers and a test. It works in the browser or with Read installed from
  it (on an iPhone, from the Home Screen), over https, not in the apps from the stores. Notifications pass, encrypted,
  through the browser maker's service, which sees when a device gets one, not what it says. *For scripts and agents:*
  `notify` on a watcher in the API, `otr watch ID -notify on`, the MCP tool `change_watcher`.
- **A watcher begins from now.** An address added to an old watcher no longer receives what it found before. *For scripts:*
  changing a watcher over the API keeps what you do not name; send `"hook": ""` to remove its address.
- **Mute a subject for a while.** An election, a tournament, a launch: search for it, choose the crossed speaker, and for a
  day, a week, a month or always its articles leave your lists and your five. It ends by itself. Nothing is deleted or
  marked read, a search still finds them, and what you opened, kept or put off is never hidden. Settings › Rules says
  what is muted, until when and how many articles it hides, and ends it. *For scripts and agents:* `otr mute`,
  `/api/v1/mutes` and the MCP tools `list_muted`, `preview_mute`, `mute_subject` and `end_mute`.
- **Larger text, and a wider or narrower column.** The two letters above an article change them, and you see it at once:
  up to one and a half times the size. Each device remembers its own. Nothing changes until you choose.
- **Oldest first.** The two arrows at the top of a list turn it around, to read a blog or a series in the order it was
  written. A source and a folder remember it, on every device. "Mark all read" now also reaches the articles further down
  than the list has loaded. *For scripts and agents:* `otr list -order oldest` (and `-folder`), `order` in
  `GET /api/v1/items`, `PUT /api/v1/items/order` and the MCP tool `set_list_order`; without them lists stay newest first.
- **The image has a `stable` tag** from this release on, as OpenTodo's has. Here it is the same as `latest`: the newest
  release. Nothing to change.
- **Your keys stay with the service they are for.** When an AI provider, a speech service, a trace collector or a
  linked OpenTodo answered with a redirect to another address, Read sent the key or the text on to that address too. Now
  it follows a redirect only on the same site. If one of them stops answering after the update, write its final address in
  Settings.
- Search engines leave the public demo out.
- **On the iPhone, only the web and mail open outside Read.** A link in a new window cannot start another app by its own address.
- **Small buttons are easier to tap on a phone.** The menu, "Choose again", the settings of the five and the other
  icon buttons answer on 44 px under a finger, without changing how they look.
- **Get back in after forgetting your password.** `docker exec <container> /opentodoread reset-password`, on your server,
  prints a new one and signs every device out. `OTR_NEW_PASSWORD` chooses it instead, where a platform hides what the
  command prints. Nothing else changes ([how](docs/install.md#if-you-forgot-the-password)).
- **Signing out of the iPhone app always removes its offline copy**, also when the app was making one at that moment.
- **A large memory needs less of the server's RAM.** While Read looked for new articles that follow up what you kept, it
  held every match of every kept article until it was done. Now it holds only the three it uses.

## 0.5.0 - 2026-12-23

- **Before you update, make a backup: there is no going back without one.** 0.4.0 does not open data that 0.5.0 has opened.
  While the old version runs, `docker exec <container> /opentodoread backup` writes one in `/data/backups` (without
  Docker, `opentodoread backup`). To return, [restore it](https://github.com/OpenTodoApp/OpenTodoRead/blob/main/docs/backups.md#restoring-and-a-drill)
  with 0.4.0. Backups made after the update do not open in 0.4.0.
- **Follow a site that has no feed.** Read finds the list of articles on the page and shows them before you follow
  anything. If it picked the wrong part of the page, choose another, then or later. New links become articles, read whole
  from their own page. When the page changes shape Read finds the list again by the articles it knows; if it cannot, the
  source says so among those not working. A page is read every three hours unless you choose otherwise. Nothing goes
  through another service, no script is run. Read also finds more feeds now: those a site only links in its text, such as
  an "RSS" at its foot. *For scripts and agents:* `otr preview` and `otr add -list`, `list` in `POST /api/v1/sources` and
  `/sources/preview`, and a new MCP tool, `follow_source`. An OPML export keeps these pages for another Read.
- **Read in the RSS app you already have.** Apps that connect to FreshRSS through the Google Reader API can connect to
  your Read: they show your sources, folders and collections, and what you read, star, label or follow there changes in
  Read too. A star is **Keep**. Make a password for each app in Settings › Tokens; it opens nothing else, and removing it
  signs that app out. Tried with RSS Guard, NewsFlash and FeedFlow on Linux; phone apps have not been tried yet.
- **Keep any web page.** Press **+** in the memory and paste an address, or share a link to Read from your phone and
  choose **Keep this page**: its whole text is kept as an article's is, to highlight, find, put in a route and export.
  Its site does not have to be followed. A page that cannot be read is kept as a title and a link, and says so, with a
  button to try again. A page kept already is opened, not kept twice. Pages kept this way are not sent to OpenTodo.
  *For scripts:* `POST /api/v1/memory` takes `url`, MCP has `keep_page`, and `otr keep` takes addresses. A kept thing's
  `published` is now absent when its page gives no date.
- **Say what you do not want, and exactly what you do.** In a search, a watcher and the memory, `-recipe` leaves out what
  has that word, `"vision pro"` in quotes finds exactly those words, and `title:`, `author:` or `source:` before a word
  look only there: `apple -recipe source:verge`. A rule has a new field, "But none of these", and a word in quotes is
  found only as you write it: `"AI"` no longer takes "said". The rules and watchers you have keep finding what they
  found. *For scripts and agents:* `except` in rules on the API and MCP, `otr rules … -not WORD`; a search is written the
  same way everywhere.
- **Share a collection as a feed.** Open a collection, choose **Share as a feed**, and it has an address for another feed
  reader, a website or a friend. It is off until you turn it on, for that collection alone; the address cannot be
  guessed, a new one ends the old, and turning it off ends it at once. Each article has an excerpt and its link, or its
  whole text if you choose so for a reader of your own. Newsletters, podcast audio, notes and highlights are never in it.
  *For scripts and agents:* `otr share`, `/api/v1/labels/{label}/feed` and the MCP tools `collection_feed` and
  `share_collection`.
- **Podcasts play, and go on from where you stopped.** The player in an episode was silent: the app's own safety rules
  blocked its sound. Now it plays, and Read remembers where you stopped in each episode, on every device. One heard to
  the end is marked read. The sound comes through your server, as images do, so the podcast's host does not learn who
  listens: an hour of listening is some 60 MB in and out of it. *For scripts and agents:* `otr listen`, `show=listening`,
  `position` and `duration` in the API, and the MCP tool `set_episode_position`.
- **A podcast goes on while you read.** An episode no longer stops when you open another article or the settings: a
  player at the bottom pauses it, skips 15 seconds back or 30 ahead and takes you back to it, at the speed you choose. A
  phone's browser shows the controls on its lock screen. Open Read on another device and the episode is there, where you
  left it. Opening an episode no longer marks it read: hearing it does. Lists say how much of an episode is left.
  Read's Android app has no controls on the lock screen yet.
- **Whole articles without a network.** Read now copies to each device, whole and with their images, your five, what you
  put off or keep, and the new articles of the sources you read whole **as soon as they arrive** (choose it on a source,
  in Sources). They open on a train or a plane; what you read there is marked read when the network is back, and an
  article that is not on the device says so. The settings, under Sources, say how much is on this device and have a
  switch. Images take at most 100 MB and, where the browser can tell, wait for Wi-Fi. Signing out deletes the copy.
  Needs https, as installing the app does. *For scripts:* `GET /api/v1/offline`.
- **Put off means whole too.** An article you put off for later is read whole from its page ahead, as what you keep is.
  A source read whole as soon as it arrives now goes 30 days back instead of 7.
- **The sidebar works without a network.** Sources, collections and watchers were missing from it when offline.
- **The demo explains its short articles.** It reads no page of other sites, and now says so where an article is cut.
  It also follows two sources whose feeds give every article whole, and no longer SQLite's, which stopped answering
  readers.
- **Themes, the same as OpenTodo's.** Settings › Appearance has the mode (your device's, light or dark) and a theme for
  each: OpenTodo's own look, Nord, Solarized, Gruvbox and the others of its catalogue. Add a theme from OpenTodo's
  library, from a link or from a file exported there; any theme is exported as a file that OpenTodo reads. The choice
  follows you to every device and shows from the first moment, also without a network. *For scripts and agents:*
  `otr theme`, `/api/v1/appearance` and the MCP tools `appearance`, `set_appearance`, `add_theme` and `remove_theme`.
- **Certain feeds through a proxy.** Some sites refuse the addresses of rented servers, or of a whole country. Name an
  HTTP or SOCKS5 proxy in `OTR_PROXY`, and each source can be read through it: choose it on the source, or on many at
  once, under **Connection**. The other sources stay as they are. A new source that does not answer directly is tried
  through the proxy by itself. Its articles' pages come the same way, and so does an image that does not load directly.
  Your AI, your mailbox, OpenTodo and watchers' addresses never use it. Also `proxy` in the API and MCP, and
  `otr sources ID… -proxy on`.
- **Summaries your way.** Settings › AI shows what the AI is told when you ask for a summary, and you can change it: the
  length, the tone, the language, what to look for. An article you already summarised follows your change the next time you
  ask, so nothing is spent before. Also `otr summary -prompt`, and `get_summary_prompt` and `set_summary_prompt` over MCP.
- **Read on the Android home screen, and on the way to Google Play.** The Android app has a widget, "Your five", with
  today's five and how many are left; a title opens its article. The first screen offers the public demo. Releases
  now carry the signed Android app (APK and the bundle for Google Play).
- **Read on the iPhone, on the way to the App Store.** An iPhone app that opens your own server, with the demo on its
  first screen, "Share to Read" from Safari or any app, and a widget "Your five" in three sizes. From this release
  on, each version goes to TestFlight and to Apple's review; it is in the App Store once Apple approves it.
- **OpenAI's newer models answer.** With OpenAI and a model such as `gpt-6-luna`, "Try it", summaries and everything else
  the AI does failed with "openai answered 400". Now they work.
- **The phone apps feel less like a web page.** Exporting your sources or your memory, or saving a backup, now opens the
  phone's save sheet in the iPhone and Android apps, where it did nothing. A long press no longer opens Safari's preview,
  a tap no longer flashes grey, and the page no longer bounces past its end.
- **The status bar follows your theme in the phone apps.** Its strip takes the colour of the page, and the time and the
  battery turn dark or light to stay readable, also with a theme such as Gruvbox or with Read set to Light on a dark
  phone.

## 0.4.0 - 2026-12-22

- **One place for what stays.** Saved and Memory were two places for the same wish, so there is one: the memory. The star
  is gone, **Keep** is the way, and the key `s` keeps. **When you update, everything you saved moves into your memory**,
  whole, with the day you saved it; what you had also kept stays as it was, with its highlights and notes. The moved
  articles wait under "To place" until you choose **Order**, so an AI you set up spends nothing by itself, and they are not
  sent to OpenTodo. Rules that saved now keep. The memory lists by the day you kept something.
  *For scripts and agents:* `saved` is gone from `/api/v1/items`, which answers 400 and says to use `/api/v1/memory`;
  articles say `kept` instead. The MCP tool `save_articles` is now `keep_articles`, `otr save` is `otr keep`, `otr list
  -saved` is `otr memory`, and a rule's action `save` is `keep` (`save` is still understood). As after any update that
  changes the database, going back needs the backup from before it.
- **Today, in the sidebar too.** Unread is called Today, as on a phone, and counts your five still to decide; Everything
  counts all that is unread. The places are in three groups: to read, what stays, and where it comes from.
- **It starts from one site.** Until you follow something, Read asks one thing: which site do you like to read? Write
  its address and you see what it would bring before following it. Under it, the OPML file of another reader and the
  newsletters of your mailbox.
- **The first day makes sense.** Read was walked from an empty server, with one source and then a few. An empty list says
  what to do at its top, with a button for a source and one for an OPML file. When you follow a new source, the articles
  of your five you have not read yet are chosen again, so the new source has its chance the same day. Older articles say
  "From before" instead of "New", and dates of another year show it. After the five, a phone keeps the way to the menu.
  A source's preview says how much it really writes, a wrong address says what to write instead, and a source is "never
  read" only after you have followed it for a week. In `GET /api/v1/today`, `reason` can now be `older`.
- **A question mark that explains.** Beside the title of the memory, the routes, the sources, the statistics, the lists,
  the watchers and the settings, a question mark opens a page of the new guide over the screen: what the thing is for,
  with an example, and how to use it. The guide has fourteen short pages, in English and Italian, comes with the app and
  works without a network once opened; it is also in `docs/guide` and on read.open-todo.app.
- **Routes explain themselves.** With no route yet, the page says what one is and draws an example.
- **One card for every article.** The five, every list and similar articles show the same compact card: the source, the
  minutes, why it is here in a word or two ("Most read", "3 sources", "From memory"), and the title. Rest on the reason
  for the whole of it. Later, collections, skip and the thumbs show under the pointer or on the selected card; on a phone
  the three dots open them by name, and swiping works as before.
- **The day beside your five.** Where the empty column was, you now see how many articles the five come from, what counted in
  the choice, the next three in line and how many are still to read in each folder, one touch away. On a phone it
  follows the five. An article you have read keeps the reason it was chosen. `upcoming` and `reason` are new in
  `GET /api/v1/today` and in the MCP tool `get_today`; `otr today` lists the next three.
- **Copy a summary with its links.** Under a summary, two toggles add the link to the original article and the link that
  opens it in OpenTodo Read, one, both or neither, to Copy and Copy Markdown. Your choice stays on the device.
- **Starting a route is plain.** Your kept articles are offered on the route's own line, one touch each, in place of the
  card at the bottom and its slider, which made no sense with few articles. With many there is a search and "Show
  others". A route no longer asks what you think, on its line or at the end of a walk; thoughts already there stay. The
  title is no longer cut at the bottom or shown with a scrollbar. Highlights are small: one line under the
  title of an article, whole when you open it or walk the route.
- **Whole articles.** When a feed gives only the first lines of an article, Read now reads the rest from the article's
  page and shows it in the same place, with its images, lists and code, without the page's menus and ads. Your five and
  what you keep are read ahead, so your five are whole offline and what you keep is whole in the memory; copies kept before are completed while
  their article is still in Read. Search, similar articles, questions and summaries use the whole text. One touch goes
  back to the feed's text. For each source you choose: when you open or keep an article, as soon as it arrives, or
  never. Pages behind a sign-in or a paywall stay as their feed gives them. Also `otr read -page` and `-feed`,
  `otr sources -pages`, the MCP tool `full_text`, and the API.
- **Quieter scrollbars.** The sidebar, the list and every other part that scrolls have a thin scrollbar in the colours of
  the theme, instead of the browser's thick one.
- **Numbers that agree.** The count beside "Unread" no longer says "2 of 1" once you have read some of the five. A source
  that writes little is no longer said to write nothing above the chart of its articles, "most of them (80%)" shows only
  when it says something, sentences about one source or one article read right, and quiet weeks can be seen in the dark
  theme.
- **"Mark all read" asks first.** It says how many articles it is about to mark, and that it is not only the ones you
  see, before it does anything.
- **"Five more" always answers.** Articles you put off no longer count as unread, so the button is there only when there
  is something more to read; articles that arrived while the page was open come too; and when nothing is left, it
  says so.

## 0.3.0 - 2026-12-22

- **Routes.** String together what you keep: a route is a question ("Do simple things last longer?") or just a subject
  ("French cooking"), with the articles that lead from one to the next and your thoughts between them. Each route is a
  line, and an article that contradicts it turns the line. One field finds a route or opens it; at its end Read offers
  one kept article at a time, and a slider says how far from there to look, without an AI. Drag the stops to move them,
  say why each is there, and walk the route one stop at a time. When you keep an article, one touch continues a route
  with it. Also over the API, MCP and `otr routes`, and in the memory's export.
- **About has everything about the project.** Settings → About now links the documentation, the website, the source
  code, the reported problems, Discord and X, and has the Buy me a coffee and GitHub Sponsors buttons. "Something isn't
  working" writes your report with the version already in it, and opens it as a GitHub issue or an email: Read itself
  sends nothing.
- **The embedding model is easier to find.** Settings → AI now says which model searches by meaning and leads to the
  choice (built in, external such as Ollama, or words only). It is still in Settings → Search, now called "Search and
  embeddings".
- **Summaries are formatted.** The summary of an article opens with its heart, then its points with the words that
  matter in bold, and has two buttons: Copy, for the text, and Copy Markdown. The API, MCP and `otr summary` give the
  Markdown. Summaries made before stay as they were.
- **Similar articles stand apart.** They sit in their own band after the end of the article, no longer in its type and
  on its page.
- **Copying works over plain http.** Copying a quote on a home server without https said it had copied, and had not.
- **Summaries of articles whose feed gives no text.** When a feed gives only a title and “Read more…”, or a few
  lines, the AI summary now reads the article from its page, without the page's menus and ads around it.
- **The AI fills your collections.** Turn on "Put new articles in your collections" in Settings → AI, and each new
  article goes into the collection it belongs in, if one fits. Rarely (two a day at most) the AI makes a new one: it has
  a dashed outline, goes away once empty, and is yours when you keep it or use it. One button on an article takes
  off every collection the AI put it in. Also `otr collect` and `otr labels`, the MCP tools `collect_articles` and
  `keep_label`, and the API.
- **Thumbs on every article.** "More like this" and "Less like this" are now on every article, in every list and on its
  page, not only on your five. They teach Read what to choose; pressing one again takes it back. A thumb down does not
  hide an article: Skip does.
- **Skip takes the article away.** One of your five that you skip or put off now leaves the page instead of staying as
  a ticked line, and does not come back when you open Read again; Undo brings it back. In the list to read, skipping an
  article you had already opened works too. The end of the day counts as read only what you read.
- **Articles fetched to read offline no longer count as opened.** On a phone or an installed app, each of your five
  counted as opened before you did, in the statistics and in what Read learns from.
- **Faster with a year of articles.** With 200 sources and a year of reading, lists open in under 10 ms, a search
  in about 20 ms, your five in about 30 ms and the sources page in under 100 ms (were 0.2 to 0.5 s). Stories now
  span at most three days; longer ones made by earlier versions are broken up when you upgrade.
- **Arrange the columns.** On a computer, drag the edge between two columns to make the sidebar, the list or the
  article wider; fold the sidebar to icons with the button on its edge or `[`; and hide the list or the article's column
  with the button at their top or `]`, so an open article has the whole window and Back returns to the list. Each device
  remembers its own. Columns also no longer overflow in a window of about 1024 px. (#60)

## 0.2.0 - 2026-12-21

- **Images are kept.** The images of articles you open are kept in `/data/cache/images` (at most 256 MB), so
  opening an article again is faster and its site is not asked again.
- **Signed watcher calls.** What a watcher sends to its address is signed with Standard Webhooks headers, so the
  receiver can check it came from your server; the key is in the watcher's dialog, with a button for a new one.
- **Atom feeds read as written.** Plain-text entries keep their `<` and `&` as characters, relative links and images
  follow `xml:base`, entries whose content lives elsewhere link to it, and dates in EST, PST, CET and the like are no
  longer read as UTC.
- **Works at whatever address you open.** Without `OTR_PUBLIC_URL`, Read refused every address but `localhost`, so on a
  home server you could not even make your account. It now works at the server's IP address, its name or its domain with
  nothing to set. With `OTR_PUBLIC_URL` set, as a server on the internet should, it is as strict as before.
- **At most 2,000 sources.** Following one more, or importing a list past that, says so instead of making the server
  fetch thousands of feeds. An imported list also skips feeds at private addresses the server would not fetch.
- **A slow feed no longer holds the others.** Sources are fetched as soon as a worker is free, instead of in rounds
  that waited for their slowest feed: 200 feeds with a few slow ones take a third of the time, and there is no longer
  a ceiling of 32 sources a minute.
- **Searching is fast again on a large server.** A search for a common word took most of a second with a few months
  of articles; it now takes some tens of milliseconds, and lists get faster the more articles they match.
- **Measured at scale.** Every change to the server is now measured on a realistic database (200 sources for a year
  weekly, in 1 GB of memory and 1 CPU), and so is the upgrade from the last release: the numbers and what does not hold
  yet are in `docs/review/2026-12-21-architecture-review.md`.
- **One server, one person. This removes accounts.** Read is now for one person: invitations, members, roles and
  Settings → People are gone. Signing in, the password and your tokens stay as they are, and if you are the only one on
  your server nothing changes. **If others use your server, read this before updating:** the owner's data stays, and
  every other account is removed with its sources, reading and memory. Before that, the whole database is copied to
  `/data/read-before-single-user.db`, so what they had can be given to them: Read never opens that file; delete it once
  everyone has what is theirs. Each person can run a Read of their own. In the API, `/api/v1/invites`, `/join` and
  `/people` are gone, and `me` no longer has `id` and `role`.
- **A demo apart for each visitor.** Everyone who tries the demo gets a whole Read of their own for a day.
- **Statistics.** A page of everything Read can count for you: every article of the period as a dot, with the few you
  opened and kept; when you read; your sources, your five and your memory; searches, agents, newsletters, OpenTodo; the
  AI's tokens, and their cost at prices you write; and what stands out, with something to do about it. The same from
  `otr stats`, `GET /api/v1/stats` and the MCP tool `reading_stats`. Only numbers are kept, on your server, never what
  you searched or asked. See `docs/statistics.md`.
- **Watch your server.** `/metrics` for Prometheus (requests, sources, background jobs, the database, the search
  indexes, AI tokens), opened by your token or by one of its own (`OTR_METRICS_TOKEN`); `/readyz` for uptime monitors;
  `otr health`, `GET /api/v1/health` and the MCP tool `server_health` for how it is now; traces to your OpenTelemetry
  collector (`OTR_OTLP_URL`); a line per request with `OTR_LOG_LEVEL=debug`, and `OTR_LOG_FORMAT=json`. Alerts and a
  Grafana dashboard are in `deploy/observability`. See `docs/observability.md`.
- **Backups.** The server copies its database and secrets to `/data/backups` once a day and keeps the newest 7
  (`OTR_BACKUPS`, `0` for none). List them and make one now from the API, MCP (`list_backups`, `make_backup`)
  and the CLI (`otr backups`, `otr backup`), download one from a signed-in browser, and restore one with the server stopped
  (`opentodoread restore ARCHIVE`), which checks every file first and keeps what it replaces. See `docs/backups.md`.
- **Take your memory with you.** Export everything you kept, with its text, notes and highlights: one JSON file, or a
  zip of Markdown files in folders by category, ready for Obsidian or any notes app. On the API
  (`/api/v1/memory/export?format=json|markdown`), MCP (`export_memory`) and the CLI (`otr export [-markdown]`).
- **Search by meaning fits a small server.** The vector index keeps in memory only what finds candidates, and reads
  their exact vectors from the database: 200,000 articles take about 130 MB instead of 435, with the same results.
- **Search by meaning stays fast with many articles.** With a few hundred thousand vectors, Read builds a search graph
  (HNSW) in the background and answers a question in a few milliseconds instead of a tenth of a second or more, with
  vectors kept at 4 bits so the index takes no more memory than before; until it is
  built, and on small servers, it compares every vector on every core. The graph is saved in the data folder
  (`index/`), so a restart does not build it again. Vectors are searched through one interface, so another index can
  take its place.
- **Sturdier limits and a clean stop.** The limit on signing in counts an IPv6 network (`/64`) as one, and can no
  longer be reset by trying from thousands of addresses. On stopping, the server lets its background work (fetching,
  vectors, OpenTodo, mail) finish before it closes the database.
- **Faster under load.** Lists, searches and the memory read from their own pool of database connections, so they no
  longer wait behind a fetch or the vectors; the database also writes with less waiting
  (`synchronous=NORMAL` in WAL mode, as OpenTodo does).
- **An Android app.** A small app (in `mobile/android`) that opens your own Read server: it asks for the address once,
  puts Read in the phone's share menu, and Back closes an article before leaving. CI builds the APK; signed releases
  come later.
- **Search that understands, in any language, with nothing to install.** A multilingual model is now built into Read:
  "electric cars" finds what you kept about "veicoli a batteria", a question finds the tenth paragraph of a long
  newsletter, and a search with no answer stays empty. What you keep is searched forever, articles for a year (they
  were 30 days), and the memory's search box finds by meaning too. Measured on a set of questions in the repository:
  the right article is in the first five 96% of the time, against 59% before (Italian↔English: 95% against 23%).
  Settings → Search chooses, for each server, the built-in model, an external one such as Ollama, or words alone; the
  vectors are made again in the background. The binary is about 26 MB larger. Also on the API (`/api/v1/search`), MCP
  (`search_model`, `set_search_model`; `search_memory` finds by meaning) and the CLI (`otr search`, `otr memory`). An
  embedding model set up with the AI before keeps working, now under Search.
- **Fetching that lasts.** A feed that moved for good is followed to its new address; a feed that says it is gone, or
  a server that asks to wait, is left alone as long as it asks; sources no longer all ask at the same second; and a
  JSON Feed with numeric ids no longer loses articles (ids 10 and 100 were taken for 1).
- **Skills for agents, and a Claude Code plugin.** Two guides teach an AI agent to use Read well and safely, as
  OpenTodo's do: one for the MCP server, one for `otr` (`otr skill` prints it, `otr skill -mcp` the other). Each
  release attaches them as zips. In Claude Code, `/plugin marketplace add OpenTodoApp/OpenTodoRead` then
  `/plugin install opentodo-read@opentodo-read` connects Claude to your server with your token and adds
  `/opentodo-read:today` (your five), `/opentodo-read:know` (what you know about a subject) and
  `/opentodo-read:sources` (care of your sources).
- **Nothing you chose is lost.** An article you saved, put in a collection, put off until later, have among today's
  five or sent to OpenTodo stays, however many new ones its source brings, and also after you unfollow the source.
  Before, unfollowing removed even saved articles within minutes, and a busy source could push out an article you had
  put off until the weekend.
- **Newsletters from your mailbox.** On the Sources page, Add a source › Newsletter: connect your mailbox over IMAP
  (with an app password, kept in `/data/secrets`), and Read lists the senders that send newsletters for you to choose
  which to read; new ones are proposed on the Sources page. Read only reads, and never moves or deletes mail. Also on
  the API (`/api/v1/mail`), MCP (`mail_newsletters`, `follow_newsletters`, `check_mail`) and the CLI (`otr mail`).
- **Keys out of the database.** The AI's keys, OpenTodo tokens and the image key are kept in files of their own in
  `/data/secrets`, readable only by the server, as OpenTodo does: a copy of the database holds no key. On the first
  start of this version they are moved there by themselves; nothing to do.
- **Everything for agents and scripts too.** MCP now lists, previews, changes and removes rules, answers suggested
  rules, asks the articles a question (`ask_articles`) and summarises one (`summarize_article`). The CLI has
  `otr rules`, `otr later` (tonight, tomorrow, weekend, someday or a time), `otr label`, `otr summary` and `otr fetch`.
- **The API, described.** Every route of the REST API is described as OpenAPI 3.1, like OpenTodo's: served by every
  server at `/api/v1/openapi.json` (no sign-in, readable from any site), in the repository as `docs/openapi.json`, and
  attached to each release. It is recorded from the server's own tests, so it says what the server really does; a
  route without a test or a summary fails the build. See [docs/api.md](docs/api.md).
- **What do I know about…?** Ask your memory about a subject: the articles you kept about it (found by words and by
  meaning), your highlights and notes in them, the categories they are in, when you first and last kept something
  about it, and what is new about it that you have not kept. With an AI set up, a short answer written only from what
  you kept, citing it. An article also names what you already kept close to it. In the API (`POST /api/v1/memory/ask`,
  `GET /api/v1/items/{id}/known`), MCP (`what_do_i_know`, `known_of_article`) and the CLI (`otr know`). In the app,
  type a subject in Memory and choose «What do I know about…»; an article you open shows «You know this already» with
  your closest highlight.
- **Read and OpenTodo, both ways.** Link your own OpenTodo in Settings › OpenTodo (its address and an API token made
  there, tried before saving), then complete two sentences: what sends an article (Later, your five, what you keep, or
  only the «In OpenTodo» button on an article), in which shape (a task per article, or a digest a day or a week with a
  checklist of links), the project, where the link points (the article in Read or the original), and what comes back
  (ticked in OpenTodo is read here; read here completes the task). A task takes its due date from Later's «when». The
  page shows the tasks as OpenTodo will, and the latest passages both ways. Also in the API (`/api/v1/opentodo`), MCP
  (`opentodo_link`, `set_opentodo_choices`, `send_to_opentodo`, `sync_opentodo`) and the CLI (`otr opentodo`).
- **Security, written down.** [SECURITY.md](SECURITY.md) says how to report a problem, what to expect and what Read
  protects; the [threat model](docs/security/threat-model.md) says from whom, how, which test proves it and what is not
  defended yet. CodeQL, gosec and govulncheck run on every change and weekly; Dependabot proposes updates after a 7-day cooldown.
- **Install it where you already are.** A template for Umbrel, CasaOS, Unraid, TrueNAS, Synology, Runtipi, Cosmos, Home
  Assistant, Coolify, Dokploy, CapRover, Easypanel, Portainer, Podman, Render, Railway and Fly.io, and a Helm chart for
  Kubernetes. Without Docker: `.deb` and `.rpm` packages with a sandboxed service, Homebrew, Scoop, and the steps for
  Uberspace. One guide has a section for each: `docs/install.md`.

## 0.1.0 - 2026-12-21

The first release: a reader that ends. Published as the image `ghcr.io/opentodoapp/opentodoread`, with the
server and the `otr` command for Linux, macOS and Windows.

- **Sources have a page of their own**, under Memory in the sidebar (`/sources`); Settings › Sources keeps how often
  they are fetched and OPML.
- **Sources, with care.** Settings › Sources shows the whole in a sentence (how much came in last week, how much you
  opened, from how few sources), the sources that need care (not working, gone quiet, never read, loved), search and
  folders, and for each source eight weeks of articles and how much of it you open. Select many to move them, change
  their room in your five or how often they are checked, or unfollow them; a card explains one in words. "Add a source"
  shows what it would bring first: how much it writes, its latest articles, the folder it fits and the sites it cites.
  API `/api/v1/sources` (stats and summary), `/api/v1/sources/bulk`, `/api/v1/sources/preview`; MCP `source_care`,
  `change_sources`, `preview_source`; CLI `otr sources -care`, `otr sources ID… -folder/-every/-weight/-unfollow`,
  `otr preview`.
- **Your five explain themselves.** The five of today open as a morning page: what came out overnight, the five
  numbered, "Why?" on each with its signals as bars and what a thumb would change, the next one waiting, and at the end
  of the five what you read, kept and taught. Settings › Your five shows how they are chosen: turn each signal from off
  to much more, see what your thumbs taught per source. API `/api/v1/today/how`, `/api/v1/today/signals`; MCP
  `how_five_are_chosen`, `weigh_signals`; CLI `otr today -how`, `otr today -weigh covered=1.5,recent=0`.
- **"Done, or keep going?" waits for you.** It shows once the five in view are read, put off or skipped, not before.
- **The memory orders itself.** What you keep goes beside the closest thing you already placed, or where the AI says
  when you set one up (never moving what you placed yourself); each kept page shows what is related in your memory and
  the new articles about it. In the list, an article that follows up something you kept says so, and the five of today
  favour it. "Order" in the memory does it at once. API `/api/v1/memory/order`, `/api/v1/memory/echoes`,
  `/api/v1/memory/{id}/related`; MCP `order_memory`, `related_kept`, `memory_echoes`; CLI `otr order`, `otr echoes`.
- **Correct the five.** "More like this" or "less like this" on each of the five of today: a refused article gives
  its place to another and does not come back, and what you say weighs on the next choices. Your corrections propose
  fewer or more from a source, or a rule for a word you keep refusing; with an AI, Settings › Your five rewrites your
  prompt from them, as a draft. MCP `correct_pick`, `list_corrections`, `pick_proposals`, `answer_pick_proposal`,
  `draft_pick_prompt`; CLI `otr today -more`, `-less`, `-proposals`, `-accept`, `-draft`.
- **Your five of today.** The list to read starts with five articles chosen for you, each saying why: by your signals
  (news more of your sources cover, your rules, the sources you open most), or by the AI following a prompt you write
  in Settings › Your five, or by an agent. "Choose again" makes a new choice. API `/api/v1/today`, MCP `get_today`,
  `today_candidates`, `pick_today`, `get_pick_prompt`, `set_pick_prompt`, CLI `otr today`.
- **The memory in the CLI:** `otr keep`, `otr memory`, `otr kept`, `otr categories`, `otr place`.
- **Five at a time.** The list to read shows five articles with room to read them, then asks "Done, or keep going?":
  five more, or enough for today. The rest stays where it is.
- **A memory.** "Conserva" on an article keeps it for good (its text stays when the source moves on). Select words to
  highlight them, with a note if you like; place kept articles in categories like "Tecnologia/Database", and find them
  again in Memoria by search or by category. MCP: `keep_articles`, `search_memory`, `read_kept`, `list_categories`,
  `place_kept`.
- **No more edition in the app, for now.** The page beside the list waits for an article you open. The edition
  stays for scripts and agents (API, MCP, `otr edition`).
- **A quieter triage.** Rows keep one height and open the article beside a wider list; a small bar of icons decides
  (read, later with real times, collection, skip). Each row says why it is here: when it came back, how many other
  sources cover the story, which rule collected it.
- **Decide before reading.** A tap opens an article in the list, not the article: read it now, put it off (tonight,
  tomorrow, at the weekend, when you have time), put it in a collection, or skip it. Swipe on a phone; undo any
  decision. Put-off articles wait under "Later". Labels are now called collections.
- **Choose how often sources are fetched.** From every 15 minutes to once a day, for all your sources or one, and
  "Fetch all now". The sources list shows when each one is fetched next.
- **A rule builder.** Build a rule from words, where, source and action, and see what it would have taken in the
  last 30 days before saving it. Rules can be changed, and the page no longer uses the AI.
- **AI settings that say whether they work.** "Try" beside the model and the embedding model tries what is on screen,
  saved or not, and says why it failed (the key, the model, a limit, an address). Changes wait in a save bar; a saved key
  shows as saved and stays until you replace or remove it. Fixes the embedding key that disappeared on save.
- **Watchers.** Keep a question open: Read counts the new articles with some words, or about someone or something, and
  can tell an address of yours (ntfy, a chat bot, a script) when they arrive. They sit in the sidebar with their new
  articles; "Watch" beside the search keeps a search as one. Also in the API, MCP and `otr watch`.
- **Your sources in the settings.** Settings › Sources lists every source with its folder and how its last fetch went:
  fetch it now, rename it, move it to a folder or unfollow it.
- **A sidebar as in OpenTodo.** On a computer the logo, the views, what is talked about, your sources in their folders,
  labels and your account are always in a sidebar. On a phone, tap the logo to open it.
- **Settings as in OpenTodo.** The settings are a page, not a dialog: the sections listed on the left (You, Reading,
  AI and agents, Server, About), each at its own address, with flat sections and rows. On a phone, the list and each
  section are pages of their own.
- **Stories and the edition.** The same news from different sources becomes one story, without any AI. The edition is
  what arrived since you last finished one, the news most sources cover first, at most 15 entries; finishing it marks
  it read, and the next one starts from there. In the reader it is the page beside the list (on a phone, the Edition
  pill): the stories numbered, each with its sources, and Done at the end. Also through the API, MCP (`get_edition`)
  and `otr edition`.
- **Similar articles.** Under every article, up to five from the last 30 days that say much the same: the same news
  from another source, or the same subject. It works without any AI; with an embedding model (Ollama's
  `nomic-embed-text`, for instance) it goes by meaning, and questions to the AI find articles in other words too.
- **A quieter reader.** Two columns, as in Notes: the list with its search and a row of pills (to read, all, saved,
  what is talked about), and the article on a quiet page in large type. Sources, labels and settings are behind the
  menu button. On a phone, the list fills the screen and an article replaces it.
- **OpenTodo's colours and type.** Read now uses OpenTodo's design tokens, so the two apps look like one family in
  light and dark.
- **A pretend AI on the demo.** On demo-read.open-todo.app, questions, summaries, rules in a sentence and "Talked
  about" work with a built-in pretend model that answers with the articles' own sentences, so visitors can try them
  without anyone's key. Your own server uses the AI you choose, or none.
- **Who and what articles are about.** With an AI set up, the owner can turn on reading new articles for the people,
  organisations, places and topics they are about. An article shows them; choose one to see the articles about it,
  and "Talked about" in the menu lists what most of the week's articles are about. Agents get the same, through MCP.
- **For agents and scripts.** Tokens in Settings, an MCP server at `/mcp` for AI agents (list, read, mark, save,
  label, add rules), and `otr`, a command for the terminal. A token cannot change accounts, people, the AI or tokens.
- **AI with your key.** The owner chooses Anthropic, OpenAI, Gemini, Ollama or any OpenAI-compatible server in
  Settings. Then: **ask** a question about what you follow and get a short answer that cites its articles; a
  **summary** of an article in a few points, kept for everyone who reads it; **rules written in a sentence** ("mark
  read what talks about crypto"), shown for you to check before they are added. Without an AI, nothing changes.
- **Search** every article you follow, read or not, by words in the title or the text, without caring about case or
  accents. Press `/` to search.
- **Labels** of your own on articles, listed in the menu with what is unread under each.
- **Rules**: when a word is in the title, the text or the author, of one source or any, mark the article read, save it
  or label it. A rule works on what arrives and, when you make it, on what is unread.
- **Rules proposed from what you skip.** When you keep marking read, without opening them, articles of one source with
  the same word in the title, the reader offers to do it for you. No AI needed: it counts.
- **A good reader.** Add a site or a feed (RSS, Atom, JSON Feed) by its address, in folders, or import the OPML file of
  your reader. Read everything, a folder or a source; unread, all or saved; on a computer side by side, on a phone one
  after the other; with j, k, m, s and v. Articles are shown without scripts or trackers, and images come through your
  server.
- **Accounts like OpenTodo's.** Make the owner's account with the code in the log, invite people with a link that works
  once for a week. Everyone has their own sources and reading.
- **The demo** gives each visitor a sandbox with real feeds, deleted after a day.

- **A first server.** One container that starts with nothing to set, keeps its data in `/data`, runs read-only and
  without privileges, and shows an empty app in English and Italian, light and dark. The demo shows a banner.
