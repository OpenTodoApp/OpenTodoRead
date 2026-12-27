import { useLayoutEffect, useState, type RefObject } from 'react'

/** A chapter of a text: its name, how deep it is under the others, the minutes it takes with those under it, and which
 * heading of the text it is. */
export type Chapter = { name: string; depth: number; minutes?: number; at: number }

/** Fewer names are no choice, and a short text is scrolled. */
const FEWEST = 3
const SHORTEST = 10
/** The names come from a file or a page that anyone wrote: how long one is, how many there are and how deep they go. */
const LONGEST = 120
const MOST = 300
const DEEPEST = 3

const headings = 'h1, h2, h3, h4, h5, h6'
/** Where a heading stops when one goes to it, below the bar (scroll-margin-top in index.css, more on a phone with a notch). */
const stop = (el: Element) => parseFloat(getComputedStyle(el).scrollMarginTop) || 72

/** The chapters of a text by its headings, or none when it needs no contents. Only words are taken from them. */
export function chaptersOf(text: Element, minutes = 0): Chapter[] {
  if (minutes < SHORTEST || text.querySelectorAll(headings).length < FEWEST) return []
  const all: { name: string; level: number; size: number }[] = []
  let total = 0
  const walk = document.createTreeWalker(text, NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_TEXT, (n) =>
    // A note beside the text is not part of it.
    n instanceof HTMLElement && n.dataset.beside ? NodeFilter.FILTER_REJECT : NodeFilter.FILTER_ACCEPT,
  )
  while (walk.nextNode()) {
    const n = walk.currentNode
    if (n instanceof Element) {
      if (n.matches(headings)) all.push({ name: '', level: Number(n.tagName[1]), size: 0 })
      continue
    }
    const words = n.textContent ?? ''
    const last = all.at(-1)
    if (last && n.parentElement?.closest(headings)) {
      if (last.name.length <= LONGEST * 4) last.name += words.slice(0, LONGEST * 4)
      continue
    }
    const size = words.trim().length
    total += size
    if (last) last.size += size
  }
  const named = all.flatMap(({ name, level, size }, at) => {
    const short = shorten(name.replace(/\s+/g, ' ').trim())
    if (!short) return []
    // The title of a part has no text of its own: its chapters say theirs.
    let own = size
    if (own) for (let i = at + 1; i < all.length && all[i].level > level; i++) own += all[i].size
    return [{ name: short, level, at, minutes: own ? Math.max(1, Math.round((minutes * own) / total)) : undefined }]
  })
  const levels = [...new Set(named.map((c) => c.level))].sort()
  let deep = Math.min(DEEPEST, levels.length)
  const upTo = (n: number) => named.filter((c) => levels.indexOf(c.level) < n)
  // Of too many, the deepest go first.
  while (deep > 1 && upTo(deep).length > MOST) deep--
  const kept = upTo(deep).slice(0, MOST)
  return kept.length < FEWEST
    ? []
    : kept.map(({ name, level, minutes, at }) => ({ name, depth: levels.indexOf(level), minutes, at }))
}

const shorten = (s: string) => (s.length > LONGEST ? `${s.slice(0, LONGEST).trimEnd()}…` : s)

const headingsOf = (box: HTMLElement | null) =>
  box?.querySelectorAll<HTMLElement>('.article :is(h1, h2, h3, h4, h5, h6)')

/** The chapters of the text shown in box, read again when its HTML changes. */
export function useChapters(box: RefObject<HTMLElement | null>, html: string, minutes?: number): Chapter[] {
  const [chapters, setChapters] = useState<Chapter[]>([])
  useLayoutEffect(() => {
    const text = box.current?.querySelector('.article')
    // They are in the page once it is drawn.
    // oxlint-disable-next-line react/set-state-in-effect
    setChapters(text ? chaptersOf(text, minutes) : [])
  }, [box, html, minutes])
  return chapters
}

/** Which of the chapters is being read: the last whose name has gone by, -1 before the first. */
export function chapterNow(box: HTMLElement | null, chapters: Chapter[]): number {
  const all = headingsOf(box)
  // On a computer the text scrolls in its own pane, which starts a little below the top of the window.
  const top = Math.max(0, all?.[0]?.closest('article')?.getBoundingClientRect().top ?? 0)
  const line = all?.length ? top + stop(all[0]) + 8 : 0
  return chapters.findLastIndex((c) => (all?.[c.at]?.getBoundingClientRect().top ?? Infinity) <= line)
}

/** Goes to a chapter: a place in this same text, whatever its heading says. */
export function goToChapter(box: HTMLElement | null, chapter: Chapter) {
  const to = headingsOf(box)?.[chapter.at]
  if (!to) return
  to.scrollIntoView()
  to.tabIndex = -1
  to.focus({ preventScroll: true })
}
