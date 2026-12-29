## Why

pixari, 2026-12-29: do everything that makes Read beautiful, modern and careful in its details, without asking first. Walked on
a phone and a computer, the app had two looks: Today, the library and the article in white with a serif, the lists, the sources,
the statistics on grey with bold sans titles. A thin day left Today almost empty, a paused episode lay over the article on a phone,
the sources began with boxes at zero, and the library cut its fifth part off.

## What Changes

- One look: a light page, serif titles, hairlines between rows, every title at the same place, the menu at the end of the first line.
- Today goes on with what waits under To read on a day with fewer than five, begins with its end once all is read, and skips a
  sponsor's words. `waiting` is in the API, MCP and `otr today`.
- The space between the lines and the typeface of an article: the device's own, Literata, Inter, Atkinson Hyperlegible.
- A paused episode leaves while one reads on a phone. The sources name only groups that have something in them. The library shows
  three parts on a phone.

## Impact

- `web/src/index.css` and the screens; `internal/server/today.go`; `cmd/otr`; the guide.
- New files: Literata and Atkinson Hyperlegible Next (SIL OFL 1.1), 384 kB in all, served by Read and loaded only when chosen.
- Left out: turning pages in place of scrolling; one row for what is kept in the library and in its categories.
