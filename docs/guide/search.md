# Search by meaning

You often remember what an article said, not the words it used. Read compares meanings: “electric cars” finds an article on battery vehicles, also when it is in another language. It does so in your [memory](memory.md), in questions to the AI and for similar articles.

The search for articles is simpler: it finds the words you type, in the title or the text. There is one, in the [library](library.md).

## Finding exactly that

In every search, and in a [watcher](watchers.md), you can say more than words:

- `"vision pro"`: exactly these words, in this order.
- `apple -recipe`: with “apple”, without “recipe”. A dash works before quotes too.
- `title:apple`: only in the title. `author:doctorow` and `source:verge` look only at who wrote it and where it comes from.

They go together: `apple -recipe -"press release" source:verge`. The last word can be only the start of one, so the list follows you as you type; in closed quotes it is whole. In the memory, meaning still helps with the plain words, and the rest must be as you wrote it.

## Filters

The sliders in the search field open the filters. Pressing one writes it in the field, and you can write them yourself, with words or alone:

- `kind:podcast`, `kind:newsletter`, `kind:book`, `kind:pdf`, `kind:video` or `kind:article`. Books, PDFs and videos are among the articles too.
- `minutes:<15`, `minutes:>20` or `minutes:5-15`: how long it takes to read or to hear. What has no known length is not found.
- `is:unread`, `is:read`, `is:later`, `is:kept`, `is:new` for what you never opened, or `is:started` for what you left in the middle.
- `collection:shortlist`, or `collection:"to cite"` when its name has spaces: what is in that collection. Write its whole name.
- `site:arxiv.org`: what has its address on that site, whichever source brought it.
- `after:7d` for the last 7 days, or a date: `after:2026-06`, `before:2026-12-01`.

A dash turns one around: `-kind:newsletter`. Commas ask for any of a few: `kind:book,pdf`. For a short read, try `is:unread minutes:<5`. **Save view** keeps such a list in [Explore](explore.md), and you can pin it.

In the memory, `site:`, `minutes:`, `before:` and `after:` work, and the days count from when you kept it.

## Which model

An embedding model turns a text into numbers that can be compared. **Settings › Search and embeddings** says which one to use:

- **Built in**: inside Read, in 50 languages. Nothing leaves your server and there is nothing to install. Start with this one.
- **External**: a model you run or pay for, such as Ollama. More precise, and your articles are sent to it.
- **Words only**: no model. Read compares words, not meaning.

When you change the model, Read makes the numbers again in the background. Search works meanwhile, and gets better.

The search engine that finds [new sites on the web](explore.md) is on the same page, and is another thing: it never sees your articles.

## From elsewhere

`otr search`, the API and an agent over MCP choose between **Built in** and **Words only**. An external model is chosen only in the app.
