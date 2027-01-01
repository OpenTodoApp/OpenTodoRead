// The formulas a page writes in TeX, for a script of its own to draw: found in its words and drawn as MathML, which the
// browser knows by itself. Those that come as MathML need nothing (internal/content/tidy.go).
import type temml from 'temml'

/** A formula in a text: where it is, its TeX, and whether it stands on a line of its own. */
export type Formula = { from: number; to: number; tex: string; block: boolean }

/** Longer is no formula, and the work of drawing one has a bound. */
const LONGEST = 4000
/** How many of one article are drawn. */
const MOST = 2000

const written =
  /\\\((.+?)\\\)|\\\[(.+?)\\\]|\$\$(.+?)\$\$|\$latex\s+(.+?)\$|(\\begin\{(equation|align|gather|multline|eqnarray)(\*?)\}.+?\\end\{\6\7\})|\$([^\s$](?:[^$\n]{0,298}[^\s$\\])?)\$(?![\w$])/gs

/** The formulas in some words. One dollar at each side is also how sums of money look: what is between them must be TeX,
 * or a single letter. */
export function formulasIn(text: string): Formula[] {
  if (!/\\[([b]|\$/.test(text)) return []
  const all: Formula[] = []
  for (const m of text.matchAll(written)) {
    const one = m[8]
    if (one !== undefined) {
      const before = text[m.index - 1]
      if (before === '\\' || before === '$' || (before && /\w/.test(before))) continue
      if (!/[\\^_{}]/.test(one) && !/^[A-Za-z]$/.test(one)) continue
    }
    const tex = m[1] ?? m[2] ?? m[3] ?? m[4] ?? m[5] ?? one
    if (tex.length > LONGEST) continue
    const block = (m[2] ?? m[3] ?? m[5]) !== undefined
    all.push({ from: m.index, to: m.index + m[0].length, tex: tex.trim(), block })
  }
  return all
}

/** Where a formula is not one: in code, in a formula already, and in one drawn before. */
const NOT = 'pre, code, math, .tex, [data-beside]'

function written_in(root: HTMLElement): { node: Text; formulas: Formula[] }[] {
  const walk = document.createTreeWalker(root, NodeFilter.SHOW_TEXT)
  const found: { node: Text; formulas: Formula[] }[] = []
  let count = 0
  while (walk.nextNode() && count < MOST) {
    const node = walk.currentNode as Text
    const formulas = formulasIn(node.data)
    if (!formulas.length || node.parentElement?.closest(NOT)) continue
    found.push({ node, formulas })
    count += formulas.length
  }
  return found
}

export const hasFormulas = (root: HTMLElement) => written_in(root).length > 0

type Temml = typeof temml
let drawer: Temml | undefined

/** The drawing of TeX, fetched from Read the first time an article has some. */
export const loadDrawer = async () => (drawer ??= (await import('temml')).default)

/** Draws the formulas of a text, when what draws them is here; says whether nothing is left to draw. The words of each stay
 * in the page, out of sight, so that highlights and places count the same characters as the server. */
export function drawFormulas(root: HTMLElement): boolean {
  const all = written_in(root)
  if (!all.length) return true
  if (!drawer) return false
  for (const { node, formulas } of all) {
    // From the last, so that the places of the others stay.
    for (const { from, to, tex, block } of formulas.reverse()) {
      const box = document.createElement('span')
      const drawn = document.createElement('span')
      try {
        drawer.render(tex, drawn, { displayMode: block, throwOnError: true, maxExpand: 200, maxSize: [20, 20] })
      } catch {
        continue // what it says is better than half of it
      }
      const math = drawn.querySelector('math')
      if (!math) continue
      math.setAttribute('data-drawn', '')
      const source = node.splitText(from)
      source.splitText(to - from)
      const words = document.createElement('span')
      words.className = 'tex-words'
      words.setAttribute('aria-hidden', 'true')
      source.replaceWith(box)
      words.append(source)
      box.className = 'tex'
      box.append(words, math)
    }
  }
  return true
}
