# Search by meaning

You often remember what an article said, not the words it used. Read compares meanings: “electric cars” finds an article on battery vehicles, also when it is in another language. It does so in your [memory](memory.md), in questions to the AI and for similar articles.

The search above a list of articles is simpler: it finds the words you type, in the title or the text.

## Finding exactly that

In every search, and in a [watcher](watchers.md), you can say more than words:

- `"vision pro"`: exactly these words, in this order.
- `apple -recipe`: with “apple”, without “recipe”. A dash works before quotes too.
- `title:apple`: only in the title. `author:doctorow` and `source:verge` look only at who wrote it and where it comes from.

They go together: `apple -recipe -"press release" source:verge`. The last word can be only the start of one, so the list follows you as you type; in closed quotes it is whole. In the memory, meaning still helps with the plain words, and the rest must be as you wrote it.

## Which model

An embedding model turns a text into numbers that can be compared. **Settings › Search and embeddings** says which one to use:

- **Built in**: inside Read, in 50 languages. Nothing leaves your server and there is nothing to install. Start with this one.
- **External**: a model you run or pay for, such as Ollama. More precise, and your articles are sent to it.
- **Words only**: no model. Read compares words, not meaning.

When you change the model, Read makes the numbers again in the background. Search works meanwhile, and gets better.

## From elsewhere

`otr search`, the API and an agent over MCP choose between **Built in** and **Words only**. An external model is chosen only in the app.
