import { afterEach, describe, expect, it, vi } from 'vitest'
import { en } from '../i18n/words'
import { textMap } from '../memory/marks'
import { languageOf, partsOf } from './code'
import { directionOf, dress, playHere } from './dress'
import { noteOf, placeOf } from './notes'
import { formulasIn, loadDrawer } from './tex'

function page(html: string) {
  const root = document.createElement('div')
  root.innerHTML = html
  document.body.replaceChildren(root)
  return root
}

afterEach(() => vi.restoreAllMocks())

describe('formulas written in TeX', () => {
  it('are found in the ways pages write them, and money is none', () => {
    const tex = (s: string) => formulasIn(s).map((f) => [f.tex, f.block])
    expect(tex('by \\(x^2\\) and $a_t$, $h$.')).toEqual([
      ['x^2', false],
      ['a_t', false],
      ['h', false],
    ])
    expect(tex('So $$\\sum x$$ or \\[y\\] holds')).toEqual([
      ['\\sum x', true],
      ['y', true],
    ])
    expect(tex('$latex e=mc^2$')).toEqual([['e=mc^2', false]])
    expect(tex('from $5 to $10, US$3 or $20$')).toEqual([])
    expect(tex('a \\$x_1$ escaped')).toEqual([])
  })

  it('are drawn without moving the characters that highlights count', async () => {
    const html = '<p>Each $a_t$ and then the end.</p><pre>$a_t$ in code</pre><p>$\\notacommand{x}$ stays</p>'
    const root = page(html)
    const before = textMap(root).text
    expect(dress(root, en)).toBe(false)
    await loadDrawer()
    expect(dress(root, en)).toBe(true)
    expect(root.querySelectorAll('math[data-drawn]')).toHaveLength(1)
    expect(root.querySelector('pre')!.textContent).toBe('$a_t$ in code')
    expect(root.textContent).toContain('$\\notacommand{x}$ stays')
    expect(textMap(root).text).toBe(before)
  })

  it('bring no address and no script with them', async () => {
    await loadDrawer()
    const root = page(
      '<p>$\\href{javascript:alert(1)}{x}$ $\\includegraphics{https://a.example/b.png}$ $\\htmlId{a}{b_1}$</p>',
    )
    dress(root, en)
    expect(root.querySelector('[href], [src], img, a, [id]')).toBeNull()
  })
})

describe('code', () => {
  const said = (text: string, language: string) =>
    partsOf(text, language).map(({ kind, from, to }) => `${kind} ${text.slice(from, to)}`)

  it('has its comments, strings, numbers and words told apart', () => {
    expect(said('func main() { // go\n x := "a // b" + 12\n}', 'go')).toEqual([
      'word func',
      'name main',
      'comment // go',
      'string "a // b"',
      'number 12',
    ])
    expect(said('return 1 # one', 'python')).toEqual(['word return', 'number 1', 'comment # one'])
    expect(said('align-items: flex-end; gap: 16px', 'css')).toEqual(['number 16px'])
    expect(said('see https://a.example', 'js')).toEqual([])
  })

  it('is coloured only when it is some', () => {
    expect(languageOf('go', 'x')).toBe('go')
    expect(languageOf(undefined, 'def a(b):\n  pass')).toBe('python')
    expect(languageOf(undefined, '.a {\n  gap: 1px;\n}')).toBe('code')
    expect(languageOf(undefined, '2023/08/04 INFO hello')).toBeUndefined()
    expect(languageOf('text', 'import it')).toBeUndefined()
  })
})

describe('the notes of a text', () => {
  const text =
    '<h2 id="in-9">One</h2><p>Said<sup><a href="#in-1" id="in-2">1</a></sup>, see <a href="#in-9">the first chapter of this</a>.</p>' +
    '<ol><li id="in-1">The note. <a href="#in-2">↩</a></li></ol>'

  it('are found, without the way back', () => {
    const root = page(text)
    const link = root.querySelector<HTMLElement>('sup a')!
    const to = placeOf(root, link)!
    expect(to.id).toBe('in-1')
    expect(noteOf(link, to)!.textContent!.trim()).toBe('The note.')
    expect(noteOf(link, to)!.querySelector('[id]')).toBeNull()
  })

  it('are not a chapter, nor the way back', () => {
    const root = page(text)
    const [, chapter, back] = root.querySelectorAll<HTMLElement>('a')
    expect(noteOf(chapter, placeOf(root, chapter)!)).toBeUndefined()
    expect(noteOf(back, placeOf(root, back)!)).toBeUndefined()
  })

  it('are found in texts kept before, whose links have the address of the article', () => {
    const root = page(
      '<p><a href="https://a.example/p#fn1">1</a> <a href="https://b.example/p#fn1">1</a></p><p id="fn1">N</p>',
    )
    const [own, other] = root.querySelectorAll('a')
    expect(placeOf(root, own, 'https://a.example/p')?.id).toBe('fn1')
    expect(placeOf(root, other, 'https://a.example/p')).toBeUndefined()
  })
})

describe('dressing a text', () => {
  it('says which way it is written', () => {
    expect(directionOf('قهوة مشروب يُحضّر عن طريق')).toBe('rtl')
    expect(directionOf('The Arabic word قهوة is coffee')).toBeUndefined()
    const root = page('<p>שלום לכולם</p>')
    dress(root, en)
    expect(root.dir).toBe('rtl')
  })

  it('puts the figures of a column under each other, with their units', () => {
    const row = (...c: string[]) => `<tr>${c.map((x) => `<td>${x}</td>`).join('')}</tr>`
    const root = page(
      `<table><tr><th>Name</th><th>Speed</th><th>Year</th><th>Of</th></tr>${row('a', '3.5 GHz', '1983', '9')}${row('b', '1 MHz', '', 'many')}</table>`,
    )
    dress(root, en)
    expect([...root.querySelectorAll('.num')].map((c) => c.textContent)).toEqual(['Speed', '3.5 GHz', '1 MHz'])
  })

  it('gives code a button once, and no words', () => {
    const root = page('<pre>a b</pre>')
    dress(root, en)
    dress(root, en)
    expect(root.querySelectorAll('button')).toHaveLength(1)
    expect(root.textContent).toBe('a b')
  })

  it('plays a video of YouTube only, from its own address', () => {
    const still = (href: string) => `<figure><a href="${href}"><img src="/s.png" alt="A talk"></a></figure>`
    const root = page(
      still('https://www.youtube.com/watch?v=abcdefghijk') + still('https://a.example/watch?v=abcdefghijk'),
    )
    dress(root, en)
    expect(root.querySelectorAll('.video-still')).toHaveLength(1)
    expect(root.querySelector('iframe')).toBeNull()
    expect(playHere(root.querySelector('.video-still')!)).toBe(true)
    expect(root.querySelector('iframe')!.src).toMatch(/^https:\/\/www\.youtube-nocookie\.com\/embed\/abcdefghijk\?/)
    expect(playHere(page(still('https://www.youtube.com/watch?v=x"><script>')).querySelector('a')!)).toBe(false)
  })
})
