## Decisions

- **The OpenAI protocol** (`/audio/transcriptions`): providers speak it, and so do whisper.cpp, speaches and LocalAI at home.
- **Kept where a published transcript is** (`item_pages`), with the model's name, so reading, searching and following are the same code.
- **MP3 is cut without decoding it**, at the quietest frames near the wanted length: no dependency, services limit the size of a
  file, and what is written is kept piece by piece. Other formats go whole, up to 100 MB.
- **A minute at a time, or four** when the service gives times. Newer models give none; the start of a short piece is close
  enough to follow the text.
- **One at a time, in memory.** A restart loses the pieces of an unfinished episode; it is not worth a table.
- **Read says minutes, not money**: prices change, and a server at home has none.
- **On the screen**, at 390 and 1280 px: one quiet link under the notes, whose question, progress and failure take its place; settings follow
  the page of the external search model.
