import { useEffect, useLayoutEffect, useRef, useState, type MouseEvent, type ReactNode, type WheelEvent } from 'react'
import type { Words } from '../i18n/words'
import { TYPING } from '../keys/press'
import { useKeyOf, useKeys, useShortcuts } from '../keys/useKeys'
import { Button, Icon } from '../ui'
import { firstOnScreen, LAY, leftOf, screenAt, type Point } from './places'
import { textScale, useTextLook, type TextWidth } from './textLook'

/** The widest a page's lines get, in rem: the column of a text that scrolls, without the air at its sides. */
const LINES: Record<TextWidth, number> = { narrow: 26, default: 34, wide: 50 }
/** The narrowest a page can be, at the usual size, for two to stand side by side, and the air between them. */
const TWO = 24
const GUTTER = { phone: 2.5, computer: 4 }
/** How far a wheel goes for one page, and how long it then rests: a trackpad goes on by itself for a while. */
const WHEEL = 40
const REST = 400
/** What a tap is for already. */
const PRESSED =
  'a, button, input, textarea, select, label, summary, mark, video, audio, iframe, [data-beside], [data-said]'

/** What the keys of a text that scrolls do to its pages, and what has a use of its own for them. */
const SCROLL: Partial<Record<string, number>> = {
  ArrowDown: 1,
  ArrowUp: -1,
  PageDown: 1,
  PageUp: -1,
  Home: -Infinity,
  End: Infinity,
}
const OWN = '[role=menu], [role=radiogroup], [role=slider], [role=separator], video, audio'

export type Turned = { read: number; on: boolean }

/** What it holds, a page at a time as in a book: two side by side where there is room. A finger swipes them, or taps
 * at the sides; keys, the wheel and the two arrows at the foot turn them too. The place stays when the size of the text
 * or of the window changes. */
export function Pages({
  words,
  children,
  onTurn,
  onPast,
}: {
  words: Words
  children: ReactNode
  /** How much has gone by, 0 to 100, and whether the person reads on rather than looking for a tool. */
  onTurn?: (at: Turned) => void
  /** The key for the next page was pressed on the last. */
  onPast?: () => void
}) {
  const look = useTextLook()
  const [{ at, all }, setShown] = useState({ at: 0, all: 1 })
  /** How many pages are on a screen, and in all. */
  const [{ side, count }, setPages] = useState({ side: 1, count: 1 })
  const room = useRef<HTMLDivElement>(null)
  const view = useRef<HTMLDivElement>(null)
  const flow = useRef<HTMLDivElement>(null)
  const end = useRef<HTMLSpanElement>(null)
  const rail = useRef<HTMLDivElement>(null)
  const now = useRef({ at: 0, all: 1, on: false })
  /** The first words on the screen, to find them again once everything moved. */
  const held = useRef<Point | null>(null)
  /** Where the page is going: another press goes on from there. */
  const going = useRef<number | undefined>(undefined)
  /** How wide a screen was the last time. */
  const was = useRef(0)
  /** Where it stood once laid out: until the person turns a page the words held are the same, or each change of the window
   * would go back a little. */
  const laid = useRef<number>(undefined)
  const told = useRef(onTurn)
  useEffect(() => {
    told.current = onTurn
  })

  const tell = (next: { at: number; all: number; on: boolean }) => {
    const was = now.current
    now.current = next
    if (was.at !== next.at || was.all !== next.all) setShown({ at: next.at, all: next.all })
    if (was.at !== next.at || was.all !== next.all || was.on !== next.on)
      told.current?.({ read: next.all > 1 ? Math.round((next.at / (next.all - 1)) * 100) : 0, on: next.on })
  }

  const lay = useRef(() => {})
  useLayoutEffect(() => {
    lay.current = () => {
      const [r, v, f] = [room.current, view.current, flow.current]
      if (!r?.clientWidth || !v || !f || !end.current || !rail.current) return
      // Who was just brought to a page, or is turning to one, goes there: the words held are of the one before.
      const at = going.current ?? (was.current ? Math.round(v.scrollLeft / was.current) : 0)
      const rem = parseFloat(getComputedStyle(document.documentElement).fontSize) || 16
      const gutter = (window.matchMedia?.('(min-width: 1024px)').matches ? GUTTER.computer : GUTTER.phone) * rem
      const most = LINES[look.width] * rem
      const two = look.width !== 'wide' && r.clientWidth / 2 - gutter >= TWO * rem * textScale[look.size]
      const count = two ? 2 : 1
      const width = Math.floor(Math.min(r.clientWidth, count * (most + gutter)) / count) * count
      const gap = Math.max(gutter, width / count - most)
      v.style.width = `${width}px`
      was.current = width
      Object.assign(f.style, {
        width: `${width}px`,
        columnCount: String(count),
        columnGap: `${gap}px`,
        paddingInline: `${gap / 2}px`,
      })
      f.style.setProperty('--page-height', `${v.clientHeight - parseFloat(getComputedStyle(f).paddingTop || '0')}px`)
      // Its own room does not count, or the pages could never become fewer.
      rail.current.style.width = '0'
      const screens = screenAt(v, end.current.getBoundingClientRect().left) + 1
      rail.current.style.width = `${screens * width}px`
      const last = end.current.getBoundingClientRect().left - v.getBoundingClientRect().left + v.scrollLeft
      const pages = Math.max(1, Math.floor((last + 1) / (width / count)) + 1)
      setPages((p) => (p.side === count && p.count === pages ? p : { side: count, count: pages }))
      // The stops are there before the page is turned to: without them it would go back to the first.
      if (rail.current.childElementCount !== screens)
        rail.current.replaceChildren(
          ...Array.from({ length: screens }, () => {
            const stop = document.createElement('span')
            stop.className = 'flex-1 snap-start'
            return stop
          }),
        )
      if (at !== now.current.at || !held.current?.node.isConnected) held.current = null
      const point = held.current
      const left = point && leftOf(point.node, point.offset)
      const to = typeof left === 'number' ? screenAt(v, left) : at
      v.scrollTo?.({ left: Math.min(to, screens - 1) * width, behavior: 'instant' })
      laid.current = v.scrollLeft
      const here = Math.min(Math.round(v.scrollLeft / width), screens - 1)
      tell({ at: here, all: screens, on: now.current.on && here > 0 && here < screens - 1 })
    }
    lay.current()
    const v = view.current!
    const asked = (e: Event) => {
      lay.current()
      const { detail } = e as CustomEvent<Point | undefined>
      if (!detail) return
      held.current = detail
      lay.current()
    }
    v.addEventListener(LAY, asked)
    return () => v.removeEventListener(LAY, asked)
  }, [look])

  // Everything that can move the words: the window, a picture that arrives, a part that opens, a text that changes.
  useEffect(() => {
    let frame = 0
    const again = () => {
      cancelAnimationFrame(frame)
      frame = requestAnimationFrame(() => lay.current())
    }
    // Who opens a part of the page looks at it: it stays in view, and the words after it are the ones that move.
    const opened = () => {
      held.current = null
      again()
    }
    const f = flow.current!
    const size = typeof ResizeObserver === 'undefined' ? undefined : new ResizeObserver(again)
    size?.observe(room.current!)
    const change = new MutationObserver(again)
    change.observe(f, { childList: true, subtree: true, characterData: true })
    f.addEventListener('load', again, true)
    f.addEventListener('toggle', opened, true)
    document.fonts?.addEventListener('loadingdone', again)
    return () => {
      cancelAnimationFrame(frame)
      size?.disconnect()
      change.disconnect()
      f.removeEventListener('load', again, true)
      f.removeEventListener('toggle', opened, true)
      document.fonts?.removeEventListener('loadingdone', again)
    }
  }, [])

  const still = useRef(0)
  useEffect(() => () => clearTimeout(still.current), [])
  function scrolled() {
    const v = view.current!
    const here = Math.min(Math.round(v.scrollLeft / (v.clientWidth || 1)), now.current.all - 1)
    const was = now.current
    // The tools leave as one reads on, and are there at the start and at the end.
    if (here !== was.at) {
      held.current = null
      tell({ ...was, at: here, on: here > was.at && here < was.all - 1 })
    }
    clearTimeout(still.current)
    still.current = window.setTimeout(() => {
      going.current = undefined
      if (v.scrollLeft === laid.current && held.current?.node.isConnected) return
      laid.current = undefined
      const text = v.querySelector('.article')
      held.current = text && firstOnScreen(v, text)
    }, 150)
  }

  function turn(by: number) {
    const v = view.current!
    const to = Math.max(0, Math.min(now.current.all - 1, (going.current ?? now.current.at) + by))
    going.current = to
    const calm = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
    v.scrollTo?.({ left: to * v.clientWidth, behavior: calm ? 'instant' : 'smooth' })
  }
  useKeys('article', {
    pageNext: (e) => (onPast && !e.repeat && now.current.at === now.current.all - 1 ? onPast() : turn(1)),
    pageBack: () => turn(-1),
  })
  // The keys that scroll a text turn its pages, unless the person gave them something else to do.
  const shortcuts = useShortcuts()
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const by = SCROLL[e.key]
      if (!by || e.defaultPrevented || e.ctrlKey || e.altKey || e.metaKey || e.shiftKey) return
      if ((e.target as Element).closest?.(`${TYPING}, ${OWN}`) || document.querySelector('dialog[open]')) return
      const sign = { ArrowDown: '↓', ArrowUp: '↑' }[e.key] ?? e.key
      if (shortcuts.some((s) => s.section === 'article' && s.keys.includes(sign))) return
      e.preventDefault()
      turn(by)
    }
    addEventListener('keydown', onKey)
    return () => removeEventListener('keydown', onKey)
  }, [shortcuts])

  const wheel = useRef({ far: 0, since: 0 })
  function rolled(e: WheelEvent) {
    // Sideways the pages scroll by themselves, and what scrolls inside a page has its own wheel.
    if (e.ctrlKey || Math.abs(e.deltaX) >= Math.abs(e.deltaY) || scrolls(e.target as Element, view.current!, e.deltaY))
      return
    const w = wheel.current
    if (e.timeStamp - w.since < REST) return
    w.far = Math.sign(w.far) === Math.sign(e.deltaY) ? w.far + e.deltaY : e.deltaY
    if (Math.abs(w.far) < WHEEL) return
    turn(Math.sign(w.far))
    wheel.current = { far: 0, since: e.timeStamp }
  }

  /** A finger that only taps: at the sides it turns the page, in the middle it brings the tools or sends them away. */
  const touch = useRef(false)
  function tapped(e: MouseEvent) {
    if (!touch.current || e.defaultPrevented || (e.target as Element).closest(PRESSED)) return
    const { left, width } = room.current!.getBoundingClientRect()
    const x = (e.clientX - left) / width
    if (x > 0.7) turn(1)
    else if (x < 0.3) turn(-1)
    else tell({ ...now.current, on: !now.current.on })
  }

  const first = at * side + 1
  const nextKey = useKeyOf('pageNext')
  const backKey = useKeyOf('pageBack')
  return (
    <>
      <div
        ref={room}
        className="relative min-h-0 flex-1"
        onWheel={rolled}
        onPointerDown={(e) => (touch.current = e.pointerType === 'touch' && !!window.getSelection()?.isCollapsed)}
        onClick={tapped}
      >
        <div
          ref={view}
          data-pages
          onScroll={scrolled}
          className="relative mx-auto h-full snap-x snap-mandatory touch-pan-x touch-pinch-zoom overflow-x-auto overflow-y-hidden overscroll-x-contain [scrollbar-width:none]"
        >
          <div ref={flow} className="pages h-full pt-2 lg:pt-4">
            {children}
            <span ref={end} aria-hidden="true" className="block" />
          </div>
          {/* As wide as all the screens, also when the last has one page of two, with a stop at each. */}
          <div ref={rail} aria-hidden="true" className="pointer-events-none absolute top-0 left-0 flex h-px" />
        </div>
        {/* A swipe from the edge of a phone goes back, as everywhere, and does not turn the page. */}
        <div aria-hidden="true" className="absolute inset-y-0 left-0 w-4 touch-pan-y lg:hidden" />
      </div>
      <div
        // A text on one page has nothing to turn; its room stays, so that nothing moves.
        className={`${all > 1 ? '' : 'invisible'} flex shrink-0 justify-center gap-2 text-meta text-muted tabular-nums max-lg:h-(--pages-foot,calc(6.25rem+env(safe-area-inset-bottom))) max-lg:pt-1 lg:items-center lg:h-12`}
      >
        <Button
          variant="ghost"
          size="sm"
          className="ui-btn--icon aria-disabled:cursor-default aria-disabled:opacity-40 max-lg:hidden"
          aria-label={words.pagePrevious}
          aria-keyshortcuts={backKey}
          aria-disabled={at === 0}
          onClick={() => turn(-1)}
        >
          <Icon name="chevron-left" />
        </Button>
        <span role="status" aria-label={words.filePage(first, count)} className="min-w-16 text-center">
          {first}
          {side > 1 && first < count && `–${first + 1}`} / {count}
        </span>
        <Button
          variant="ghost"
          size="sm"
          className="ui-btn--icon aria-disabled:cursor-default aria-disabled:opacity-40 max-lg:hidden"
          aria-label={words.pageNext}
          aria-keyshortcuts={nextKey}
          aria-disabled={at === all - 1}
          onClick={() => turn(1)}
        >
          <Icon name="chevron-right" />
        </Button>
      </div>
    </>
  )
}

/** Whether something under the pointer, inside the pages, still has where to scroll by itself: a tall table, up to its end. */
function scrolls(el: Element | null, pages: Element, by: number): boolean {
  for (; el && el !== pages; el = el.parentElement) {
    const left = by < 0 ? el.scrollTop : el.scrollHeight - el.clientHeight - el.scrollTop
    if (left > 1 && /auto|scroll/.test(getComputedStyle(el).overflowY)) return true
  }
  return false
}
