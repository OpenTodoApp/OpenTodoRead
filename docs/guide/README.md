# The guide

What each part of Read is for and how to use it. The question mark beside a title in the app opens its page here, in the person's language and without a network; the website shows the same pages at [read.open-todo.app/docs/guide](https://read.open-todo.app/docs/guide/).

- [Your five](five.md)
- [Deciding what to read](deciding.md)
- [Memory](memory.md)
- [Routes](routes.md)
- [Collections](collections.md)
- [Watchers](watchers.md)
- [Sources](sources.md)
- [Newsletters](newsletters.md)
- [Rules](rules.md)
- [Search by meaning](search.md)
- [The AI](ai.md)
- [Tokens and agents](agents.md)
- [OpenTodo](opentodo.md)
- [Statistics](statistics.md)

## Interface language

Read follows the first supported language of your device. In **Settings › Account**, choose **Interface language** to use English, Italian or Ukrainian on this device instead. Choose **Device language** to return to automatic selection. The guide itself remains available in English and Italian.

## Writing a page

- English here, Italian in [`it/`](it/), with the same name and the same number of headings, lists and links. `npm test` checks it, and that this list, the files and the app name the same pages.
- The first line is the title. The first paragraph says what the thing is for, with an example a person would recognise.
- Then how to use it, in the words the app shows, in **bold**. No screenshots: they age, and the app is beside the page.
- Paragraphs, `##` headings, lists, bold, code and links to other pages. A list item is one line. Nothing else is drawn in the app.
- The website copies the English pages with `npm run guide:sync` in [its repository](https://github.com/OpenTodoApp/OpenTodoReadWebsite).
