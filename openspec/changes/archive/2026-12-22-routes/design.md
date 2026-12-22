## Decisions

- **One list of steps.** A step is a kept article or a thought of the person's. What they think now is the last thought,
  so changing one's mind is adding one, and nothing is overwritten. No separate table of answers to keep in line.
- **Order is the person's.** A new step goes to the end; `place` says how many come before it, so moving one is one
  request, and undoing a removal is adding it again in its place.
- **Ways on.** One list from near to far over the whole memory, so that one control (how far to go) chooses in it. The
  closest put together what the memory finds for the route's words and what is close to the articles in it, with the
  thresholds of related kept things; the rest follow by how close they are to the last three articles. The list is a
  sample (100 at most), dense at the start, so the answer is small whatever the size of the memory.
- **Forgetting** a kept article takes its step away; the thoughts stay.

## Screens

- **A page, not a part of the memory's.** `/routes` and `/routes/ID` are addresses like the sources' page, so Back works
  and a route can be linked. On a phone the tab bar leaves a route's page to its card.
- **What the person does shows at once** and is sent in the order it was done; what the server refuses is read again
  from it. A step taken out is added again in its place when the person regrets it. A route has no such way back, so the
  server is told to remove it only when the six seconds are over; closing the browser before that keeps it.
- **One slider over a list.** The app asks for 60 ways on, which the server spreads over the whole memory, dense at the
  start; moving the slider asks nothing.
- **Folding** a long route and the short walk share one rule for what counts (`counts` in `web/src/routes/line.ts`).
- **No confirmation, no form.** Every change is in place; the thought and the title are saved on leaving them.
