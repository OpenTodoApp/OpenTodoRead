# Statistics

The Statistics page (`/statistics`), `otr stats`, `GET /api/v1/stats` ([api.md](api.md)) and the MCP tool `reading_stats`
tell the same numbers: what arrived, what you opened and what you kept, over 7, 30 or 365 days or all, and what stands
out in them. How the server itself is doing is in [observability.md](observability.md).

## What is counted

Everything is counted on your server and stays there. Read keeps one number per hour for each kind of thing, never a
title, a search or a question.

| | |
| --- | --- |
| Arrived | New articles, by source. What a source had published more than 48 hours before Read first saw it is its archive, and is not counted. |
| Opened | Articles opened, once each, with about how long they take to read. Skipping or marking as read is not opening. |
| Kept | What is in your memory, by when you kept it. Something you remove is not counted any more. |
| Searches and questions | How many, and from where: the app, the API, the command line, agents. |
| AI | Requests and tokens, as the model counted them. Vectors made by an external search model are not included. |
| Server | Sources fetched, how many fetches failed, and the size of the database once a day. |

The numbers begin when you update to the version that has them. What the articles still there tell of the days before
is counted too.

## What the AI costs

Read does not look prices up. Write what a million tokens cost, in and out, on the page ("Write the prices") or with
`otr stats -prices MODEL=IN:OUT`, in whatever currency you pay.
