import { useEffect, useState } from 'react'
import type { Item } from '../api'
import type { Words } from '../i18n/words'
import { Key, left, Line, PlayKey, Speed, Voices } from '../player/Controls'
import { ahead, back } from '../player/player'
import { usePlayer, useShown } from '../player/usePlayer'
import { Problem } from '../ui'
import { clock, isEpisode } from './episodes'

/** The whole player on an episode's own page: it moves the one of the app when this episode is in it, and puts it there
 * from the first press, from where the person stopped. An article has it while it is being said, with the choice of the
 * voice. No episode plays on the demo. */
export function Episode({ words, item }: { words: Words; item: Item }) {
  const player = usePlayer()
  const [box, here] = useInView()
  const { now, speed, plays } = useShown(player)
  const mine = now?.item.id === item.id ? now : undefined
  const episode = isEpisode(item)
  if (!player || (episode ? !plays.episodes : !mine)) return null
  const { state, at, length } = mine ?? {
    state: 'paused' as const,
    at: item.position ?? 0,
    length: item.duration ?? 0,
  }
  const to = (second: number) => (mine ? player.seek(second) : player.play(item, Math.max(0, second)))
  return (
    <section
      ref={box}
      data-episode-here={(mine && here) || undefined}
      aria-label={episode ? words.episode : words.player}
      className="mt-8 flex flex-col gap-3 rounded-card bg-sunken p-5"
    >
      <div className="flex flex-col gap-1">
        <Line words={words} at={at} length={length} className="w-full" onSeek={to} />
        <p className="flex justify-between text-meta text-muted tabular-nums">
          <span>{clock(at)}</span>
          <span>{left(at, length)}</span>
        </p>
      </div>
      <div className="grid grid-cols-[1fr_auto_1fr] items-center">
        {mine?.voice && <Voices words={words} voice={mine.voice} onVoice={player.setVoice} />}
        <div className="col-start-2 flex items-center gap-3">
          <Key label={words.skipBack(back)} onClick={() => to(at - back)}>
            −{back}
          </Key>
          <PlayKey big words={words} state={state} onPlay={() => player.play(item)} onPause={() => player.pause()} />
          <Key label={words.skipAhead(ahead)} onClick={() => to(at + ahead)}>
            +{ahead}
          </Key>
        </div>
        <span className="-me-4 justify-self-end">
          <Speed words={words} speed={speed} onSpeed={(s) => player.setSpeed(s)} />
        </span>
      </div>
      <Problem>{state === 'failed' && (episode ? words.noSound : words.noVoice)}</Problem>
    </section>
  )
}

/** Whether most of an element is in the window. */
function useInView(): [(el: HTMLElement | null) => void, boolean] {
  const [el, setEl] = useState<HTMLElement | null>(null)
  const [here, setHere] = useState(false)
  useEffect(() => {
    if (!el || typeof IntersectionObserver !== 'function') return
    const o = new IntersectionObserver(([e]) => setHere(e.isIntersecting), { threshold: 0.6 })
    o.observe(el)
    return () => o.disconnect()
  }, [el])
  return [setEl, here]
}
