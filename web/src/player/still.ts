import type { Now, Player } from './player'

/** A player that shows one thing and plays nothing: for stories and tests. */
export function still(now: Now | null, over: Partial<Player> = {}): Player {
  const shown = { now, speed: 1.2 }
  const nothing = () => {}
  return {
    shown: () => shown,
    watch: () => nothing,
    onHeard: () => nothing,
    play: nothing,
    pause: nothing,
    seek: nothing,
    setSpeed: nothing,
    close: nothing,
    tell: nothing,
    resume: nothing,
    end: nothing,
    ...over,
  }
}
