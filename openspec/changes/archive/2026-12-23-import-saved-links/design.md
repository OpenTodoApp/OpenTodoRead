## Decisions

- **Imported links are kept things, not a new kind.** Search, highlights, routes and export work on them at once. They
  have no article, as any page kept by its address.
- **Formats.** Omnivore's is read as its exporter wrote it (`packages/api/src/jobs/export.ts`): `metadata_*.json`,
  `content/<slug>.html`, `highlights/<slug>.md`. Pocket's is `part_*.csv` with columns found by name, as some files have a
  `cursor` column more, and `annotations/*.json` for highlights. Pocket published no description: these come from the
  tools that read its files. A folder around them is fine, as people unpack and pack them again.
- **One place for each thing.** The memory has one category for each thing and these apps had many tags. The category is
  the app and the first tag; all the tags, when there are more, go in the note, where search finds them. All stay under one
  name so that thousands of links do not mix with the person's own categories.
- **Highlights wait for the text.** A highlight is words of the text, which comes later for Pocket. They are found by
  letters and digits, as apps copy spaces and punctuation differently; one that is not there goes in the note, as far as a
  note goes (4000 characters).
- **Slow on purpose.** One page at a time, sites in turn, two seconds between two of the same site, at most five of it in
  a pass. A site that is down or asks for fewer requests is left alone for an hour. Three tries, then the link alone.
- **The file goes to disk, not to memory**, with no name in the data folder, and is gone when read. Limits: 500 MB, 50,000
  links, 4 MB a page, 2 GB unpacked in all.
- **Where it is in the app.** In the dialog behind the memory's "+", under the address: one line and a button. The main
  action after choosing a file is "Bring them in". The same at 390 and 1280 px. No dependency is added.
