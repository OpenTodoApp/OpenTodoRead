import { useEffect, useRef, type ComponentProps, type MouseEvent } from 'react'
import { Prose } from '../memory/Prose'
import { paragraphAt, paragraphOf } from './usePlace'

type Props = ComponentProps<typeof Prose> & {
  /** Its paragraphs say when they are said, and the sound or the video is the one they are of. */
  said: boolean
  /** The second being said, or the place in the text when a voice reads it. */
  at?: number
  place?: number
  paused: boolean
  /** Pressing a paragraph does something. */
  live: boolean
  /** A press that is only a press, and the paragraph with a time it is on. */
  onPress: (p: HTMLElement | null, on: HTMLElement, box: HTMLElement) => void
}

/** A text that follows what says it: the paragraph being said stands out and stays in view, as long as the person keeps
 * it there. */
export function FollowedText({ said, at, place, paused, live, onPress, ...prose }: Props) {
  const box = useRef<HTMLDivElement>(null)
  const selecting = useRef(false)
  const last = useRef<HTMLElement | null>(null)
  const wasPaused = useRef(false)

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
    onPress(on.closest<HTMLElement>('[data-at]'), on, box.current!)
  }

  return (
    <div
      ref={box}
      data-said={live || undefined}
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
