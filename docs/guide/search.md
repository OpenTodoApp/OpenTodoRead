# Search by meaning

You often remember what an article said, not the words it used. Read compares meanings: “electric cars” finds an article on battery vehicles, also when it is in another language. It does so in your [memory](memory.md), in questions to the AI and for similar articles.

The search above a list of articles is simpler: it finds the words you type, in the title or the text.

## Which model

An embedding model turns a text into numbers that can be compared. **Settings › Search and embeddings** says which one to use:

- **Built in**: inside Read, in 50 languages. Nothing leaves your server and there is nothing to install. Start with this one.
- **External**: a model you run or pay for, such as Ollama. More precise, and your articles are sent to it.
- **Words only**: no model. Read compares words, not meaning.

When you change the model, Read makes the numbers again in the background. Search works meanwhile, and gets better.

## From elsewhere

`otr search`, the API and an agent over MCP choose between **Built in** and **Words only**. An external model is chosen only in the app.
