# Design

## Shared, like the articles

Entities belong to articles, and articles are fetched once for everyone; so are entities. What a person sees is
limited by what they follow, as for articles.

## Cost

Tagging is off until the owner turns it on, since it spends the owner's money with no one asking. A pass reads only
articles of the last three days, ten in one request with little thinking, at most 200 per pass; each article is read
once, found or not, so an article the model cannot read does not cost again. A provider that fails leaves the batch
for the next pass.

## Fetched text stays data

Articles go inside `<material>`, escaped, as for questions. The answer is JSON; a person, organisation or place is
kept only when its name is written in the article's title or text (without case or accents), and every name has 2 to
60 characters. A topic need not be written in the article (it is a general word, in the article's language).

## Without a model

Nothing changes: no entity, no "Talked about". Embeddings, which work without a paid key, come next.
