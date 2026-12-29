# Rules

A rule does the boring part for you: when an article like this arrives, do that. For example, mark read whatever has “sponsored” in the title, or put [off](deciding.md) long podcasts until the weekend.

## Making one

Choose **New rule** in **Settings › Rules**, or one of the four to start from. A rule reads from top to bottom:

1. **When an article arrives with…** Each block is a condition, and all of them must be met. Inside a block one is enough: one of the words, one of the sources.
2. **Then** choose what to do, one thing or more: put it in a [collection](collections.md), keep it in your [memory](memory.md), put it off until later, add it to the end of [Up next](listen.md), or mark it as read. What is marked read cannot also be put off.

- **Title, Text, Author, Anywhere**: words. Anywhere is the three together.
- **Source, Folder**: where it comes from.
- **Kind**: article, podcast or newsletter.
- **Length**: minutes to read or to listen to.

Beside each name you can turn it around: **does not contain**, **is not**. At least one block must say what to take.

The length is that of the text the feed gives, or of the episode. When it is not known, as with a feed that gives only the first lines, the rule leaves the article alone.

While you build it, the page shows the articles of the last 30 days it would have taken, with the words that chose them. A saved rule acts on new articles as they arrive, and on those still unread.

## Changing and pausing

Choose a rule to change it or remove it. Its switch pauses it: nothing is lost, and when you turn it on again it acts on what arrives from then on. What a rule already did stays.

## Words and exact words

A word is also found inside longer ones: “sponsor” takes “sponsored” too. In quotes it is found only as you write it:

- `"AI"` takes “AI” and not “said”.
- `"open source"` takes the two words together, in that order.
- `"C++"` takes “C++” and not “vitamin C”.

A dash before a word, as in a [search](search.md), puts it in a block of words to leave out.

## Suggested rules

When you skip many articles of one source with the same word in the title and never open one, Read suggests a rule. It counts, without AI. If you say no, it does not ask again. To have no suggestions at all, turn off **Suggest rules from what I skip** in **Settings › Appearance** (`otr theme -suggest off`).

## Muting a subject for a while

Sometimes one subject is everywhere: an election, a tournament, a launch. Search for it and choose the crossed speaker beside the field, or choose **Mute a subject** in **Settings › Rules**. Say for how long: **1 day**, **1 week**, **1 month** or **Always**. Before you mute, you see which unread articles would leave.

- It is written as a [search](search.md): every word must be there, anywhere in the article. `title:election` counts only titles, and `"AI"` in quotes does not take “aim”.
- Muted articles leave your lists and your [five](five.md), and so do new ones. Nothing is deleted or marked read: a search finds them, and a [watcher](watchers.md) still counts them.
- What you opened, kept, put off or put in a collection yourself stays where it is.
- When the time is over, new articles on it come back by themselves. The old ones do not, so that you do not find them all at once.
- **End now**, in **Settings › Rules**, brings back what it hid too. There you also see until when each subject is muted and how many articles it hides.

## From elsewhere

`otr rules` and `otr mute`, the API and an agent over MCP do the same.
