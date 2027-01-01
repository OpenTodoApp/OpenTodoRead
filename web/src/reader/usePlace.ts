import { useEffect, useLayoutEffect, useRef } from 'react'
import type { Item } from '../api'
import { textMap } from '../memory/marks'
import { placeOf, tellPlace, waits } from '../offline/reads'
import { bring, bringPoint, endsOnScreen, firstOnScreen, pagesOf } from './places'

/** The bar above the article, and a little air: a paragraph above this line has gone by. */
const TOP = 64
/** How long an article whose end is in view from the start is open before it counts as read: there is nothing to scroll. */
export const BRIEF = 10_000
/** How long the page is still before the place is looked at, and before the server is told. */
const STILL = 300
const TELL = 1500

/** What a text is made of, one thing to read at a time. */
export const paragraphs = 'p, li, h1, h2, h3, h4, h5, h6, blockquote, pre, figure, tr'

/** Goes on from where the person stopped in an article, and remembers where they are: the paragraph at the top of the
 * page, as a character of the plain text, like a highlight's. Once the end is in view the next time starts from the top.
 * While the article is heard the place is where the voice is, and the player tells it. onEnd hears that
 * the end came into view; brief, also of a text that is all in view, after a while. In pages the place is the first word on
 * the screen, and stays when the text is put in pages or scrolls again. Gives the ref of what holds the text. */
export function usePlace(item: Item, heard = false, sound?: Sound, onEnd?: () => void, brief = false, paged = false) {
  const box = useRef<HTMLDivElement>(null)
  const { id, content } = item
  const quiet = useRef(heard)
  const listening = useRef(sound)
  const ended = useRef(onEnd)
  useEffect(() => {
    quiet.current = heard
    listening.current = sound
    ended.current = onEnd
  })
  // The article whose place was looked for already: it is gone to once.
  const went = useRef(0)
  // Where the text stood once it was brought to that place: being there is not having scrolled.
  const brought = useRef<number>(undefined)
  // The place on the screen, also at the end, where the one kept is the start.
  const here = useRef(0)

  useLayoutEffect(() => {
    if (content === undefined || went.current === id) return
    went.current = id
    brought.current = undefined
    here.current = 0
    // Who has moved already stays where they are.
    if (!box.current || gone(box.current) <= 0) return
    const sound = isTimed(item) && !waits(id) ? listening.current : undefined
    if (sound) return void (sound.at > 0 && paragraphAt(box.current, sound.at)?.scrollIntoView())
    const place = placeOf(item)
    if (place <= 0) return
    here.current = place
    goToPlace(box.current, place)
    brought.current = gone(box.current)
    // Only when the text arrives.
    // oxlint-disable-next-line react/exhaustive-deps
  }, [id, content])

  // Put in pages, or scrolling again: at the same words.
  const flow = useRef(paged)
  useLayoutEffect(() => {
    if (flow.current === paged) return
    flow.current = paged
    if (!box.current || here.current <= 0) return
    goToPlace(box.current, here.current)
    brought.current = gone(box.current)
  }, [paged])

  useEffect(() => {
    if (content === undefined || !brief) return
    const t = setTimeout(() => {
      if (document.visibilityState !== 'hidden' && !quiet.current && box.current?.isConnected && endIn(box.current))
        ended.current?.()
    }, BRIEF)
    return () => clearTimeout(t)
  }, [id, content, brief])

  useEffect(() => {
    if (content === undefined) return
    let still = 0
    let telling = 0
    // What the server has: going there is not news.
    let told = placeOf(item)
    let at = told
    const timed = isTimed(item)
    // What was at the top of the page the last time the person was still.
    let seen = timed && box.current ? atTop(box.current) : null
    const tell = () => {
      clearTimeout(telling)
      if (at === told) return
      told = at
      if (timed && box.current) {
        const p = paragraphOf(box.current, at)?.closest<HTMLElement>('[data-at]')
        const over = at >= lengthOf(box.current)
        listening.current?.onRead(over ? 0 : Number(p?.dataset.at ?? 0), over)
      }
      tellPlace(id, at).catch(() => {}) // kept on the device until there is a network
    }
    const look = () => {
      if (!box.current?.isConnected) return
      if (quiet.current) return void (seen = null)
      if (brought.current !== undefined && Math.abs(gone(box.current) - brought.current) < 2) return
      brought.current = undefined
      clearTimeout(telling)
      if (timed) {
        const before = seen
        seen = atTop(box.current)
        const on = readOn(box.current, before, seen, listening.current?.at ?? 0)
        at = on ?? told
      } else {
        here.current = placeOnScreen(box.current)
        at = placeIn(box.current)
        if (endIn(box.current)) ended.current?.()
      }
      telling = window.setTimeout(tell, TELL)
    }
    const moved = () => {
      clearTimeout(still)
      still = window.setTimeout(look, STILL)
    }
    const hidden = () => document.visibilityState === 'hidden' && tell()
    document.addEventListener('scroll', moved, { capture: true, passive: true })
    document.addEventListener('visibilitychange', hidden)
    return () => {
      document.removeEventListener('scroll', moved, { capture: true })
      document.removeEventListener('visibilitychange', hidden)
      clearTimeout(still)
      tell()
    }
    // The item changes for other reasons too: only another text has another place.
    // oxlint-disable-next-line react/exhaustive-deps
  }, [id, content])

  return box
}

const topOf = (el: Element) => el.getBoundingClientRect().top

/** Where a text stands: less as one reads on. In pages, nothing at the first screen. */
function gone(box: HTMLElement): number {
  const pages = pagesOf(box)
  return pages ? (pages.scrollLeft > 0 ? -pages.scrollLeft : 1) : topOf(box)
}

/** Goes to a place of a text: the paragraph it is in or, in pages, the page with its words. */
export function goToPlace(box: HTMLElement, place: number) {
  const pages = pagesOf(box)
  const point = pages && textMap(box.querySelector('.article') ?? box).points[place]
  if (point) return bringPoint(pages, point)
  const to = paragraphOf(box, place)
  if (to) bring(to)
}

/** Where an episode is, in seconds, for a text that has its times, and what hears that the person read on to another
 * second, or to the end. */
type Sound = { at: number; onRead: (at: number, over: boolean) => void }

/** Whether the text of an article is what is said in an episode, with its times: then its place is a second. That of a
 * video is a place in the text, as Read does not know how far its player went. */
export const isTimed = (item: Item) => item.page === 'said' && !item.video && !!item.content?.includes('<p data-at="')

/** The place to go on from when the person read on in what is said in an episode; undefined when they only looked. The
 * place is also where they listen, and must not be lost by looking for something: it moves only ahead, and only to a
 * paragraph that was close to what they had before them. */
function readOn(box: HTMLElement, before: Element | null, now: Element | null, at: number): number | undefined {
  const by = before ? -topOf(before) : Infinity // how far the page went since
  if (!now || by < -TOP || by > window.innerHeight * 1.5) return
  const text = box.querySelector('.article')!
  if (text.getBoundingClientRect().bottom <= window.innerHeight) return lengthOf(box)
  const second = now.closest<HTMLElement>('[data-at]')?.dataset.at
  if (second && Number(second) > at) return placeOfElement(box, now)
}

const lengthOf = (box: HTMLElement) => textMap(box.querySelector('.article') ?? box).points.length

/** The second of the paragraph at the top of the page, to hear an episode from there; undefined above what is said and in
 * the paragraph where the episode is anyway. */
export function secondIn(box: HTMLElement, at: number): number | undefined {
  const p = atTop(box)?.closest<HTMLElement>('[data-at]')
  return !p || p === paragraphAt(box, at) ? undefined : Number(p.dataset.at)
}

/** The paragraph being said at a second: the last that started. */
export function paragraphAt(root: HTMLElement | null, at: number): HTMLElement | null {
  let found: HTMLElement | null = null
  for (const p of root?.querySelectorAll<HTMLElement>('[data-at]') ?? []) {
    if (Number(p.dataset.at) > at) break
    found = p
  }
  return found
}

/** The first paragraph that has not gone by; null at the start of the text. */
function atTop(box: HTMLElement): Element | null {
  const text = box.querySelector('.article')
  if (!text || topOf(text) > TOP) return null
  // A box of paragraphs is not one, nor is a picture without words.
  for (const p of text.querySelectorAll(paragraphs))
    if (p.getBoundingClientRect().bottom > TOP && !p.querySelector(paragraphs) && p.textContent?.trim()) return p
  return null
}

/** Whether the end of the text is in view. */
function endIn(box: HTMLElement): boolean {
  const text = box.querySelector('.article')
  const pages = pagesOf(box)
  if (text && pages) return endsOnScreen(pages, text)
  return !!text && text.getBoundingClientRect().bottom <= window.innerHeight
}

/** The place of the first paragraph that has not gone by; 0 at the start of the text and once its end is in view. */
export function placeIn(box: HTMLElement): number {
  const text = box.querySelector('.article')
  return !text || endIn(box) ? 0 : placeOnScreen(box)
}

function placeOnScreen(box: HTMLElement): number {
  const text = box.querySelector('.article')
  const pages = pagesOf(box)
  if (pages && text) {
    const first = firstOnScreen(pages, text)
    if (!first) return 0
    const at = textMap(text).points.findIndex((p) => p.node === first.node && p.offset >= first.offset)
    return Math.max(0, at)
  }
  const p = atTop(box)
  return p ? placeOfElement(box, p) : 0
}

/** The paragraph that a character of the text is in. */
export function paragraphOf(box: HTMLElement, place: number): HTMLElement | null {
  const text = box.querySelector('.article')
  const { points } = textMap(text ?? box)
  const el = points[Math.min(place, points.length - 1)]?.node.parentElement
  return el?.closest<HTMLElement>(paragraphs) ?? el ?? null
}

/** The place of the paragraph that an element of the text is in. */
export function placeOfElement(box: HTMLElement, el: Element): number {
  const text = box.querySelector('.article')
  const p = el.closest(paragraphs)
  return text && p
    ? Math.max(
        0,
        textMap(text).points.findIndex((c) => p.contains(c.node)),
      )
    : 0
}
