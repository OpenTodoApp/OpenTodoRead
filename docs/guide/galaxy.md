# Galaxy

Every article you follow or keep, as a map. Two articles that say much the same are near each other, even from different sources or in different languages. If you kept something about the oceans last spring, what has come out since is right beside it.

It is in the sidebar, under the library (`g` then `g`). On a phone, it is the strip of stars at the top of the library.

## Moving around

- Drag to move, scroll or pinch to zoom, and choose **See it all** to come back.
- A name on the map is a theme: the words its articles share. Coming closer shows the smaller themes inside it, then the articles, on cards with their title and picture.
- Choose an article to see its closest ones, joined by lines. Going from one to the next is a way to explore: the way you came stays drawn, and **Back** follows it.
- **Search** finds by meaning and lights up what it found.
- With the keyboard, the arrows move the map or, with an article chosen, go from star to star. **Enter** opens it, **Esc** goes back.
- On a phone, the list under the map is a sheet: pull it up to see more, down to see the sky.
- **Themes** and **Collections** change what the colours and the list stand for; **Sources** brings every article into its source (see below). Among the collections, what you never filed is grey, and **In no collection** lights it up.

## What the stars say

- A star with a ring is something you kept. A full one is to read, a faint one you have read.
- **To read** and **Kept** dim all the others.
- An arrow beside a theme says that it is growing: this week it takes at least twice its usual room.

## Doing something with it

Everything you do in a list, you can do here, and **Undo** takes it back.

- **Draw around articles** (the loop beside the map, or a drag with Shift held) selects what is inside the line. Then mark them read, keep them, put them off, skip them, put them in a collection or lay them on a [table](tables.md), all at once. Drawing again adds more; a touch on a star adds it or takes it out.
- Choose a theme to read what is in it, to **mark it all as read** when it does not interest you, or to **make a collection** of it.
- Choose a collection to see what is **close to it** and not in it yet. Add one, or all those in sight.
- Choose an article to read it, or to decide on it there.

To come here from elsewhere, choose **See in the Galaxy** in the menu of a collection or a source, or under the similar articles at the end of an article.

## The map of your sources

Choose **Sources**, and the stars fly into the source they come from. Each source is a small galaxy made of its own articles, in the colours of the themes it writes about, the newest in the middle. Sources that write about the same are near each other, joined by a line. An empty ring is a source with no article on the map.

Beside the map:

- **The same news** names the pairs where at least a quarter of one's articles of the last 30 days were on news the other had too. You may need only one of them.
- **On one or two sources** has your collections, and the themes, that hardly anyone else writes about: if that source stops, you lose the subject. The magnifying glass looks for more on the web, with your own search key ([Explore](explore.md)).
- **Your sources hardly write about** has the subjects of Read's ten ready selections that are far from the titles of everything you follow; on the map, they are the dotted rings outside. Choose one to see its sources. Read cannot know of a subject that none of your sources ever mentions and that it has no selection for, so this is a hint and not a judgement.

Choose a source to see what it writes about, the sources most like it and how much of it you also had from others. There you can move it to a folder, give it more or less room in your five, or stop following it. To do it for many, draw around them.

## How it is made

From the same vectors as [search by meaning](search.md), on your server and without an AI. It holds everything you kept and the newest articles of the last year, 12,000 at most. It is drawn when you open it, and again after ten minutes, starting from where everything was, so that places stay familiar. [Statistics](statistics.md) say how much you read and when; the galaxy says where, and draws itself.

## From elsewhere

`otr galaxy`, the API and an agent over MCP give the themes, their articles, and what is close to a collection (`otr galaxy -label Climate`). `otr galaxy -sources` gives the map of the sources in words.
