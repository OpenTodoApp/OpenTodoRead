# Design

- **All the parts of a file are cleaned as one text** (`content.CleanFile`): a link in one chapter is to a place in another, so
  each part keeps the name it has in the file and links are resolved against it.
- **Names of Read's own.** The ids of a file never reach the page: they repeat between chapters, and could take the name of
  something in the app. Only places that something links to get an id, `in-1`, `in-2`…, once each. A link is kept only when it is
  to one of those; anything else in the file leaves only its words.
- **The sanitiser still decides what stays**, with the same rules as for any page; the only new thing it lets through is an
  address made of `#` and one of those names.
- **A place that is missing**: in another chapter, the link goes to the chapter's start; in the same one, only the words stay.
- **The app moves the text itself** (`Prose`), looking for the place inside that text only, and puts the focus there, so that a
  screen reader goes on from it. The address is the app's, so it is not touched.
- **Translations** keep the places: `content.Join` puts back an empty one the model forgot, as it does with images.
- **The screen**: the article, whose main action is still to read. At 390 and at 1280 px a chapter or a note comes just under the
  bar, and the number one goes back to comes in the middle, with its sentence above it. With a finger, a link is easier to press
  than its words are wide; a long one may wrap a word sooner.
- No new dependency.
