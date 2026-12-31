## Why

Who comes back after a week finds the five of the last three days and a wall of everything else. What mattered on the
second day is lost among hundreds, and the only ways out are to scroll or to mark all as read without looking. pixari asked
on 2026-12-31 for a round of improvements; this is the first of the ten ideas of 2026-12-28. It is REA-219 in Factory.

## What Changes

- After more than three days away, Today welcomes the person back with five chosen from all of them.
- At its end, one button skips the rest of those days, with an undo.
- A switch in Settings › Appearance turns it off. The API, MCP and `otr` do the same, and take a number of days.

Out of scope: a written digest, a new page, a count of what waits, notifications that call a person back.

## Impact

- `internal/server/away.go`, the candidates of the five, `TodayPage`. One route, one MCP tool. No migration: the period is
  one setting.
