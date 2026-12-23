## Decisions

- **A transcript is the episode's page.** Read already keeps the text of an article's own page beside the feed's, reads it
  when the article is opened, kept, put off or among the five, tries again after a failure, and lets the person go back.
  A transcript takes the same road (`item_pages`, marked `said`), so search, highlights, the memory, offline copies and
  summaries need nothing of their own. "Never" and "as soon as it arrives" of a source hold for it too.
- **What a file is, its text says.** Hosts label them loosely, so the feed's type only chooses among several files:
  captions first (times and speakers in few bytes), then JSON, SubRip, HTML, plain text; the podcast's language first.
- **Into paragraphs.** Captions are cut to fit a screen. Those of one speaker are joined up to a sentence's end, so that all
  five kinds of file of the same episode read the same.
- **Plain text only.** Nothing of the file's own markup is shown: its words are escaped into paragraphs that Read writes. The time of each is in
  `data-at`, an attribute the sanitiser takes from any other text.
- **The whole of it.** The plain text kept for search grows from 50,000 to 300,000 characters: an hour of talk is about
  55,000. A summary reads up to 100,000 of a transcript. Search by meaning still reads only the start, as for any long
  article.
- **On the screen** there is one new thing: a time above a paragraph, at least 15 seconds after the one before. At 390 and 1280 px it is the article's own page. Its main action is still to
  play. The keyboard reaches every second with the player's slider.
