## Decisions

- **A character of the plain text**, where a paragraph starts, as highlights count them: not a scroll height, which another screen,
  text size or image changes, nor the number of a paragraph, which every client would have to count alike. An agent
  passes it to `read_article` as it is, and hearing can start from it.
- **A new text has no old place.** When an article's text becomes its page's, or the feed's again, the place goes.
- **The end is the start.** Once the end of the text is in view the next time is from the top.
- **Told when the person is still** for a moment, and when they leave. Without a network the place stays on the device and is told later,
  with what was read. The last device to write wins, as with episodes.
- **On the screen** nothing is new, at 390 or 1280 px: the article opens where it was left. Who has already moved is not moved.
