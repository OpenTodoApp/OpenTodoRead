## Why

Sources were fetched every 30 minutes and nobody could change it. pixari: "ho capito che le fonti vengono aggiornate
ma non dovrei poter decidere ogni tanto?"

## What Changes

- A person chooses how often their sources are fetched (15 minutes to once a day), and can choose differently for one
  source. A source is fetched as often as the follower who wants it most often.
- "Fetch all now" asks for every followed source in the next pass, except those fetched in the last minute.
- The sources list shows the next fetch and a source's own interval.
- Routes: `GET/PUT /api/v1/fetching`, `PUT /api/v1/sources/{id}/every` (closed on the demo), `POST /api/v1/sources/refresh`.
- Migration 10: `users.fetch_every`, `subscriptions.every`.
