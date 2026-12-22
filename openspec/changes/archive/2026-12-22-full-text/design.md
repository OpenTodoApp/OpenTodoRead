## Finding the article in a page

`content.Page` (0.3.0) scored paragraphs and gave plain text, enough for a summary. To show and keep an article it must
keep headings, lists, images, code and tables, and leave out what surrounds them on sites of every kind.
`codeberg.org/readeck/go-readability/v2` 2.1.3 is a maintained Go port of Mozilla's Readability (Firefox's reader view).

- Licence MIT; it brings cascadia (BSD-2-Clause), go-shiori/dom, gogs/chardet and itlightning/dateparse (MIT).
- It makes no request: only its parser is used, never `FromURL`.
- On its 134 real pages, `content.Page` overlaps the expected text by 0.80 on average (37 pages under 0.8). The library
  gives the expected text on all, as it must: the pages are its own tests. 7 ms a page on average, 54 ms at most.

Its result goes through `content.Clean` like any feed: same allow-list, images through the signed route.

## Is the feed's text cut?

`content.Cut`: under 500 characters, or ending in an ellipsis, "[…]" or a line such as "Read more" (six languages). A
wrong yes costs one request: the page's text is used only when it is longer than the feed's.

When the page does not contain how the feed's text begins, the two are different texts (a blogger's comment on a link,
an editor's standfirst): the feed's text stays on top and the page's follows a line.

## Where it is kept

`item_pages`, beside the item, so that the feed's text stays and an edit of the feed does not undo the page. Every
reader of an article's content takes the page's when there is one. Search's index and the vectors are made again.
A kept copy takes the longer text only if every highlight is still in it.

## When

`POST /api/v1/items/{id}/page` when the app opens an article marked `page: "wanted"`; a background job ("pages") for the
five, what is kept, and sources set to "always" (the last 7 days). One page at a time, two seconds between two of the
same site; at most three tries, hours apart, and one when the answer is final (404, not a page, nothing more in it).

## The screen

Main action: reading. One line where the text ends, at 390 and 1280 px alike: "Reading the rest from the page…", then
"Whole text from the page · Show the feed's", or why it could not be read with "Try again" and
the way to the original. No new layout.
