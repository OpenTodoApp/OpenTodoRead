import { useLayoutEffect, useState, type RefObject } from 'react'
import type { BookChapter } from '../api'
import { bring, pagesOf } from './places'

/** A chapter of a text: its name, how deep it is under the others, the minutes it takes with those under it, and which
 * heading of the text it is, or the id of the place where a book's own contents lead. */
export type Chapter = { name: string; depth: number; minutes?: number; at: number | string }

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

/** The words and elements of a text. A note beside it is not part of it. */
const walkOf = (text: Element) =>
  document.createTreeWalker(text, NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_TEXT, (n) =>
    n instanceof HTMLElement && n.dataset.beside ? NodeFilter.FILTER_REJECT : NodeFilter.FILTER_ACCEPT,
  )

/** The minutes of each part of a text by the size of its own words, with those of the parts under it. */
function minutesOf(all: { depth: number; size: number }[], total: number, minutes: number) {
  return all.map(({ depth, size }, at) => {
    // The title of a part has no text of its own: its chapters say theirs.
    let own = size
    if (own) for (let i = at + 1; i < all.length && all[i].depth > depth; i++) own += all[i].size
    return own ? Math.max(1, Math.round((minutes * own) / total)) : undefined
  })
}

/** The chapters of a text, or none when it needs no contents: those its book lists, or else its headings. */
export function chaptersOf(text: Element, minutes = 0, own: BookChapter[] = []): Chapter[] {
  if (minutes < SHORTEST) return []
  const listed = own.length < FEWEST ? [] : bookChapters(text, minutes, own)
  return listed.length < FEWEST ? headingChapters(text, minutes) : listed
}

/** The place of a chapter of a book, only inside its text. The server makes these ids; anything else leads nowhere. */
const placeOf = (text: Element | null | undefined, id: string) =>
  /^in-\d+$/.test(id) ? text?.querySelector<HTMLElement>(`#${id}`) : null

function bookChapters(text: Element, minutes: number, own: BookChapter[]): Chapter[] {
  const all = own
    .filter((c) => c.depth < DEEPEST && c.name.trim() && placeOf(text, c.at))
    .slice(0, MOST)
    .map((c) => ({ ...c, name: shorten(c.name), size: 0 }))
  // Of more that start at one place, a part and its first chapter, the words are of the last.
  const starts = new Map(all.map((c) => [c.at, c]))
  let total = 0
  let now: { size: number } | undefined
  const walk = walkOf(text)
  while (walk.nextNode()) {
    const n = walk.currentNode
    if (n instanceof Element) now = starts.get(n.id) ?? now
    else {
      const size = (n.textContent ?? '').trim().length
      total += size
      if (now) now.size += size
    }
  }
  const each = minutesOf(all, total, minutes)
  return all.map(({ name, depth, at }, i) => ({ name, depth, minutes: each[i], at }))
}

/** Only words are taken from the headings. */
function headingChapters(text: Element, minutes: number): Chapter[] {
  if (text.querySelectorAll(headings).length < FEWEST) return []
  const all: { name: string; depth: number; size: number }[] = []
  let total = 0
  const walk = walkOf(text)
  while (walk.nextNode()) {
    const n = walk.currentNode
    if (n instanceof Element) {
      if (n.matches(headings)) all.push({ name: '', depth: Number(n.tagName[1]), size: 0 })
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
  const each = minutesOf(all, total, minutes)
  const named = all.flatMap(({ name, depth: level }, at) => {
    const short = shorten(name.replace(/\s+/g, ' ').trim())
    return short ? [{ name: short, level, at, minutes: each[at] }] : []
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

/** Where the chapters of the text shown in box start, in their order. */
function startsOf(box: HTMLElement | null, chapters: Chapter[]) {
  const text = box?.querySelector('.article')
  const all = headingsOf(box)
  return chapters.map(({ at }) => (typeof at === 'string' ? placeOf(text, at) : all?.[at]))
}

const headingsOf = (box: HTMLElement | null) =>
  box?.querySelectorAll<HTMLElement>('.article :is(h1, h2, h3, h4, h5, h6)')

/** The chapters of the text shown in box, read again when its HTML changes. */
export function useChapters(
  box: RefObject<HTMLElement | null>,
  html: string,
  minutes?: number,
  own?: BookChapter[],
): Chapter[] {
  const [chapters, setChapters] = useState<Chapter[]>([])
  useLayoutEffect(() => {
    const text = box.current?.querySelector('.article')
    // They are in the page once it is drawn.
    // oxlint-disable-next-line react/set-state-in-effect
    setChapters(text ? chaptersOf(text, minutes, own) : [])
  }, [box, html, minutes, own])
  return chapters
}

/** Which of the chapters is being read: the last that starts in the first quarter of the window or above it, -1 before the first. */
export function chapterNow(box: HTMLElement | null, chapters: Chapter[]): number {
  const starts = startsOf(box, chapters)
  const first = starts.find((el) => el)
  if (!first) return -1
  const pages = pagesOf(first)
  if (pages) {
    // In pages: the last that starts on the screen or before it.
    const edge = pages.getBoundingClientRect().left + pages.clientWidth - 1
    return starts.findLastIndex((el) => (el?.getBoundingClientRect().left ?? Infinity) < edge)
  }
  // On a computer the text scrolls in its own pane, which starts a little below the top of the window.
  const line =
    Math.max(0, first.closest('article')?.getBoundingClientRect().top ?? 0) +
    Math.max(stop(first) + 8, window.innerHeight / 4)
  return starts.findLastIndex((el) => (el?.getBoundingClientRect().top ?? Infinity) <= line)
}

/** Goes to a chapter: a place in this same text, whatever its name says. */
export function goToChapter(box: HTMLElement | null, chapter: Chapter) {
  const [to] = startsOf(box, [chapter])
  if (!to) return
  bring(to)
  if (!to.matches('a[href]')) to.tabIndex = -1
  to.focus({ preventScroll: true })
}

/** Of all the chapters, those to show at a glance: the first ones, and the parts of what is being read. */
export function inSight(chapters: Chapter[], now: number): number[] {
  // A title over everything is not a choice: what is under it is.
  const first = [0, 1, 2].find((d) => chapters.filter((c) => c.depth <= d).length >= FEWEST) ?? DEEPEST
  const open = new Set<number>()
  for (let i = now, depth = Infinity; i >= 0; i--)
    if (chapters[i].depth < depth) {
      open.add(i)
      depth = chapters[i].depth
    }
  const over: number[] = []
  return chapters.flatMap((c, i) => {
    while (over.length && chapters[over.at(-1)!].depth >= c.depth) over.pop()
    const shown = c.depth <= first || open.has(over.at(-1) ?? -1)
    over.push(i)
    return shown ? [i] : []
  })
}

/** The minutes left of a text that scrolls: none once its end is in view. */
export function leftOf(box: HTMLElement | null, minutes: number): number {
  const text = box?.querySelector('.article')?.getBoundingClientRect()
  if (!text?.height || text.bottom <= window.innerHeight) return 0
  return Math.max(1, Math.round(minutes * Math.min(1, (text.bottom - 64) / text.height)))
}
