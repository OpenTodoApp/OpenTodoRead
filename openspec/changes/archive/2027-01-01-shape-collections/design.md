## Decisions

- **A collection is still its name.** What is filed keeps the name in its own row (`item_labels`, `memory.category`); the new table has only what the person
  says of a name: that it is there, its place, its colour. So nothing filed is moved by the migration, and older tables need no key.
- **One undo.** What a change touched is read before and after it, and taking it back writes only what the change itself had written: what was
  filed meanwhile stays. It is undone by the name of the change, as a change of many articles is (`/items/bulk/undo`), and the server keeps the last 20 in
  memory.
- **Joining is never a surprise.** The same name is a conflict unless `merge` is asked for. The app turns its button into "Join with".
- **The address of a feed is that of a collection, not of a name.** It follows a rename. Joined, the one that goes in loses its own, as its readers
  were given another collection.
- **Order is among those side by side**, so moving one brings along what is in it. Those the AI made for a while have no place, and come last.
