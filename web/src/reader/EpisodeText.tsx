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
  /** Where that video is, once it was pressed, and whether it has begun to play: YouTube stops and goes on by itself, so
   * only the first time counts as pressing play. */
  video?: { at: number; begun: boolean }
}

/** The text of an article. Of an episode it may be what is said, each paragraph with its time (data-at, in seconds):
 * pressing one plays from there, and while the episode plays the paragraph being said stands out and stays in view, as
 * long as the person keeps it there. Those of a video do the same with its player, and an article the device's voice is
 * saying does by its places. */
export function EpisodeText({ item, onSecond, video, ...prose }: Props) {
  const player = usePlayer()
  const { now, plays } = useShown(player)
  const box = useRef<HTMLDivElement>(null)
  const selecting = useRef(false)
  const last = useRef<HTMLElement | null>(null)
  const mine = now?.item.id === item.id ? now : undefined
  const at = video ? video.at : mine?.at
  const paused = video ? !video.begun : mine?.state === 'paused'
  const playing = mine?.state === 'playing' || mine?.state === 'loading'
  const wasPaused = useRef(false)
  const said = item.page === 'said' && (item.video ? !!video : plays.episodes)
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
    if (!next) return
    const over = document.querySelector<HTMLElement>('[data-over]')?.offsetHeight ?? 0
    next.style.scrollMarginTop = over ? `${over + 16}px` : ''
    // Its first line may be under the video.
    if (inView(next, 0.55, over) && (!over || next.getBoundingClientRect().top >= over)) return
    // Pressing play goes where the sound is. After it, who scrolled away to read something else is left there.
    if (started || (before && inView(before, 0.9, over))) next.scrollIntoView({ block: 'start', behavior: pace() })
  }, [said, at, place, paused, prose.html])

  function press(e: MouseEvent) {
    const on = e.target as HTMLElement
    // A press that ends a selection, or is on a link, a highlight or the bar of the selection, is not for the player.
    if (selecting.current || on.closest('a, mark, [data-beside]') || !window.getSelection()?.isCollapsed) return
    const p = on.closest<HTMLElement>('[data-at]')
    if (onSecond && p) onSecond(Number(p.dataset.at))
    else if (!player || item.video) return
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
 * anywhere one could still see it. What a video covers at the top is not of the window. */
function inView(el: HTMLElement, part: number, over: number): boolean {
  const { top, bottom } = el.getBoundingClientRect()
  return bottom > Math.max(48, over) && top < over + (window.innerHeight - over) * part
}

const pace = (): ScrollBehavior => (window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth')
