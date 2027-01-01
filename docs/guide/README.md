# The guide

What each part of Read is for and how to use it. The question mark beside a title in the app opens its page here, in the person's language and without a network; the website shows the same pages at [read.open-todo.app/docs/guide](https://read.open-todo.app/docs/guide/).

- [Your five](five.md)
- [Front pages](fronts.md)
- [Deciding what to read](deciding.md)
- [Podcasts](listen.md)
- [The time you have](time.md)
- [Explore](explore.md)
- [Library](library.md)
- [Memory](memory.md)
- [Galaxy](galaxy.md)
- [Atlas](atlas.md)
- [Collections](collections.md)
- [Tables](tables.md)
- [Watchers](watchers.md)
- [Sources](sources.md)
- [Newsletters](newsletters.md)
- [Rules](rules.md)
- [Search by meaning](search.md)
- [The AI](ai.md)
- [Connected apps](agents.md)
- [Other RSS apps](apps.md)
- [OpenTodo](opentodo.md)
- [Other services](services.md)
- [Statistics](statistics.md)
- [Themes](themes.md)
- [Read on your phone](phone.md)
- [Your account](account.md)

## Writing a page

- English here, Italian in [`it/`](it/), with the same name and the same number of headings, lists and links. `npm test` checks it, and that this list, the files and the app name the same pages.
- The first line is the title. The first paragraph says what the thing is for, with an example a person would recognise.
- Then how to use it, in the words the app shows, in **bold**. No screenshots: they age, and the app is beside the page.
- Paragraphs, `##` headings, lists, bold, code and links to other pages. A list item is one line. Nothing else is drawn in the app.
- The website copies the English pages with `npm run guide:sync` in [its repository](https://github.com/OpenTodoApp/OpenTodoReadWebsite).
