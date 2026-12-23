import { createContext, useContext, useSyncExternalStore } from 'react'
import type { Player, Shown } from './player'

/** The app's player; null outside the app, as in a story. */
export const PlayerContext = createContext<Player | null>(null)

export const usePlayer = () => useContext(PlayerContext)

const nothing: Shown = { now: null, speed: 1, plays: { episodes: false, articles: false } }

/** What the player shows, as it changes. */
export function useShown(player: Player | null): Shown {
  return useSyncExternalStore(player?.watch ?? never, player?.shown ?? (() => nothing))
}
const never = () => () => {}
