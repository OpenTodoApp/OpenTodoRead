## Why

With thousands of articles, collections are the order a person gives to what they read, and until now they could only be made by filing
something, and never changed: no other name, no order, no way to join two or to delete one. pixari asked on 2027-01-01 for more in organising
and managing articles.

## What Changes

- Collections are made, renamed, nested, joined, coloured, ordered and deleted, and each of these is taken back with one press.
- A page with every collection, each with a cover made of what is in it.
- The same on the API, MCP (`change_collection`) and the CLI (`otr labels`).

Out of scope: collections that fill themselves from a search, which pages of the day on a subject will do; covers chosen by hand.

## Impact

- `internal/store/shape.go`, `internal/server/shape.go`, `web/src/collections/`. Migration 70 adds the table `collections`, with only the place and the
  colour of a name: what is filed stays where it is.
