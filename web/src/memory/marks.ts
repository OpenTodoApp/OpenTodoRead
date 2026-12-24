// Highlights in a page of text: the server keeps a quote and where it starts in the plain text (words separated by
// single spaces, blocks apart), and the page finds the same words in what it shows.

const blocks = new Set([
  'P',
  'DIV',
  'LI',
  'UL',
  'OL',
  'H1',
  'H2',
  'H3',
  'H4',
  'H5',
  'H6',
  'BLOCKQUOTE',
  'PRE',
  'FIGURE',
  'FIGCAPTION',
  'TABLE',
  'TR',
  'TD',
  'TH',
  'BR',
  'HR',
  'SECTION',
  'ARTICLE',
  'DETAILS',
  'SUMMARY',
])

/** Where a character of the plain text is in the page: a text node and an offset in it. A space between blocks has
 * no place of its own and takes the next character's. */
type Point = { node: Text; offset: number }

/** The page's plain text as the server makes it, with the place of each character. */
export function textMap(root: Node): { text: string; points: Point[] } {
  let text = ''
  const points: Point[] = []
  let space = false
  const pending: number[] = []
  const put = (c: string, p?: Point) => {
    text += c
    points.push(p as Point)
    if (!p) pending.push(points.length - 1)
    else while (pending.length) points[pending.pop()!] = p
  }
  const walk = (n: Node) => {
    if (n.nodeType === Node.TEXT_NODE) {
      const t = n as Text
      const s = t.data
      for (let i = 0; i < s.length; i++) {
        if (/\s/.test(s[i])) {
          space = true
          continue
        }
        if (space && text) put(' ')
        space = false
        put(s[i], { node: t, offset: i })
      }
      return
    }
    // A note beside the text is not part of it.
    if (n instanceof HTMLElement && n.dataset.beside) return
    const block = n.nodeType === Node.ELEMENT_NODE && blocks.has((n as Element).tagName)
    if (block) space = true
    for (let c = n.firstChild; c; c = c.nextSibling) walk(c)
    if (block) space = true
  }
  walk(root)
  return { text, points }
}

/** Where quote starts in text, nearest to at; -1 when it is not there. */
export function nearest(text: string, quote: string, at: number): number {
  let best = -1
  for (let i = text.indexOf(quote); i >= 0; i = text.indexOf(quote, i + 1)) {
    if (best < 0 || Math.abs(i - at) < Math.abs(best - at)) best = i
  }
  return best
}

/** Normalises what a person selected as the server keeps it. */
export function clean(s: string): string {
  return s.split(/\s+/).filter(Boolean).join(' ')
}

/** Wraps each highlight's words in a <mark data-mark="id">, nearest to where it was made. Returns the ids not found. */
export function paint(root: HTMLElement, marks: { id: number; quote: string; at: number }[]): number[] {
  const missing: number[] = []
  for (const m of marks) {
    const { text, points } = textMap(root)
    const start = nearest(text, m.quote, m.at)
    if (start < 0) {
      missing.push(m.id)
      continue
    }
    // The characters by text node, then each run wrapped on its own.
    const runs = new Map<Text, { from: number; to: number }>()
    for (let i = start; i < start + m.quote.length; i++) {
      const p = points[i]
      if (!p || text[i] === ' ') continue
      const r = runs.get(p.node)
      if (r) r.to = p.offset + 1
      else runs.set(p.node, { from: p.offset, to: p.offset + 1 })
    }
    for (const [node, { from, to }] of runs) {
      const range = document.createRange()
      range.setStart(node, from)
      range.setEnd(node, to)
      const mark = document.createElement('mark')
      mark.dataset.mark = String(m.id)
      range.surroundContents(mark)
    }
  }
  return missing
}

/** Puts each highlight's note beside it: a line of its own after the paragraph, which the styles take to the margin where
 * there is room for one (layBeside). */
export function writeBeside(root: HTMLElement, marks: { id: number; note?: string }[], label: string) {
  for (const m of marks) {
    const at = m.note && root.querySelector(`mark[data-mark="${m.id}"]`)
    if (!at) continue
    // The outermost block of the text that holds it: a note inside a list or a table would break it.
    let block: Element = at
    while (block.parentElement && block.parentElement !== root) block = block.parentElement
    const note = document.createElement('button')
    note.type = 'button'
    note.dataset.beside = String(m.id)
    note.setAttribute('aria-label', `${label}: ${m.note}`)
    note.textContent = m.note!
    // After the notes the paragraph has already.
    while (block.nextElementSibling instanceof HTMLElement && block.nextElementSibling.dataset.beside)
      block = block.nextElementSibling
    block.after(note)
  }
}

/** How wide the margin must be to hold a note, with the air around it. */
const MARGIN = 16 * 16

/** Where the page has room beside the text the notes go there, each level with its words or under the note before it;
 * else they stay under their paragraphs. */
export function layBeside(root: HTMLElement) {
  const page = root.closest('article')?.getBoundingClientRect().right ?? window.innerWidth
  root.toggleAttribute('data-margin', page - root.getBoundingClientRect().right >= MARGIN)
  const top = root.getBoundingClientRect().top
  let free = 0
  for (const note of root.querySelectorAll<HTMLElement>('[data-beside]')) {
    const mark = root.querySelector(`mark[data-mark="${note.dataset.beside}"]`)
    if (!mark) continue
    const at = Math.max(free, mark.getBoundingClientRect().top - top)
    note.style.setProperty('--beside', `${at}px`)
    free = at + note.offsetHeight + 12
  }
}

/** Takes the highlights and their notes out of a page again. */
export function unpaint(root: HTMLElement) {
  for (const note of root.querySelectorAll('[data-beside]')) note.remove()
  for (const mark of Array.from(root.querySelectorAll('mark[data-mark]'))) {
    mark.replaceWith(...Array.from(mark.childNodes))
  }
  root.normalize()
}

/** What is selected inside root, as a quote and where it starts in the plain text; null when nothing is. */
export function selected(root: HTMLElement): { quote: string; at: number } | null {
  const sel = window.getSelection()
  if (!sel || sel.isCollapsed || sel.rangeCount === 0) return null
  const range = sel.getRangeAt(0)
  if (!root.contains(range.commonAncestorContainer)) return null
  const quote = clean(range.toString())
  if (!quote) return null
  const { text, points } = textMap(root)
  let at = 0
  for (let i = 0; i < points.length; i++) {
    const p = points[i]
    if (p && text[i] !== ' ' && p.node === range.startContainer && p.offset >= range.startOffset) {
      at = i
      break
    }
  }
  const found = nearest(text, quote, at)
  return { quote, at: found < 0 ? at : found }
}
