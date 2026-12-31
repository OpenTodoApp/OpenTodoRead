# Memory

What you read is soon forgotten, and links stop working. The memory holds the articles you choose to keep: a whole copy on your server, for good, with what you highlighted and wrote. It is where Read looks when you ask what you know about something.

## Keeping

Choose **Keep** on an article, or highlight words in it: that keeps it too. The copy stays when the site takes the article down, and when you unfollow the source.

You stay on the article. Press **Kept** there to write a note on the whole, choose its category, go to a highlight, share your highlights or take it out of the memory. Opened from the memory it is the same page, with everything you can do on an article, and going back leaves you where you were.

A note stays beside the words you highlighted: in the margin on a computer, under the paragraph on a phone.

For a page from anywhere else, choose **Keep a web page** and paste its address, or share it to Read from your phone. Its whole text is kept, and its site does not become a source. When the text cannot be read, as behind a sign-in, Read keeps the title and the link and says so; you can try again later.

## From Pocket or Omnivore

Both have closed. If you have the file they gave you, choose **Keep a web page** and pick it under **From Pocket, Omnivore, Readwise or a Kindle**: the `.zip` as it was, up to 500 MB, or a `.csv` from Pocket’s. Read first says how many links it holds and how many are new.

A large file is sent in parts, and a bar shows how much has gone: keep the page open until it is done. It works behind a proxy or Cloudflare with nothing to set.

- Titles and the day you saved each link stay. Links go in a category called Pocket or Omnivore, and below it by their first tag; when there are more, all the tags are in the note.
- Omnivore’s file has the articles in it, so they are back even if their site is gone. Pocket’s has only links: Read opens their pages a few at a time, which can take hours for thousands. The memory says how many are left.
- Highlights are put back in the text. One that is no longer there goes in the note.
- A page that is gone leaves its title and link.

Whether you had read or archived a link is not kept: the memory makes no such difference. The same file twice adds nothing twice.

## From a Kindle or Readwise

What you underlined in books belongs here too. In **Keep a web page**, under **From Pocket, Omnivore, Readwise or a Kindle**, choose one of these:

- **Kindle**: the file `My Clippings.txt`, in the folder `documents` of the device joined to your computer with a cable.
- **Readwise**: the `.csv` with all your highlights, from its export page.

Each book becomes one thing in the memory, made of its highlights with your notes beside them. They are searched, asked about and given back as those of an article. Read says first how many are new. Choose the same file again after the next book: only what is new comes in, and what you took away does not come back.

A `.csv` you make yourself works too, with the columns `Highlight`, `Title`, `Author`, `URL`, `Note` and `Date`; only the first two are needed. For a paper book, give an assistant [connected to Read](agents.md) the photo of a page you underlined, and ask it to bring the words in.

## From Readwise Reader

Reader gives your library in two files, and both are needed. In its settings, under **Export account data**, choose:

- **Export Library as CSV**: a `.csv` with the list. It says what is yours and what only came from your feeds, with the addresses, the tags and the days.
- **Export Full Files and Articles**: a `.zip` with the texts, PDFs and EPUBs, without any of that.

Then, in **Keep a web page**, under **From Pocket, Omnivore, Readwise or a Kindle**, choose both at once. If you choose only the `.zip`, Read asks for the `.csv`. This is what happens to them:

- What was still to read there goes in the [library](library.md) under **To read**, with its tags as [collections](collections.md). What you had archived goes in the memory, in a category named after its first tag.
- PDFs, EPUBs and newsletters come from the `.zip`, and so do the texts of web pages, also of those that are gone.
- A YouTube video has [its player](deciding.md), and what is said in it keeps its times. If you brought it in before Read kept them, the same files again add them; your highlights and notes stay.
- What only passed through your feeds is left out, and Read says how many there were. To follow the same feeds, choose **Export Feeds as OPML** in Reader and import that file from [Sources](sources.md).
- Something that is here already, by its address or as the same file, is not there twice. The same files again bring in only what is new: what you read here, or took out of To read, stays so.
- How far you had read is not kept. A PDF that is locked or damaged is left out, or stays as a link when it has an address.

The `.csv` alone works too: the texts are then read from their pages, and what has no web address is left out. For your highlights, export the `.csv` of Readwise as well and choose it after.

## Finding its place

Each kept article has a category, with levels such as `Technology/Databases`. You choose it, or Read puts the article beside similar ones; with [the AI](ai.md) set up it can also find a place for something new. **Put what is new in its place**, behind the three dots above the list, does it now for what is still **To place**. What you placed yourself is never moved.

## Finding it again

What you keep is in the [library](library.md), under **Kept**: your categories and collections by name, a few of your highlights, others every day, and what you kept last. **All you kept** is the whole list, and the **Galaxy** a [map](galaxy.md) that draws itself.

Search by words or [by meaning](search.md), in texts, highlights and notes. What you type is found at once, and **What do I know about…** gathers everything on a subject: your highlights first, then the articles, when you kept them, and what is new about it. With the AI set up it can also answer, naming the kept articles it used.

**Go back over a few**, in the memory and on a category, brings back up to five highlights, one at a time. Say whether each should come back **Soon** (a week), **In a while** (a month, then longer each time) or **Not again**; it stays in the memory all the same. **Ask me this** hides words you choose, or puts your question first, so that you can try to remember before you look. There is nothing to catch up on: the days you skip do not add up.

When you open an article close to something you kept, Read says so above its text, and shows your highlight.

## Linking things

A category says where something goes. To put side by side a few articles from different categories, use a [collection](collections.md).

## Taking it elsewhere

- **One thing.** Open it and choose **Share**. **Copy highlights as Markdown** is for a notes app. **Share a page of it** gives you an address for a friend: whoever has it reads the title, your highlights and your notes, also those you add later, and never the text. **New address** ends the old one, and turning it off ends the page. For it to reach people outside your home, the server must be reachable from there.
- **A highlight.** Press it, then the picture: it becomes an image with where it is from, to save or send. It is made on your device.
- **Everything.** **Settings › Sources** exports the whole memory, as Markdown files or as one JSON file.
- **By itself, to Notion or another service.** [Connect it](services.md) once, and what you keep goes there within a few minutes.
- **A folder that stays up to date**, such as one of Obsidian: `otr export -into FOLDER`. Run it again and it writes only what changed. A file you changed there is left as it is.

## From elsewhere

`otr keep` (with an article’s id or any address), `otr import`, `otr memory`, `otr highlights` and `otr know`, the API and an agent over MCP do the same. `otr export` gives you the whole memory as JSON, or as Markdown files.
