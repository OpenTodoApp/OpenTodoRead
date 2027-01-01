// The notes of a text, read where their number is.
import { backward } from './dress'

/** A note longer than this is a part of the text: its link goes there. */
const LONGEST = 2500

/** The place in a text that a link leads to: #in-3, or the address of the article itself as texts kept before had. */
export function placeOf(root: HTMLElement, link: Element, address?: string): HTMLElement | undefined {
  const href = link.getAttribute('href') ?? ''
  const at = href.indexOf('#')
  if (at < 0 || (at > 0 && href.slice(0, at) !== address?.split('#')[0])) return
  let id = href.slice(at + 1)
  try {
    id = decodeURIComponent(id)
  } catch {
    // As it is written.
  }
  return id ? [...root.querySelectorAll<HTMLElement>('[id]')].find((el) => el.id === id) : undefined
}

/** What holds a note: the line of the list, the paragraph or the part with its id; what follows an empty one. */
function holds(to: HTMLElement): HTMLElement | null {
  const block = to.closest<HTMLElement>('li, dd, tr, aside, p')
  if (block) return block
  if (to.textContent?.trim()) return to.matches('a, span, sup') ? to.parentElement : to
  return to.nextElementSibling as HTMLElement | null
}

/** The note a link leads to, as a copy to show beside it: without the way back to the number, which is where one is. Nothing
 * for a link to a part of the text, such as a chapter, or back from a note. */
export function noteOf(link: HTMLElement, to: HTMLElement): HTMLElement | undefined {
  const said = link.textContent?.trim() ?? ''
  // The number of a note, a name and a year, a sign: not a sentence. An arrow goes back.
  const marker = !!link.closest('sup, cite') || said.length <= 6 || /\b(19|20)\d\d[a-z]?\W*$/.test(said)
  if (!marker || /[↩↑⤴^]/.test(said) || to.matches('h1, h2, h3, h4, h5, h6, sup')) return
  // Notes come after their numbers: what comes before leads back.
  if (link.compareDocumentPosition(to) & Node.DOCUMENT_POSITION_PRECEDING) return
  const from = holds(to)
  // A link inside a note, and one from a list to its own line, lead back to the words.
  if (!from || from.contains(link) || from.querySelector('h1, h2, h3')) return
  const back = [...from.querySelectorAll<HTMLElement>('a[href*="#"]')].filter((a) => {
    const id = a.getAttribute('href')!.split('#')[1]
    return !!id && (link.id === id || !!link.closest('[id]')?.matches(`[id="${CSS.escape(id)}"]`))
  })
  if (!back.length && link.closest('li') && !to.closest('li')) return
  const copy = from.cloneNode(true) as HTMLElement
  for (const a of [...copy.querySelectorAll<HTMLElement>('a[href*="#"]')]) {
    const words = a.textContent?.trim() ?? ''
    if (backward(words) || back.some((b) => b.isEqualNode(a) && words.length <= 6)) a.remove()
  }
  for (const el of copy.querySelectorAll('[id]')) el.removeAttribute('id')
  for (const el of copy.querySelectorAll('[data-beside]')) el.remove()
  const text = copy.textContent?.trim() ?? ''
  const box = document.createElement('div')
  box.append(...copy.childNodes)
  return text && text.length <= LONGEST ? box : undefined
}
