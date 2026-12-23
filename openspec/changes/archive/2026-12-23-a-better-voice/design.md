## Decisions

- **The OpenAI protocol** (`/audio/speech`, MP3): providers speak it, and so do Kokoro-FastAPI, speaches and LocalAI at home.
- **Files, not the database:** an hour is about 25 MB, and a copy of the database is made every day. A sound can be made again, so
  backups leave it out; a restored server offers to make it.
- **A few paragraphs at a time**, 400 to 1,500 characters: a failure loses little, and each piece's length, read from its frames,
  says when its paragraphs start without asking the service.
- **One MP3 with a table of its parts** in its first frame, so that a player lands on the right second.
- **The place is the article's**, not a second: reading, the device's voice and this one share it, on every device.
- **Kept on the device by the page, not the service worker:** a sound is asked for in parts, which a cache does not answer. The page
  plays it from memory. The last 30 are kept, and leave with the session.
- **On the screen**, at 390 and 1280 px: the same quiet link, question, progress and failure as for an episode's words; nothing is there
  until a voice is set up.
