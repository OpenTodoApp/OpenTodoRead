# Rules

A rule does the boring part for you: when an article like this arrives, do that. For example, mark read whatever has “sponsored” in the title, or put [off](deciding.md) long podcasts until the weekend.

## In your own words

With an [AI](ai.md) set up, write the rule as you would say it, at the top of **Settings › Rules**: “put long interviews with scientists off to the weekend”. Read turns it into the blocks below, tries it on your articles and waits: nothing is saved until you choose **Create the rule**. What it could not put in the rule, it says.

Such a rule can have one more block, **Subject**: what the article is about, in your words, such as “celebrity gossip, not cinema”. No list of words would find that, so your AI reads the title and the start of each article that meets the other blocks, and decides.

- It costs a little for each article. Add a source, a folder or a kind to have it read fewer. **Settings › Statistics** shows what it used.
- It acts within some minutes of an article arriving. When you save the rule, it also reads your unread articles of the last 30 days, the newest 200 at most.
- It can be wrong. When it is not sure it leaves the article alone, and what a rule does you can undo on the article.
- Your AI is off or does not answer: the articles wait, and nothing happens to them.

Without an AI you have everything else on this page, and none of it needs one.

## Making one

Choose **New rule** in **Settings › Rules**, or one of the four to start from. A rule reads from top to bottom:

1. **When an article arrives with…** Each block is a condition, and all of them must be met. Inside a block one is enough: one of the words, one of the sources.
2. **Then** choose what to do, one thing or more: put it in a [collection](collections.md), keep it in your [memory](memory.md), put it off until later, add it to the end of [Up next](listen.md), or mark it as read. What is marked read cannot also be put off.

- **Title, Text, Author, Anywhere**: words. Anywhere is the three together.
- **Source, Folder**: where it comes from.
- **Kind**: article, podcast or newsletter.
- **Length**: minutes to read or to listen to.
- **Paywall**: what the site says is for those who pay. More on it below.

Beside each name you can turn it around: **does not contain**, **is not**. At least one block must say what to take.

The length is that of the text the feed gives, or of the episode. When it is not known, as with a feed that gives only the first lines, the rule leaves the article alone.

While you build it, the page shows the articles of the last 30 days it would have taken, with the words that chose them. A saved rule acts on new articles as they arrive, and on those still unread.

## What is behind a paywall

Many newspapers mix free articles with some for subscribers only. If you do not subscribe, a rule can mark those as read: choose **Paywall**, add the source or its folder, and then **Mark as read**. Turned to **no**, it takes the others.

Newspapers say on each page, for search engines, whether the article is free. Read looks at the page of each article that meets the other blocks, and takes the site at its word. An article it knows to be behind a paywall has a small lock in the lists.

- Look before you save. The page says how many pages are still to look at, and **Try it on the newest 10** looks at those. Some sites say that everything is for subscribers, also what they let you read: with those, the rule would mark it all.
- It acts within some minutes of an article arriving.
- A site that says nothing, as most blogs, has no paywall for Read. One that does not open to a server, as some large newspapers, is not known: the rule leaves its articles alone, whether you chose yes or no.
- Read asks for one page for each article, so name the sources or the folder where it matters.
- It only recognises a paywall. To read whole what you pay for, see [Articles you pay for](sources.md).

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

Sometimes one subject is everywhere: an election, a tournament, a launch. Search for it and choose **Mute** under the field, or choose **Mute a subject** in **Settings › Rules**. Say for how long: **1 day**, **1 week**, **1 month** or **Always**. Before you mute, you see which unread articles would leave.

- It is written as a [search](search.md): every word must be there, anywhere in the article. `title:election` counts only titles, and `"AI"` in quotes does not take “aim”.
- Muted articles leave your lists and your [five](five.md), and so do new ones. Nothing is deleted or marked read: a search finds them, and a [watcher](watchers.md) still counts them.
- What you opened, kept, put off or put in a collection yourself stays where it is.
- When the time is over, new articles on it come back by themselves. The old ones do not, so that you do not find them all at once.
- **End now**, in **Settings › Rules**, brings back what it hid too. There you also see until when each subject is muted and how many articles it hides.

## From elsewhere

`otr rules` (with `-say "your sentence"` too) and `otr mute`, the API and an agent over MCP do the same.
