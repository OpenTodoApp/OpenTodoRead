// What an article's HTML is given once it is in the page, for what it cannot bring by itself: the direction of its writing,
// its formulas, a way to copy its code, its videos played in place. Nothing added has words, so the characters of the text
// are those the server counted.
import type { Words } from '../i18n/words'
import { ICONS } from '../ui/icons'
import { drawFormulas } from './tex'

/** Letters of the scripts written from right to left. */
const RTL = /[\u0590-\u08FF\uFB1D-\uFDFF\uFE70-\uFEFF]/g
const LETTER = /\p{L}/gu
/** How much of a text says how it is written. */
const SAMPLE = 2000

/** The direction a text is written in, when it is not the usual one here. */
export function directionOf(text: string): 'rtl' | undefined {
  const some = text.slice(0, SAMPLE)
  const letters = some.match(LETTER)?.length ?? 0
  return letters > 0 && (some.match(RTL)?.length ?? 0) > letters * 0.4 ? 'rtl' : undefined
}

/** Dresses a text, again and again without harm; says whether its formulas still wait for what draws them. */
export function dress(root: HTMLElement, words: Words): boolean {
  const dir = directionOf(root.textContent ?? '')
  if (dir) root.dir = dir
  else root.removeAttribute('dir')
  for (const pre of root.querySelectorAll('pre')) {
    if (pre.parentElement?.classList.contains('code')) continue
    const box = document.createElement('div')
    box.className = 'code'
    pre.replaceWith(box)
    box.append(pre, button('copy', words.copyCode, 'code-copy'))
    // It scrolls: the arrows move it once it has the keyboard.
    pre.tabIndex = 0
  }
  for (const img of root.querySelectorAll('img')) {
    if (img.classList.contains('look') || !mayLook(img)) continue
    img.classList.add('look')
    // In a grid they are small: so are their files.
    if (img.closest('[data-gallery]') && img.getAttribute('src')?.startsWith('/api/v1/image?') && !img.dataset.large) {
      img.dataset.large = img.getAttribute('src')!
      img.src = `${img.dataset.large}&w=640`
    }
    if (img.closest('a')) continue
    img.tabIndex = 0
    img.setAttribute('role', 'button')
    img.setAttribute('aria-label', [words.pictures.look, img.alt].filter(Boolean).join(': '))
  }
  for (const a of root.querySelectorAll<HTMLAnchorElement>('figure > a[href^="https://www.youtube.com/watch?v="]')) {
    if (!a.querySelector('img') || a.classList.contains('video-still')) continue
    a.classList.add('video-still')
    a.setAttribute('aria-label', `${words.playVideo}: ${a.querySelector('img')!.alt}`)
    a.append(icon('play'))
  }
  for (const a of root.querySelectorAll('a[href*="#"]')) if (backward(a.textContent ?? '')) a.classList.add('way-back')
  for (const table of root.querySelectorAll('table')) figures(table)
  return drawFormulas(root)
}

/** Whether a picture may be one to look at, by what its page says of it before it is here. */
function mayLook(img: HTMLImageElement) {
  const [w, h] = [Number(img.getAttribute('width')), Number(img.getAttribute('height'))]
  return !img.closest('.tex') && !(w > 0 && h > 0 && (Math.max(w, h) < 120 || Math.min(w, h) < 48)) && !still(img)
}
const still = (img: HTMLImageElement) => !!img.closest('figure > a[href^="https://www.youtube.com/watch?v="]')

/** A picture that did not come: its words in a quiet line, or nothing when it has none. */
export function missing(img: HTMLImageElement) {
  img.classList.add('broken')
  img.classList.remove('look')
  img.removeAttribute('role')
  img.removeAttribute('aria-label')
  img.removeAttribute('tabindex')
}

/** Whether a link only says "back to the number of this note". */
export const backward = (words: string) => /^\s*(?:[↩↑⤴^]|\uFE0E|\uFE0F)+\s*$/.test(words)

/** A figure, with its sign and a short unit: 3.5 GHz, 12 %, $40, −3. */
const FIGURE = /^[~≈<>]?\s*[-+−–]?\s*[$€£¥]?\s*[.,]?\d[\d\s.,'’:]*\s*(?:%|[\p{L}°µ/²³]{1,5})?$/u

/** Marks the columns of a table that hold only figures, and the figures of the others. */
function figures(table: HTMLTableElement) {
  const rows = [...table.rows]
  const cells = rows.flatMap((r) => [...r.cells])
  if (cells.some((c) => c.classList.contains('num')) || cells.length > 20_000) return
  const figure = (c?: HTMLTableCellElement) => {
    const words = c?.textContent?.trim() ?? ''
    return words.length <= 18 && FIGURE.test(words)
  }
  // Cells over more than one column or row: which column one is in is not known from its place.
  if (cells.some((c) => c.colSpan > 1 || c.rowSpan > 1)) return
  const wide = Math.max(0, ...rows.map((r) => r.cells.length))
  for (let i = 1; i < wide; i++) {
    const column = rows.map((r) => r.cells[i]).filter((c) => c?.textContent?.trim())
    const body = column.filter((c) => c.tagName === 'TD')
    if (body.length > 1 && body.every(figure)) for (const c of column) c.classList.add('num')
  }
}

function icon(name: keyof typeof ICONS) {
  const box = document.createElement('span')
  box.setAttribute('aria-hidden', 'true')
  box.innerHTML = `<svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">${ICONS[name]}</svg>`
  return box
}

function button(name: keyof typeof ICONS, label: string, className: string) {
  const b = document.createElement('button')
  b.type = 'button'
  b.className = className
  b.setAttribute('aria-label', label)
  b.append(icon(name))
  return b
}

/** Shows for a moment that the code was copied. */
export function copied(b: HTMLElement, label: string) {
  const was = b.getAttribute('aria-label') ?? ''
  b.replaceChildren(icon('check'))
  b.setAttribute('aria-label', label)
  setTimeout(() => {
    b.replaceChildren(icon('copy'))
    b.setAttribute('aria-label', was)
  }, 2000)
}

/** Plays a video where its still picture is. Until then YouTube is told nothing. */
export function playHere(a: HTMLElement): boolean {
  const id = /[?&]v=([\w-]{11})(?:&|$)/.exec(a.getAttribute('href') ?? '')?.[1]
  if (!id) return false
  const frame = document.createElement('iframe')
  frame.title = a.querySelector('img')?.alt ?? ''
  // YouTube plays only for a site that says its name: it gets the address of this server, not of the article.
  frame.referrerPolicy = 'strict-origin-when-cross-origin'
  frame.allow = 'autoplay; encrypted-media; fullscreen; picture-in-picture'
  frame.allowFullscreen = true
  frame.src = `https://www.youtube-nocookie.com/embed/${id}?autoplay=1&playsinline=1&rel=0`
  a.replaceWith(frame)
  frame.focus()
  return true
}
