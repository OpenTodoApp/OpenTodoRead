import type { ItemName } from '../api'

// The names of an article that lead to others, in its own text: a faint line under the first time each is named, no more.

/** So many at most in one text: more would not be quiet. */
const MOST = 8
/** What is something else already, or is not read as prose. */
const TAKEN = 'a, button, mark, pre, code, math, h1, h2, h3, h4, h5, h6, [data-beside], [data-name]'

const letter = /[\p{L}\p{N}]/u

/** Puts each name whose kind is known in a <span data-name="id">, where the text first has it; gives what takes them out again. */
export function showNames(root: HTMLElement, names: ItemName[]): () => void {
  const wanted = names.filter((n) => n.written && n.kind && n.others > 0).slice(0, MOST)
  const spans: HTMLElement[] = []
  // The longest first: "New York Times" before "New York".
  for (const n of wanted.sort((a, b) => b.written!.length - a.written!.length)) {
    const walk = document.createTreeWalker(root, NodeFilter.SHOW_TEXT)
    while (walk.nextNode()) {
      const node = walk.currentNode as Text
      const at = placeOf(n.written!, node.data)
      if (!at || node.parentElement?.closest(TAKEN)) continue
      // Beside a link that says it already, a second line is one too many.
      const around = node.parentElement?.closest('p, li, blockquote, td') ?? root
      if ([...around.querySelectorAll('a')].some((a) => placeOf(n.written!, a.textContent ?? ''))) continue
      const range = document.createRange()
      range.setStart(node, at.from)
      range.setEnd(node, at.to)
      const span = document.createElement('span')
      span.dataset.name = String(n.id)
      range.surroundContents(span)
      spans.push(span)
      break
    }
  }
  return () => {
    for (const s of spans) {
      const around = s.parentNode
      s.replaceWith(...Array.from(s.childNodes))
      around?.normalize()
    }
  }
}

/** Where a name is in a text, whole and not in the middle of a word. */
function placeOf(name: string, text: string): { from: number; to: number } | undefined {
  const words = name.split(/\s+/).map((w) => w.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'))
  for (const m of text.matchAll(new RegExp(words.join('\\s+'), 'g'))) {
    const to = m.index + m[0].length
    if (!letter.test(text[m.index - 1] ?? ' ') && !letter.test(text[to] ?? ' ')) return { from: m.index, to }
  }
}
