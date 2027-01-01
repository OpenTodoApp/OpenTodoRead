import { useEffect, useState, type RefObject } from 'react'
import type { Words } from '../i18n/words'
import { chapterNow, goToChapter, inSight, leftOf, type Chapter } from './contents'

/** The narrowest margin that holds the outline, and the air it keeps from the text and from the edge. */
const NARROWEST = 168
const AIR = 40
const WIDEST = 232
/** In a very wide window it stays by the text, not at the edge of the screen. */
const NEAR = 96

/** How wide it is, and how far from the edge. */
export type Margin = { width: number; from: number }

/** What the margin before a text leaves the outline, nothing where it has no room: the other one is of the person's notes. */
export function useMargin(text: RefObject<HTMLElement | null>, on: boolean): Margin | undefined {
  const [margin, setMargin] = useState<Margin>()
  useEffect(() => {
    const box = text.current
    const pane = box?.closest('article')
    if (!on || !box || !pane || typeof ResizeObserver === 'undefined') return
    const watch = new ResizeObserver(() => {
      const [a, b] = [pane.getBoundingClientRect(), box.getBoundingClientRect()]
      const room = (getComputedStyle(box).direction === 'rtl' ? a.right - b.right : b.left - a.left) - 2 * AIR
      const width = Math.min(WIDEST, Math.floor(room))
      const from = AIR + Math.max(0, Math.floor(room) + AIR - width - NEAR)
      setMargin((was) =>
        room < NARROWEST ? undefined : was?.width === width && was.from === from ? was : { width, from },
      )
    })
    watch.observe(pane)
    watch.observe(box)
    return () => watch.disconnect()
  }, [text, on])
  return on ? margin : undefined
}

/** The contents of a long text in its margin, as long as there is room: the chapters, with the parts of the one being
 * read, and what is left to read. */
export function Outline({
  words,
  chapters,
  text,
  minutes,
  margin,
  end,
  onPick,
}: {
  words: Words
  chapters: Chapter[]
  text: RefObject<HTMLElement | null>
  minutes: number
  margin: Margin
  /** In the right margin, for a text read from right to left. */
  end: boolean
  onPick: (c: Chapter) => void
}) {
  const [at, setAt] = useState({ now: -1, left: minutes })
  useEffect(() => {
    let frame = 0
    const look = () => {
      frame = 0
      const now = chapterNow(text.current, chapters)
      const left = leftOf(text.current, minutes)
      setAt((was) => (was.now === now && was.left === left ? was : { now, left }))
    }
    const moved = () => (frame ||= requestAnimationFrame(look))
    moved()
    document.addEventListener('scroll', moved, { capture: true, passive: true })
    return () => {
      cancelAnimationFrame(frame)
      document.removeEventListener('scroll', moved, { capture: true })
    }
  }, [text, chapters, minutes])
  return (
    <div className={`sticky top-12 z-raised h-0 ${end ? 'self-end' : 'self-start'}`}>
      <nav
        aria-label={words.contents}
        style={{ width: margin.width, [end ? 'marginRight' : 'marginLeft']: margin.from }}
        className="outline-in flex max-h-[calc(100dvh-8rem-var(--player-room,0px))] flex-col pt-7"
      >
        <ol className="-mx-2 min-h-0 overflow-y-auto overscroll-contain [scrollbar-width:none]">
          {inSight(chapters, at.now).map((i) => {
            const c = chapters[i]
            const on = i === at.now
            return (
              <li key={i}>
                <button
                  ref={on ? intoView : undefined}
                  type="button"
                  dir="auto"
                  aria-current={on ? 'location' : undefined}
                  onClick={() => {
                    onPick(c)
                    goToChapter(text.current, c)
                  }}
                  style={{ paddingInlineStart: `${0.5 + c.depth * 0.75}rem` }}
                  className={`block w-full cursor-pointer rounded-control py-1 pe-2 text-start text-meta leading-snug transition-colors duration-(--duration-ui) hover:text-strong focus-visible:-outline-offset-2 ${on ? 'font-medium text-strong' : 'text-muted'}`}
                >
                  <span className="line-clamp-2 wrap-anywhere">{c.name}</span>
                </button>
              </li>
            )
          })}
        </ol>
        {at.left > 0 && (
          <p className={`mt-4 text-hint text-muted tabular-nums ${end ? 'text-right' : ''}`}>
            {words.minutesLeft(at.left)}
          </p>
        )}
      </nav>
    </div>
  )
}

/** The chapter being read stays in the part of a long list that shows; the page does not move for it. */
function intoView(el: HTMLElement | null) {
  const list = el?.closest('ol')
  if (!el || !list) return
  const [a, b] = [list.getBoundingClientRect(), el.getBoundingClientRect()]
  if (b.top < a.top || b.bottom > a.bottom) list.scrollTop += b.top - a.top - a.height / 3
}
