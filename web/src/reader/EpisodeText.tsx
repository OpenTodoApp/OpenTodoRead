import { useEffect, useRef, type ComponentProps, type MouseEvent } from 'react'
import type { Item } from '../api'
import { Prose } from '../memory/Prose'
import { usePlayer, useShown } from '../player/usePlayer'
import { isEpisode } from './episodes'
import { paragraphAt, paragraphOf, placeOfElement } from './usePlace'

type Props = ComponentProps<typeof Prose> & {
  item: Item
  /** Plays the video of the article from a second of it. */
  onSecond?: (second: number) => void
}

/** The text of an article. Of an episode it may be what is said, each paragraph with its time (data-at, in seconds):
 * pressing one plays from there, and while the episode plays the paragraph being said stands out and stays in view, as
 * long as the person keeps it there. Those of a video play it from there too. An article the device's voice is saying does the same, by its places. */
export function EpisodeText({ item, onSecond, ...prose }: Props) {
  const player = usePlayer()
  const { now, plays } = useShown(player)
  const box = useRef<HTMLDivElement>(null)
  const selecting = useRef(false)
  const last = useRef<HTMLElement | null>(null)
  const mine = now?.item.id === item.id ? now : undefined
  const at = mine?.at
  const paused = mine?.state === 'paused'
  const playing = mine?.state === 'playing' || mine?.state === 'loading'
  const wasPaused = useRef(false)
  const said = item.page === 'said' && !item.video && plays.episodes
  // The places are those of the text being said: another text of the same article has others.
  const place = !isEpisode(item) && mine?.item.content === item.content ? mine?.place : undefined
  const follows = said || place !== undefined

  useEffect(() => {
    const before = last.current
    const next =
      place !== undefined && box.current
        ? paragraphOf(box.current, place)
        : said && at !== undefined
          ? paragraphAt(box.current, at)
          : null
    const started = wasPaused.current && !paused
    wasPaused.current = paused
    if (before === next && !started) return
    before?.removeAttribute('data-now')
    next?.setAttribute('data-now', '')
    last.current = next
    if (!next || inView(next, 0.55)) return
    // Pressing play goes where the sound is. After it, who scrolled away to read something else is left there.
    if (started || (before && inView(before, 0.9))) next.scrollIntoView({ block: 'start', behavior: pace() })
  }, [said, at, place, paused, prose.html])

  function press(e: MouseEvent) {
    const on = e.target as HTMLElement
    // A press that ends a selection, or is on a link, a highlight or the bar of the selection, is not for the player.
    if (selecting.current || on.closest('a, mark, [data-beside]') || !window.getSelection()?.isCollapsed) return
    const p = on.closest<HTMLElement>('[data-at]')
    if (onSecond && p) onSecond(Number(p.dataset.at))
    else if (!player) return
    else if (said && p) player.play(item, Number(p.dataset.at))
    // A press on an article that is not being said is only a press.
    else if (place !== undefined && playing) player.say(item, placeOfElement(box.current!, on))
  }

  return (
    <div
      ref={box}
      data-said={follows || (onSecond && item.page === 'said') || undefined}
      onPointerDownCapture={() => (selecting.current = !(window.getSelection()?.isCollapsed ?? true))}
      onClick={press}
    >
      <Prose {...prose} />
    </div>
  )
}

/** Whether an element starts in the upper part of the window: where one reads, above what is fixed at its foot, or
 * anywhere one could still see it. */
function inView(el: HTMLElement, part: number): boolean {
  const { top, bottom } = el.getBoundingClientRect()
  return bottom > 48 && top < window.innerHeight * part
}

const pace = (): ScrollBehavior => (window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth')
