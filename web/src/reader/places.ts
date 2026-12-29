// A text laid out in pages (Pages.tsx) is one long row of columns, moved sideways a screen at a time. Here is what the
// rest of the reader asks of it: going to a place, and what is on the screen. A text that scrolls answers as it always did.

/** A character of a text. */
export type Point = { node: Text; offset: number }

/** What holds the pages an element is in; null in a text that scrolls. */
export const pagesOf = (el: Element | null | undefined) => el?.closest<HTMLElement>('[data-pages]') ?? null

/** Asks the pages to be laid out now, as the text may have come a moment ago; and, with a character, to stay where it is. */
export const LAY = 'lay'
const ready = (pages: HTMLElement, at?: Point) => pages.dispatchEvent(new CustomEvent(LAY, { detail: at }))

/** The screen, from 0, that something at `left` of the window is on. */
export function screenAt(pages: HTMLElement, left: number): number {
  const from = left - pages.getBoundingClientRect().left + pages.scrollLeft
  return Math.max(0, Math.floor((from + 1) / (pages.clientWidth || 1)))
}

function show(pages: HTMLElement, left: number, behavior: ScrollBehavior = 'instant') {
  pages.scrollTo?.({ left: screenAt(pages, left) * pages.clientWidth, behavior })
}

/** Goes to an element: scrolls to it, or turns to the page where it starts. */
export function bring(el: Element, how?: ScrollIntoViewOptions) {
  const pages = pagesOf(el)
  if (!pages) return el.scrollIntoView(how)
  ready(pages)
  show(pages, (el.getClientRects()[0] ?? el.getBoundingClientRect()).left, how?.behavior)
}

/** Turns to the page a character is on. At once, it stays there also when what is above it changes a moment later. */
export function bringPoint(pages: HTMLElement, at: Point, behavior?: ScrollBehavior) {
  if (behavior !== 'smooth') return void ready(pages, at)
  ready(pages)
  const left = leftOf(at.node, at.offset)
  if (left !== undefined) show(pages, left, behavior)
}

/** Whether a character is on the screen. */
export function onScreen(pages: HTMLElement, at: Point): boolean {
  const left = leftOf(at.node, at.offset)
  const { left: from } = pages.getBoundingClientRect()
  return left !== undefined && left >= from - 1 && left < from + pages.clientWidth - 1
}

/** Where a character is across the window, or the first after it that shows: a space at the end of a line does not. */
export function leftOf(node: Text, offset: number): number | undefined {
  const range = document.createRange()
  for (let i = offset; i < node.length; i++) {
    range.setStart(node, i)
    range.setEnd(node, i + 1)
    const box = range.getClientRects?.()[0]
    if (box?.width) return box.left
  }
}

/** The words of a text that show, in their order. A note beside them is not part of it. */
function wordsOf(text: Element): Text[] {
  const walk = document.createTreeWalker(text, NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_TEXT, (n) =>
    n instanceof HTMLElement
      ? n.dataset.beside
        ? NodeFilter.FILTER_REJECT
        : NodeFilter.FILTER_SKIP
      : n.nodeValue?.trim()
        ? NodeFilter.FILTER_ACCEPT
        : NodeFilter.FILTER_SKIP,
  )
  const all: Text[] = []
  while (walk.nextNode()) all.push(walk.currentNode as Text)
  return all
}

/** The first of `count` for which `is` holds; they do not hold and then do. */
function firstWhere(count: number, is: (i: number) => boolean): number {
  let low = 0
  let high = count
  while (low < high) {
    const mid = (low + high) >> 1
    if (is(mid)) high = mid
    else low = mid + 1
  }
  return low
}

/** The first character of a text on the screen; null where the text has not started, or has ended. */
export function firstOnScreen(pages: HTMLElement, text: Element): Point | null {
  const from = pages.getBoundingClientRect().left - 1
  const to = from + pages.clientWidth
  const words = wordsOf(text)
  const last = (n: Text) => leftOf(n, n.data.trimEnd().length - 1)
  // The first run of words that ends here or after.
  const at = firstWhere(words.length, (i) => (last(words[i]) ?? -Infinity) >= from)
  const node = words[at]
  if (!node) return null
  const offset = firstWhere(node.length, (i) => (leftOf(node, i) ?? Infinity) >= from)
  const left = leftOf(node, offset)
  if (left === undefined || left >= to) return null
  return at === 0 && offset <= node.data.search(/\S/) ? null : { node, offset }
}

/** Whether the end of a text is on the screen, or has gone by. */
export function endsOnScreen(pages: HTMLElement, text: Element): boolean {
  const node = wordsOf(text).at(-1)
  const left = node && leftOf(node, node.data.trimEnd().length - 1)
  return left !== undefined && left < pages.getBoundingClientRect().left + pages.clientWidth - 1
}

/** Goes to a highlight of the text being read. */
export function bringMark(id: number) {
  const mark = document.querySelector(`mark[data-mark="${id}"]`)
  if (mark) bring(mark, { block: 'center' })
}
