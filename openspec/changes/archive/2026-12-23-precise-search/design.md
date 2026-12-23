## Decisions

- **The rule's words to leave out are their own list, not a dash in `words`.** `-50%` is a word rules look for today,
  and the builder shows two plain fields. The builder does move a word typed with a dash to the second field.
- **Leaving out works like looking for, in each place.** In a search a word is a whole word, so `-ai` leaves "said"; in
  a rule it is found inside longer ones in both lists, and quotes make it exact in both.
- **A rule's quotes are read as written, a search's by the index.** `"C++"` in a rule is not "vitamin C"; the search
  index holds letters and digits only, so there it is "C".
- **Author and source are not in the index.** They are compared by a SQL function while the list is walked, newest
  first; the sources are matched once. Rebuilding the index would lose the texts it alone holds.
- **What a rule leaves out is looked for in the whole text**, also on unread articles and in the preview, which look for
  its words in the title, the author and the start of the text.
- **In the memory meaning stands in only for the plain words**; quotes, fields and dashes must hold.

The builder's one action stays "Create the rule"; the new field is under the words, one column at 390 and 1280 px.
