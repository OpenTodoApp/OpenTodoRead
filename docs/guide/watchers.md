# Watchers

A watcher is a search that keeps looking. Give it words, such as a product, a law or a person, and it finds every new article of your sources that has them. A dot beside its name says that there is something you have not seen yet.

## Making one

Search for something and choose **Watch**, the eye beside the field, or choose **New watcher** in [Explore](explore.md). It is written as a [search](search.md): every word must be in the article, `"exact words"` go in quotes, `-word` leaves out and `source:` looks in one source. For example, `apple -recipe source:verge`. Opening the watcher shows what it found and clears the dot.

## On the whole web

Tick **Look on the whole web too** and a watcher also finds new articles on sites you do not follow. Or search a subject at the top of [Explore](explore.md) and choose **Follow this subject on the whole web**, under the sites.

- It uses your own search engine, the one of [Explore](explore.md); if you have none, Read asks for it there.
- It searches at once, then three times a day. That is about 90 searches a month for each watcher, and at most 10 watchers can do it. Tavily and Brave give about 1,000 a month for free, and a search in Explore uses two of them: with 10 watchers, about 50 searches in Explore are left.
- Read opens each page and keeps only articles of the last two weeks that have all your words, at most 10 a search. An article has the name of its site. The sites you follow are left out, because their articles arrive anyway, and so are those you chose never to see again.
- Choose words that say enough: `"James Webb"` finds better than `telescope`. `-word` and `-site:example.com` leave out; other filters do not work on the web.
- If the engine refuses the key or the month's searches are finished, the list says so.
- Turn it off, or remove the watcher, and what it found there leaves, but for what you opened or kept.

All that is found on the web is also in **From the web**, among your sources.

## A view

A search of [filters](search.md) alone, such as the podcasts under 15 minutes, is a view: a list to come back to. It has no dot, because there is nothing it looks for. Search with the filters, then choose **Save view**; it is in Explore with the watchers, and you can pin it.

## Notifications

Tick **Notify my devices** on a watcher and, when it finds something, your phone or computer says so, also with Read closed. A [source](sources.md) can notify you of each new article too. It is all off until you turn it on.

- Each device is allowed on its own: ticking the box asks the browser or the app you are using. **Settings › Notifications** has all of them, a switch for each watcher and for the sources that notify, and a test.
- Several finds close together make one notification, at most every 5 minutes, and a new one takes the place of the last. Touching it opens what the watcher found.
- If the test does not arrive, the page says where it stopped. When it did arrive and you saw nothing, the computer or phone is hiding it: on a Mac, look in **System Settings › Notifications** for your browser, and check that no Focus is on.
- In the browser of an iPhone or iPad, first add Read to the Home Screen (**Share**, then **Add to Home Screen**) and open it from there. Read must be at an https address.
- In the [phone apps](phone.md) notifications come later than in a browser: there is no server of ours in the middle, so the app asks yours now and then.
- Signing out on a device, or changing your password on another one, ends its notifications. So does not opening Read there for 90 days.

To a browser, a notification travels from your server through the service of whoever makes the browser: Google for Chrome, Apple for Safari, Mozilla for Firefox. It is encrypted for your browser. That service knows which device gets one, when, from which server and how long it is, never what it says. The phone apps ask your server directly, and nobody else knows.

## Being told elsewhere

A watcher can have an **Address to tell**: an https address, such as a chat bot, ntfy or a script of yours, that receives the titles and links of new articles, at most every 5 minutes. Each call is signed with the key shown there, so the receiver can check that it came from your server.

## Watcher or rule?

A watcher only shows you articles. A [rule](rules.md) does something to them: marks them read, keeps them or puts them in a collection.

## From elsewhere

`otr watch`, the API and an agent over MCP add watchers, turn their notifications on or off (`otr watch ID -notify on`), have them look on the web (`otr watch ID -web on`) and read what they found. An agent cannot set the address, nor allow a device.
