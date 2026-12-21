## 1. Fetching

- [x] 1.1 Permanent redirects remembered (`TestAFeedThatMovedForGoodIsAskedAtItsNewAddress`, `TestMovedAndRetryAfter`)
- [x] 1.2 410 and `Retry-After` (`TestGoneAndRetryAfter`)
- [x] 1.3 Random spread (`TestRandomSpread`); a stopped fetch and a fetch in progress
  (`TestAStoppedFetchIsNotAFailureAndOneSourceIsFetchedOnceAtATime`)
- [x] 1.4 JSON Feed numeric ids (`TestJSONFeedNumericIDs`)
- [x] 1.5 Teredo and IPv4-compatible addresses refused (`TestPublic`); threat model updated
