## Decisions

**A state is worked out, not stored.** `item_states` has when an article was read, opened, heard and put off; the state
follows from them (`Item.State`). Only one column is new, `touched_at`: when the person last did something with it by
hand. A rule and "mark all read" do not set it, or a thousand articles swept away would fill Recent.

**Read and never opened is skipped**, as Today already had it. So that a person can say they read something elsewhere,
the API takes a state: `read` on what was never opened marks it opened too.

**Started stays among the unread.** Unread means not read, for the lists, the counts and the other RSS apps. What Read
offers by itself (the five, Explore, the edition) leaves out what was opened: before, opening took it out by marking it.

**A short text.** An article whose end is in view when it opens has no end to scroll to. It is read once it has been open
for ten seconds, unless it is put off. The button says it at any time.

**Later is part of the library** and keeps its name on the API (`show=later`), where scripts use it.

**Routes become collections, not a new thing.** A collection may have an order (`item_labels.place`), given only by the
migration for now: a new article comes last. What is on a route and never was an article (a web page, a book's
highlights) becomes an article among the saved pages, since only articles are in collections. The way an article bore on a
route, why, and the thoughts after it go to its note, after the name of the route. A route with thoughts and no article
becomes a page of the memory. Names of collections may have 200 characters, as the titles of routes had.

**Those left halfway.** Opening marked them read. What was opened in the last two weeks and has a place in its text is
made unread again by the migration: it is what Today offers to go on with.

## Left out

Moving an article within a collection's order; what was kept and never was an article in Recent (it is in Kept).
