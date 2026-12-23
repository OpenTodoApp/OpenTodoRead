# Rules

A rule does the boring part for you: when an article has a certain word, do this. For example, mark read whatever has “sponsored” in the title, or put everything on “SQLite” in the collection Databases.

## Making one

1. Write one or more words. One of them is enough; case and accents do not matter.
2. If you like, write under **But none of these** the words that stop it: “apple”, but not “recipe”.
3. Say where to look: the title, the text, the author or anywhere, from one source or from any.
4. Say what to do: mark it read, keep it in your [memory](memory.md) or put it in a [collection](collections.md).

Before you save, the page shows the articles of the last 30 days the rule would have taken, so you see at once if a word catches too much. A saved rule acts on new articles as they arrive, and on those still unread.

## Words and exact words

A word is also found inside longer ones: “sponsor” takes “sponsored” too. In quotes it is found only as you write it:

- `"AI"` takes “AI” and not “said”.
- `"open source"` takes the two words together, in that order.
- `"C++"` takes “C++” and not “vitamin C”.

It works the same in both fields. A dash before a word, as in a [search](search.md), puts it among those to leave out.

## Suggested rules

When you skip many articles of one source with the same word in the title and never open one, Read suggests a rule. It counts, without AI. If you say no, it does not ask again.

## From elsewhere

`otr rules`, the API and an agent over MCP do the same.
