import { useEffect, useRef, type RefObject } from 'react'
import type { Mark } from '../api'
import { useKeys } from '../keys/useKeys'
import { bring, pagesOf } from '../reader/places'
import { paragraphs } from '../reader/usePlace'
import { nearest, quoteOf, selected, textMap } from './marks'

/** The bar above an article, and the air under it. */
const TOP = 64

/** Highlighting without a mouse: a line beside one paragraph says which is at hand, the keys move it, highlight it, or
 * write a note on it. Words selected come before it. */
export function useHand({
  text,
  marks,
  on,
  busy,
  onMark,
  onUnmark,
  onNote,
  onOpen,
  onLeave,
}: {
  text: RefObject<HTMLElement | null>
  marks: Mark[]
  /** Whether this text can be highlighted. */
  on: boolean
  /** Something over the text is open: Escape closes that. */
  busy: boolean
  onMark: (quote: string, at: number) => void
  onUnmark?: (id: number) => void
  /** Writes a note on words that are not highlighted yet. */
  onNote: (words: { quote: string; at: number }, over: DOMRect) => void
  /** Opens the note of a highlight. */
  onOpen: (mark: Mark, on: Element) => void
  onLeave: () => void
}) {
  const hand = useRef<HTMLElement>(null)

  function put(p: HTMLElement | null) {
    hand.current?.classList.remove('at-hand')
    hand.current = p
    if (!p) return
    p.classList.add('at-hand')
    // What reads the screen says it.
    p.tabIndex = -1
    p.focus({ preventScroll: true })
  }
  const here = () => (hand.current && text.current?.contains(hand.current) ? hand.current : null)
  const shown = () => {
    const p = here()
    return p && inView(p) ? p : null
  }
  /** Puts it on the first paragraph in view, when it is on none. */
  function take(): boolean {
    if (shown()) return false
    const all = paragraphsOf(text.current!).filter(inView)
    put(all.find((p) => pagesOf(p) || p.getBoundingClientRect().top >= TOP - 8) ?? all[0] ?? null)
    return true
  }
  function move(by: number) {
    if (take()) return
    const all = paragraphsOf(text.current!)
    const to = all[all.indexOf(hand.current!) + by]
    if (!to) return
    put(to)
    const { top, bottom, height } = to.getBoundingClientRect()
    if (!pagesOf(to) && top >= TOP && bottom <= innerHeight - 96) return
    const calm = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
    bring(to, { block: height > innerHeight / 2 ? 'start' : 'center', behavior: calm ? 'instant' : 'smooth' })
  }
  /** The words of the paragraph at hand, and the highlight that has them all. */
  function wordsAt(p: HTMLElement) {
    const range = document.createRange()
    range.selectNodeContents(p)
    const words = quoteOf(text.current!, range)
    if (!words) return
    const plain = textMap(text.current!).text
    const to = words.at + words.quote.length
    const mark = marks.find((m) => {
      const found = nearest(plain, m.quote, m.at)
      return found && found.from <= words.at && found.to >= to
    })
    return { words, mark }
  }

  function highlight() {
    const chosen = selected(text.current!)
    if (chosen) {
      onMark(chosen.quote, chosen.at)
      window.getSelection()?.removeAllRanges()
      return
    }
    if (take()) return
    const at = wordsAt(hand.current!)
    if (at?.mark) onUnmark?.(at.mark.id)
    else if (at) onMark(at.words.quote, at.words.at)
  }
  function note() {
    const chosen = selected(text.current!)
    if (chosen) return onNote(chosen, window.getSelection()!.getRangeAt(0).getBoundingClientRect())
    if (take()) return
    const p = hand.current!
    const at = wordsAt(p)
    if (at?.mark) onOpen(at.mark, p)
    else if (at) onNote(at.words, p.getBoundingClientRect())
  }
  useKeys('article', on ? { paragraphNext: () => move(1), paragraphBack: () => move(-1), highlight, note } : {})

  // While its note is written the paragraph says it is the one.
  useEffect(() => {
    hand.current?.toggleAttribute('data-noting', busy)
  }, [busy])

  // Escape leaves what is over the text first, then the paragraph, and only then the article.
  const leave = useRef<() => boolean>(() => false)
  useEffect(() => {
    leave.current = () => {
      if (busy) onLeave()
      else if (!shown()) return false
      else put(null)
      return true
    }
  })
  useEffect(() => {
    if (!on) return
    const key = (e: KeyboardEvent) => {
      if (e.key !== 'Escape' || e.defaultPrevented || e.isComposing) return
      if (document.querySelector('dialog[open], .note-card') || !leave.current()) return
      e.preventDefault()
      e.stopPropagation()
    }
    document.addEventListener('keydown', key, true)
    return () => document.removeEventListener('keydown', key, true)
  }, [on])
}

/** The paragraphs of a text, each on its own: a box of others is not one, nor is a picture without words. */
const paragraphsOf = (text: HTMLElement) =>
  [...text.querySelectorAll<HTMLElement>(paragraphs)].filter(
    (p) => p.textContent?.trim() && !p.querySelector(paragraphs) && !p.closest('[data-beside]'),
  )

function inView(p: HTMLElement): boolean {
  const pages = pagesOf(p)
  if (!pages) {
    const { top, bottom } = p.getBoundingClientRect()
    return bottom > TOP + 8 && top < innerHeight - 24
  }
  const { left, right } = pages.getBoundingClientRect()
  return [...p.getClientRects()].some((r) => r.left >= left - 1 && r.left < right - 1)
}
