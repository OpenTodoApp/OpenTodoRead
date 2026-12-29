import type { Now, Player } from './player'

/** A player that shows one thing and plays nothing: for stories and tests. */
export function still(now: Now | null, over: Partial<Player> = {}): Player {
  const shown = { now, speed: 1.2, plays: { episodes: true, articles: true } }
  const nothing = () => {}
  return {
    shown: () => shown,
    watch: () => nothing,
    onHeard: () => nothing,
    onOver: () => nothing,
    play: nothing,
    say: nothing,
    text: nothing,
    readTo: nothing,
    setVoice: nothing,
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
