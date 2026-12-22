/** The light Markdown a model writes in a summary: paragraphs, headings, lists, bold, italic and code. It is read into
 * plain values, never into HTML: links keep only their words and images their description, so a text steered by an
 * article cannot send anyone anywhere. Only the guide, which is ours, is read with its links. */
export type Span =
  | { kind: 'text'; text: string }
  | { kind: 'code'; text: string }
  | { kind: 'strong' | 'em'; spans: Span[] }
  | { kind: 'link'; href: string; spans: Span[] }
export type Block =
  | { kind: 'heading'; spans: Span[] }
  | { kind: 'paragraph'; spans: Span[] }
  | { kind: 'list'; ordered: boolean; items: Span[][] }

const INLINE = /`([^`]+)`|!?\[([^\]]*)\]\(([^)\s]*)\)|(\*\*|__)(\S|\S.*?\S)\4|([*_])(\S|\S.*?\S)\6(?![\w*])/

export function readSpans(text: string, links = false): Span[] {
  const out: Span[] = []
  let rest = text
  for (let m = INLINE.exec(rest); m; m = INLINE.exec(rest)) {
    if (m.index > 0) out.push({ kind: 'text', text: rest.slice(0, m.index) })
    if (m[1] !== undefined) out.push({ kind: 'code', text: m[1] })
    else if (m[2] !== undefined && links) out.push({ kind: 'link', href: m[3], spans: readSpans(m[2]) })
    else if (m[2] !== undefined) out.push(...readSpans(m[2]))
    else if (m[4]) out.push({ kind: 'strong', spans: readSpans(m[5], links) })
    else out.push({ kind: 'em', spans: readSpans(m[7], links) })
    rest = rest.slice(m.index + m[0].length)
  }
  if (rest) out.push({ kind: 'text', text: rest })
  return out
}

export function readMarkdown(source: string, links = false): Block[] {
  const out: Block[] = []
  let paragraph: string[] = []
  const flush = () => {
    if (paragraph.length) out.push({ kind: 'paragraph', spans: readSpans(paragraph.join(' '), links) })
    paragraph = []
  }
  for (const line of source.split('\n').map((l) => l.trim())) {
    const heading = /^#{1,6}\s+(.+)$/.exec(line)
    // "•" is how summaries were written before they were Markdown.
    const item = /^(?:[-*+•]|(\d+)[.)])\s+(.+)$/.exec(line)
    if (heading) {
      flush()
      out.push({ kind: 'heading', spans: readSpans(heading[1], links) })
    } else if (item) {
      flush()
      const ordered = item[1] !== undefined
      const last = out.at(-1)
      if (last?.kind === 'list' && last.ordered === ordered) last.items.push(readSpans(item[2], links))
      else out.push({ kind: 'list', ordered, items: [readSpans(item[2], links)] })
    } else if (!line || line.startsWith('```')) flush()
    else paragraph.push(line)
  }
  flush()
  return out
}

const words = (spans: Span[]): string => spans.map((s) => ('spans' in s ? words(s.spans) : s.text)).join('')

/** The text without its marks, for pasting where Markdown is not read. */
export function plainText(source: string): string {
  return readMarkdown(source)
    .map((b) =>
      b.kind === 'list'
        ? b.items.map((it, i) => `${b.ordered ? `${i + 1}.` : '•'} ${words(it)}`).join('\n')
        : words(b.spans),
    )
    .join('\n\n')
}

/** The source as Markdown reads it everywhere: older summaries used "•" for their points. */
export const markdownSource = (source: string) => source.replace(/^[ \t]*•[ \t]+/gm, '- ')
