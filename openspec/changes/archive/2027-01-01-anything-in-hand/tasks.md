## 1. From any address

- [x] 1.1 `feed.InHand`, `feed.Closed`, the videos and the platforms (`go test ./internal/feed`)
- [x] 1.2 Feeds of comments last, the feed of that part of the site first, a feed that does not answer now (`go test ./internal/fetch`)
- [x] 1.3 The 109 addresses of `testdata/inhand.tsv` measured before and after on real sites

## 2. Many at once

- [x] 2.1 `POST /api/v1/sources/look` and `/many`, with their tests, OpenAPI, MCP tools and `otr`
- [x] 2.2 Add a source and the first screen take a list, a text or a file; stories; looked at on phone and desktop, light and dark

- [x] 2.3 Selections to start from: `GET /api/v1/sources/starters`, MCP, `otr starters`, the first screen and Add a source

## 3. Told

- [x] 3.1 The guide in two languages, the threat model, the changelog
