# Watchers

A watcher is a search that keeps looking. Give it words, such as a product, a law or a person, and it finds every new article of your sources that has them. The sidebar counts those you have not seen yet.

## Making one

Search for something and choose **Watch**, the eye beside the field, or choose **New watcher** in the sidebar. It is written as a [search](search.md): every word must be in the article, `"exact words"` go in quotes, `-word` leaves out and `source:` looks in one source. For example, `apple -recipe source:verge`. Opening the watcher shows what it found and starts the count again.

## Being told elsewhere

A watcher can have an **Address to tell**: an https address, such as a chat bot, ntfy or a script of yours, that receives the titles and links of new articles, at most every 5 minutes. Each call is signed with the key shown there, so the receiver can check that it came from your server.

## Watcher or rule?

A watcher only shows you articles. A [rule](rules.md) does something to them: marks them read, keeps them or puts them in a collection.

## From elsewhere

`otr watch`, the API and an agent over MCP add watchers and read what they found. An agent cannot set the address.
