## 1. Server

- [x] 1.1 `GET /api/v1/offline` with versions, limits and order (`TestOffline`)
- [x] 1.2 What is put off is read whole ahead; sources read whole go 30 days back (`TestOffline`, `TestPagesAreReadAhead`)
- [x] 1.3 The demo says why an article is cut (`TestTheDemoSaysWhyAnArticleIsCut`) and has two sources with whole articles

## 2. App

- [x] 2.1 The copy: what is new, images, limits, letting go, signing out (`web/src/offline/copy.test.ts`)
- [x] 2.2 Articles read without a network are told to the server later (`web/src/offline/copy.test.ts`)
- [x] 2.3 The row in the settings, with stories; looked at at 390 and 1280 px, light and dark
- [x] 2.4 Tried in a browser with the network off: a source, the memory and the five open whole, with images

## 3. Words

- [x] 3.1 Guide in English and Italian, changelog, threat model, OpenAPI
