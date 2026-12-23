import { useEffect, useLayoutEffect, useRef } from 'react'
import type { Item } from '../api'
import { textMap } from '../memory/marks'
import { placeOf, tellPlace } from '../offline/reads'

/** The bar above the article, and a little air: a paragraph above this line has gone by. */
const TOP = 64
/** How long the page is still before the place is looked at, and before the server is told. */
const STILL = 300
const TELL = 1500

const paragraphs = 'p, li, h1, h2, h3, h4, h5, h6, blockquote, pre, figure, tr'

/** Goes on from where the person stopped in an article, and remembers where they are: the paragraph at the top of the
 * page, as a character of the plain text, like a highlight's. Once the end is in view the next time starts from the top.
 * While the article is heard the place is where the voice is, and the player tells it. Gives the ref of what holds the
 * text. */
export function usePlace(item: Item, heard = false) {
  const box = useRef<HTMLDivElement>(null)
  const { id, content } = item
  const quiet = useRef(heard)
  useEffect(() => {
    quiet.current = heard
  }, [heard])
  // The article whose place was looked for already: it is gone to once.
  const went = useRef(0)

  useLayoutEffect(() => {
    if (content === undefined || went.current === id) return
    went.current = id
    const place = placeOf(item)
    // Who has moved already stays where they are.
    if (place > 0 && box.current && topOf(box.current) > 0) paragraphOf(box.current, place)?.scrollIntoView()
    // Only when the text arrives.
    // oxlint-disable-next-line react/exhaustive-deps
  }, [id, content])

  useEffect(() => {
    if (content === undefined) return
    let still = 0
    let telling = 0
    // What the server has: going there is not news.
    let told = placeOf(item)
    let at = told
    const tell = () => {
      clearTimeout(telling)
      if (at === told) return
      told = at
      tellPlace(id, at).catch(() => {}) // kept on the device until there is a network
    }
    const look = () => {
      if (!box.current?.isConnected || quiet.current) return
      at = placeIn(box.current)
      clearTimeout(telling)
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

/** The place of the first paragraph that has not gone by; 0 at the start of the text and once its end is in view. */
export function placeIn(box: HTMLElement): number {
  const text = box.querySelector('.article')
  if (!text || topOf(text) > TOP || text.getBoundingClientRect().bottom <= window.innerHeight) return 0
  for (const p of text.querySelectorAll(paragraphs)) {
    // A box of paragraphs is not one, nor is a picture without words.
    if (p.getBoundingClientRect().bottom <= TOP || p.querySelector(paragraphs)) continue
    const place = textMap(text).points.findIndex((c) => c && p.contains(c.node))
    if (place >= 0) return place
  }
  return 0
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
