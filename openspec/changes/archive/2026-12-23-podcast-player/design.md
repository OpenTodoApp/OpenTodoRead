## Decisions

- **One sound element outside every page** (`web/src/player/player.ts`), made when the person signs in and let go of when
  they sign out. Screens read it with `useShown` and ask it for things; it alone tells the server where the person is,
  so the bar and the episode's page cannot disagree. No state library: a few functions and `useSyncExternalStore`.
- **The room of the bar is one custom property**, `--player-room`, on what holds the app. What lies at the foot of the
  window adds it, and is as before when there is no player.
- **A finished episode leaves the player.** Playing the next one by itself would decide for the person what to hear.
- **What comes back.** The last episode heard, within 7 days, unless the player was closed on this device after it. An
  older one would be a reminder nobody asked for; it stays in `otr listen` and in its list.
- **Another device.** Coming back to the app while the player is still takes the server's place. A place that could not
  be sent, without a network, is sent again first, and never replaced by an older one.
- **Opening does not mark an episode read**, unlike an article: its page is where one listens, not what one reads.
- **The speed is of the device**, like the columns: headphones on a walk and speakers at a desk are heard differently.
- **The demo has no player**, as it has no sound.
- **Not covered:** Android's WebView shows no controls on the lock screen for a page; Read's Android app would need
  native code for it. In a phone's browser, and in the app installed from it, the browser shows them.
