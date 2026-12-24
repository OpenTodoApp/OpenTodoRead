import type { Kept } from '../api'

const block = (s: string) =>
  s
    .trim()
    .split('\n')
    .map((l) => `> ${l.trim()}`)
    .join('\n')

/** What a person highlighted and wrote in something kept, as Markdown to paste in a notes app. */
export function markdownOf(k: Kept): string {
  const title = k.title.replace(/\s+/g, ' ').trim()
  const web = /^https?:/.test(k.url)
  // A link that has a parenthesis, or a title with a bracket, would end too soon.
  const name = web ? `[${title.replace(/[[\]\\]/g, '\\$&')}](<${k.url}>)` : title
  return (
    [
      `# ${name}`,
      [k.source, k.author !== k.source && k.author].filter(Boolean).join(' · '),
      k.note?.trim(),
      ...k.marks.flatMap((m) => [block(m.quote), m.note?.trim()]),
    ]
      .filter(Boolean)
      .join('\n\n') + '\n'
  )
}

/** Where a quote is from, under it. */
export type From = { title: string; source?: string }

const width = 1080
const edge = 96

/** Breaks a text in lines that fit, where the words are. */
export function linesOf(text: string, most: number, measure: (s: string) => number): string[] {
  const lines: string[] = []
  for (const paragraph of text.trim().split(/\n+/)) {
    let line = ''
    for (const word of paragraph.split(/\s+/)) {
      const next = line ? `${line} ${word}` : word
      if (line && measure(next) > most) {
        lines.push(line)
        line = word
      } else line = next
    }
    lines.push(line)
  }
  return lines
}

/** A quote drawn as a picture, in the colours and the type of the page it is on, as a data address. The longer the quote,
 * the smaller its letters; the picture grows with what is left. It is made here, and sent to nobody. */
export function drawQuote(quote: string, from: From, on: Element): string {
  const canvas = document.createElement('canvas')
  const pen = canvas.getContext('2d')
  if (!pen) return ''
  const look = getComputedStyle(on)
  const color = (name: string) => {
    // A theme's colour may be a formula: the browser resolves it on an element.
    const probe = document.createElement('i')
    probe.style.color = `var(${name})`
    on.append(probe)
    const c = getComputedStyle(probe).color
    probe.remove()
    return c
  }
  const [ground, strong, muted, accent] = ['--ot-surface', '--ot-text-strong', '--ot-muted', '--ot-accent'].map(color)
  const serif = look.getPropertyValue('--font-serif') || 'Georgia, serif'
  const sans = look.fontFamily || 'sans-serif'
  const room = width - 2 * edge - 40
  const measure = (s: string) => pen.measureText(s).width

  let size = 68
  let lines: string[] = []
  for (; ; size -= 4) {
    pen.font = `400 ${size}px ${serif}`
    lines = linesOf(quote, room, measure)
    if (size <= 36 || lines.length * size * 1.4 <= 900) break
  }
  const quoteHeight = lines.length * size * 1.4
  pen.font = `600 30px ${sans}`
  const title = linesOf(from.title, width - 2 * edge, measure).slice(0, 2)
  const foot = title.length * 42 + (from.source ? 42 : 0)

  canvas.width = width
  canvas.height = Math.ceil(edge + quoteHeight + 64 + foot + edge)
  pen.fillStyle = ground
  pen.fillRect(0, 0, canvas.width, canvas.height)
  pen.fillStyle = accent
  pen.fillRect(edge, edge, 6, quoteHeight)
  pen.textBaseline = 'middle'
  pen.fillStyle = strong
  pen.font = `400 ${size}px ${serif}`
  lines.forEach((l, i) => pen.fillText(l, edge + 40, edge + (i + 0.5) * size * 1.4))
  let y = edge + quoteHeight + 64 + 21
  pen.font = `600 30px ${sans}`
  for (const l of title) {
    pen.fillText(l, edge, y)
    y += 42
  }
  if (from.source) {
    pen.fillStyle = muted
    pen.font = `400 30px ${sans}`
    pen.fillText(from.source, edge, y)
  }
  return canvas.toDataURL('image/png')
}
