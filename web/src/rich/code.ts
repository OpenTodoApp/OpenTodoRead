// Code in an article, coloured without touching its words: ranges over them (CSS Custom Highlight API), which a browser that
// knows nothing of them leaves plain. Enough to read by, not a grammar: comments, strings, numbers and the words languages
// share.

type Kind = 'comment' | 'string' | 'number' | 'word' | 'name'
const KINDS: Kind[] = ['comment', 'string', 'number', 'word', 'name']

/** Longer is a listing, or data: it stays plain. */
const LONGEST = 40_000

const HASH =
  /^(py|python|sh|bash|shell|zsh|console|rb|ruby|ya?ml|toml|r|perl|pl|make|makefile|docker|dockerfile|nginx|elixir|ex|nix|julia|conf|ini|tcl|hcl|terraform|graphql|powershell|ps1)$/
const DASH = /^(sql|mysql|postgres|postgresql|sqlite|lua|haskell|hs|elm|ada|applescript)$/
const MARKUP = /^(html|xml|svg|vue|svelte|markup|xhtml)$/
/** Said of what is no code. */
const PLAIN = /^(text|txt|plain|plaintext|output|none|diff|markdown|md)$/

const WORDS = new Set(
  (
    'abstract and as assert async await begin break case catch chan class const constexpr continue crate def default defer del do ' +
    'elif else end enum esac except export extends extern false final finally fi fn for foreach from func function global go goto if ' +
    'impl implements import in include inline instanceof interface is lambda let loop match mod module mut namespace new nil none not ' +
    'null nullptr of operator or package pass private protected pub public raise range readonly ref rescue return select self sizeof ' +
    'static struct super switch template then this throw throws trait true try type typedef typeof undefined union unless unsafe ' +
    'until use using val var virtual void volatile when where while with yield ' +
    'create table insert into values update set delete join left right inner outer on group by order having limit distinct primary key'
  ).split(' '),
)

const comments = (language: string) =>
  MARKUP.test(language)
    ? '<!--[^]*?(?:-->|$)'
    : HASH.test(language)
      ? '(?<=^|\\s)#.*'
      : DASH.test(language)
        ? '--.*|/\\*[^]*?(?:\\*/|$)'
        : '(?<![:\\w])//.*|/\\*[^]*?(?:\\*/|$)'

/** What looks like code of some language, when the page does not say which. */
const looks =
  /^\s*(#include|import |from \w+ import|package \w|def \w+|class \w|func(tion)? |const |let |var |public |fn |SELECT |<\?php|#!\/|[.#:\w][^{}\n]*\{\n\s*[\w-]+: )/im

/** The language to colour some code as, or nothing when it is none. */
export function languageOf(said: string | undefined, text: string): string | undefined {
  if (text.length > LONGEST || (said && PLAIN.test(said))) return undefined
  if (said) return said
  if (!looks.test(text)) return undefined
  return /^#!\/|^\s*(def \w+.*:\s*$|from \w+ import)/m.test(text) ? 'python' : 'code'
}

/** The parts of some code that have a colour. */
export function partsOf(text: string, language: string): { kind: Kind; from: number; to: number }[] {
  const all: { kind: Kind; from: number; to: number }[] = []
  const sql = DASH.test(language)
  const parts = new RegExp(
    `(${comments(language)})|("""[^]*?(?:"""|$)|"(?:\\\\.|[^"\\\\\\n])*"|'(?:\\\\.|[^'\\\\\\n])*'|\`(?:\\\\.|[^\`\\\\])*\`)|((?<![\\w.])(?:0x[\\da-f_]+|\\d[\\d_]*(?:\\.\\d+)?(?:e[+-]?\\d+)?(?:px|r?em|%|m?s|fr|v[hw]|deg)?)(?!\\w))|(</?[\\w-]+|(?<![\\w-])[A-Za-z_]\\w*(?!-[a-z]))(?=(\\s*\\()?)`,
    'gim',
  )
  for (const m of text.matchAll(parts)) {
    const said = m[4]
    const known = said && (WORDS.has(said) || (sql && WORDS.has(said.toLowerCase())) || said[0] === '<')
    const kind: Kind | undefined = m[1]
      ? 'comment'
      : m[2]
        ? 'string'
        : m[3]
          ? 'number'
          : known
            ? 'word'
            : m[5]
              ? 'name'
              : undefined
    if (kind) all.push({ kind, from: m.index, to: m.index + m[0].length })
  }
  return all
}

const coloured = new Map<HTMLElement, Record<Kind, Range[]>>()

function show() {
  for (const kind of KINDS) {
    const ranges = [...coloured.values()].flatMap((of) => of[kind])
    if (ranges.length) CSS.highlights.set(`code-${kind}`, new Highlight(...ranges))
    else CSS.highlights.delete(`code-${kind}`)
  }
}

/** Colours the code of a text, after everything else that moves its words; gives what takes the colours away. */
export function colourCode(root: HTMLElement): () => void {
  const blocks = root.querySelectorAll('pre')
  if (!blocks.length || typeof Highlight === 'undefined' || !CSS.highlights) return () => {}
  const of: Record<Kind, Range[]> = { comment: [], string: [], number: [], word: [], name: [] }
  for (const pre of blocks) {
    const walk = document.createTreeWalker(pre, NodeFilter.SHOW_TEXT)
    const nodes: { node: Text; from: number }[] = []
    let text = ''
    while (walk.nextNode()) {
      const node = walk.currentNode as Text
      nodes.push({ node, from: text.length })
      text += node.data
    }
    const language = languageOf(pre.dataset.language, text)
    if (!language) continue
    let at = 0
    /** The node a character is in: they are asked for in order. */
    const point = (i: number, end: boolean) => {
      while (at > 0 && nodes[at].from > i) at--
      while (at + 1 < nodes.length && (end ? nodes[at + 1].from < i : nodes[at + 1].from <= i)) at++
      return { node: nodes[at].node, offset: i - nodes[at].from }
    }
    for (const { kind, from, to } of partsOf(text, language)) {
      const range = document.createRange()
      const [a, b] = [point(from, false), point(to, true)]
      range.setStart(a.node, a.offset)
      range.setEnd(b.node, b.offset)
      of[kind].push(range)
    }
  }
  coloured.set(root, of)
  show()
  return () => {
    coloured.delete(root)
    show()
  }
}
