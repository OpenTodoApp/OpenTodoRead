## Decisions

- **The voice looks like a sound element** to the player, so everything around it (bar, lock, speed, place) is the same
  code. Its seconds are a guess: 15 characters each at speed 1.
- **One sentence at a time**, cut under 180 characters: some browsers stop a longer one, pausing one is broken on Android, and a
  sentence is what a person wants to hear again after a pause.
- **Only `localService` voices.** Chrome and Edge also offer voices that send the text to their maker; those are never shown.
- **The language is found on the device** from letters and small words, as feeds rarely say it.
- **Apps.** An Android web view has no speech (reported; not tried on a phone): the headphones are not shown there. iPhone web views
  have it. A phone may silence it when the screen locks; on coming back the player shows it paused.
- **On the screen**, at 390 and 1280 px: headphones among the article's actions; the episode's player under the title while the article is in it;
  the episode's mark on the paragraph being said.
