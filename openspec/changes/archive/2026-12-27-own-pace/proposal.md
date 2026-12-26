# Read at one's own pace

## Why

Issue 170: a person who wants to go through their lists by themselves is stopped every five articles, and asked again and again whether
what they skip should become a rule. Saying no to one proposal does not stop the next.

## What Changes

- Two switches in Settings › Appearance, under Lists, both on: "Stop every five articles" and "Suggest rules from what I skip".
- The same on the API (`fiveAtATime`, `suggestions` in `/api/v1/appearance`), over MCP and with `otr theme`.

## Out of scope

A reading mode without Today, another page to start from, and stories kept apart. No new route, dependency or step when updating.
